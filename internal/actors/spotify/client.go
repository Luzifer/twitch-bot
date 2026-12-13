package spotify

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/sirupsen/logrus"
)

const (
	spotifyAPIBase     = "https://api.spotify.com"
	spotifyAuthAPIBase = "https://accounts.spotify.com"
)

type (
	spotClient struct {
		authBase string
		base     *url.URL
		channel  string
	}

	spotClientOpt func(*spotClient) error

	spotClientReqOpts struct {
		Method           string
		APIPath          string
		Params           url.Values
		Payload          any
		Output           any
		StatusValidation func(status int, body []byte) error
	}
)

var errNotPlaying = errors.New("nothing playing")

func mustNewSpotClient(channel string) *spotClient {
	s, err := newSpotClient(channel)
	if err != nil {
		panic(err)
	}

	return s
}

func newSpotClient(channel string, opts ...spotClientOpt) (s *spotClient, err error) {
	s = &spotClient{
		authBase: spotifyAuthAPIBase,
		channel:  strings.TrimLeft(channel, "#"),
	}

	if s.base, err = url.Parse(spotifyAPIBase); err != nil {
		return nil, fmt.Errorf("parsing spotify API base: %w", err)
	}

	for _, opt := range opts {
		if err = opt(s); err != nil {
			return nil, fmt.Errorf("applying option: %w", err)
		}
	}

	return s, nil
}

func withAPIBaseOverride(apiBase string) spotClientOpt {
	return func(sc *spotClient) (err error) {
		// Tests are using the same server to serve auth endpoints
		sc.authBase = apiBase

		// Replace the API with our test server
		if sc.base, err = url.Parse(apiBase); err != nil {
			return fmt.Errorf("parsing api-base: %w", err)
		}

		return nil
	}
}

func (s spotClient) AddTrackToQueue(track string) (err error) {
	params := make(url.Values)
	params.Set("uri", track)

	if err = s.request(spotClientReqOpts{
		Method:  http.MethodPost,
		APIPath: "/v1/me/player/queue",
		Params:  params,
		StatusValidation: func(status int, body []byte) error {
			// Documentation states it shall return 204 but in reality it returns 200
			// with some non-json payload, therefore we accept both
			if status == http.StatusOK || status == http.StatusNoContent {
				return nil
			}

			return fmt.Errorf("unexpected HTTP status %d (%q)", status, body)
		},
	}); err != nil {
		return fmt.Errorf("adding track to queue: %w", err)
	}

	return nil
}

func (s spotClient) GetCurrentArtistTitleForChannel() (artistTitle string, err error) {
	track, err := s.getCurrentTrackForChannel()
	if err != nil {
		if errors.Is(err, errNotPlaying) {
			return "", nil
		}

		return "", fmt.Errorf("getting track info: %w", err)
	}

	return track.Item.ArtistTitle(), nil
}

func (s spotClient) GetCurrentLinkForChannel() (link string, err error) {
	track, err := s.getCurrentTrackForChannel()
	if err != nil {
		if errors.Is(err, errNotPlaying) {
			return "", nil
		}

		return "", fmt.Errorf("getting track info: %w", err)
	}

	return track.Item.ExternalUrls.Spotify, nil
}

func (s spotClient) SearchForTrack(query string) (resp searchTrackResponse, err error) {
	params := make(url.Values)
	params.Set("q", query)
	params.Set("type", "track")

	if err = s.request(spotClientReqOpts{
		Method:  http.MethodGet,
		APIPath: "/v1/search",
		Params:  params,
		Output:  &resp,
		StatusValidation: func(status int, body []byte) error {
			if status == http.StatusOK {
				return nil
			}

			return fmt.Errorf("unexpected HTTP status %d (%q)", status, body)
		},
	}); err != nil {
		return resp, fmt.Errorf("requesting search: %w", err)
	}

	return resp, nil
}

func (s spotClient) getCurrentTrackForChannel() (track currentPlayingTrackResponse, err error) {
	if err = s.request(spotClientReqOpts{
		Method:  http.MethodGet,
		APIPath: "/v1/me/player/currently-playing",
		Output:  &track,
		StatusValidation: func(status int, body []byte) error {
			switch status {
			case http.StatusOK:
				// This is perfect
				return nil

			case http.StatusNoContent:
				// User is not playing anything
				return errNotPlaying

			default:
				// WTF?
				return fmt.Errorf("unexpected HTTP status %d (%q)", status, body)
			}
		},
	}); err != nil {
		return track, fmt.Errorf("requesting track: %w", err)
	}

	return track, nil
}

func (s spotClient) request(opts spotClientReqOpts) (err error) {
	client, err := s.getAuthorizedClient("")
	if err != nil {
		return fmt.Errorf("getting client: %w", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), spotifyRequestTimeout)
	defer cancel()

	var body io.Reader
	if opts.Payload != nil {
		tmp := new(bytes.Buffer)

		if err = json.NewEncoder(tmp).Encode(opts.Payload); err != nil {
			return fmt.Errorf("encoding payload: %w", err)
		}

		body = tmp
	}

	u := s.base.Clone()
	u.Path = opts.APIPath
	u.RawQuery = opts.Params.Encode()

	req, err := http.NewRequestWithContext(ctx, opts.Method, u.String(), body)
	if err != nil {
		return fmt.Errorf("creating request: %w", err)
	}

	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("executing request: %w", err)
	}
	defer func() {
		if err := resp.Body.Close(); err != nil {
			logrus.WithError(err).Error("closing Spotify response body (leaked fd)")
		}
	}()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("reading response body: %w", err)
	}

	switch resp.StatusCode {
	case http.StatusUnauthorized:
		// The token is FUBAR
		return fmt.Errorf("token expired (HTTP 401 - unauthorized)")

	case http.StatusForbidden:
		// The request is FUBAR
		return fmt.Errorf("bad oAuth request, report this to dev (HTTP 403 - forbidden): %q", respBody)

	case http.StatusTooManyRequests:
		// We asked too often
		return fmt.Errorf("rate-limited (HTTP 429 - too many requests)")
	}

	if err = opts.StatusValidation(resp.StatusCode, respBody); err != nil {
		return err
	}

	if opts.Output == nil {
		return nil
	}

	if err = json.Unmarshal(respBody, opts.Output); err != nil {
		return fmt.Errorf("decoding response (%q): %w", respBody, err)
	}

	return nil
}
