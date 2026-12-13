package spotify

import (
	"net/http"
	"net/url"
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAddTrackToQueue(t *testing.T) {
	var (
		gotMethod string
		gotPath   string
		gotURI    string
	)

	client := newTestSpotClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		gotURI = r.URL.Query().Get("uri")

		w.WriteHeader(http.StatusNoContent)
	}))

	require.NoError(t, client.AddTrackToQueue("spotify:track:1A1XuDIYZxSKrQ6mzkWwAT"))

	assert.Equal(t, http.MethodPost, gotMethod)
	assert.Equal(t, "/v1/me/player/queue", gotPath)
	assert.Equal(t, "spotify:track:1A1XuDIYZxSKrQ6mzkWwAT", gotURI)
}

func TestAddTrackToQueueAcceptsUndocumentedOK(t *testing.T) {
	client := newTestSpotClient(t, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("EbTfsHTbre7FJw-24Z1HoBaffQd"))
	}))

	require.NoError(t, client.AddTrackToQueue("spotify:track:1A1XuDIYZxSKrQ6mzkWwAT"))
}

func TestAddTrackToQueueErrors(t *testing.T) {
	for status, expected := range map[int]string{
		http.StatusNotFound:            "unexpected HTTP status 404",
		http.StatusInternalServerError: "unexpected HTTP status 500",
	} {
		t.Run(strconv.Itoa(status), func(t *testing.T) {
			client := newTestSpotClient(t, statusHandler(status))

			err := client.AddTrackToQueue("spotify:track:1A1XuDIYZxSKrQ6mzkWwAT")
			require.Error(t, err)
			assert.Contains(t, err.Error(), expected)
			assert.Contains(t, err.Error(), "adding track to queue")
		})
	}
}

func TestGetCurrentArtistTitleForChannel(t *testing.T) {
	client := newTestSpotClient(t, fixtureHandler(t, "v1_me_player_currently-playing.json"))

	artistTitle, err := client.GetCurrentArtistTitleForChannel()
	require.NoError(t, err)
	assert.Equal(t, "Lorien Testard, Alice Duport-Percier - Lumière", artistTitle)
}

func TestGetCurrentArtistTitleForChannelNotPlaying(t *testing.T) {
	client := newTestSpotClient(t, statusHandler(http.StatusNoContent))

	artistTitle, err := client.GetCurrentArtistTitleForChannel()
	require.NoError(t, err)
	assert.Empty(t, artistTitle, "must return an empty title when nothing is playing")
}

func TestGetCurrentLinkForChannel(t *testing.T) {
	client := newTestSpotClient(t, fixtureHandler(t, "v1_me_player_currently-playing.json"))

	link, err := client.GetCurrentLinkForChannel()
	require.NoError(t, err)
	assert.Equal(t, "https://open.spotify.com/track/1A1XuDIYZxSKrQ6mzkWwAT", link)
}

func TestGetCurrentLinkForChannelNotPlaying(t *testing.T) {
	client := newTestSpotClient(t, statusHandler(http.StatusNoContent))

	link, err := client.GetCurrentLinkForChannel()
	require.NoError(t, err)
	assert.Empty(t, link, "must return an empty link when nothing is playing")
}

func TestGetCurrentTrackForChannelStatusErrors(t *testing.T) {
	for status, expected := range map[int]string{
		http.StatusUnauthorized:        "token expired (HTTP 401 - unauthorized)",
		http.StatusForbidden:           "bad oAuth request",
		http.StatusTooManyRequests:     "rate-limited (HTTP 429 - too many requests)",
		http.StatusInternalServerError: "unexpected HTTP status 500",
	} {
		t.Run(strconv.Itoa(status), func(t *testing.T) {
			client := newTestSpotClient(t, statusHandler(status))

			_, err := client.getCurrentTrackForChannel()
			require.Error(t, err)
			assert.Contains(t, err.Error(), expected)
		})
	}
}

func TestMustNewSpotClient(t *testing.T) {
	var client *spotClient

	require.NotPanics(t, func() {
		client = mustNewSpotClient("test-channel")
	})

	require.NotNil(t, client, "must return a client")
}

func TestRequestUsesValidTokenAndOverrideBase(t *testing.T) {
	var (
		gotAuth  string
		gotPaths []string
	)

	client := newTestSpotClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		gotPaths = append(gotPaths, r.URL.Path)

		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{}`))
	}))

	_, err := client.getCurrentTrackForChannel()
	require.NoError(t, err)

	assert.Equal(t, "Bearer test-access-token", gotAuth)
	assert.Equal(t, []string{"/v1/me/player/currently-playing"}, gotPaths, "valid token must not trigger a token refresh")
}

func TestSearchForTrack(t *testing.T) {
	var (
		gotParams url.Values
		gotPath   string
	)

	searchHandler := fixtureHandler(t, "v1_search.json")
	client := newTestSpotClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotParams = r.URL.Query()
		gotPath = r.URL.Path

		searchHandler.ServeHTTP(w, r)
	}))

	resp, err := client.SearchForTrack("Lumiere Testard")
	require.NoError(t, err)

	assert.Equal(t, "/v1/search", gotPath)
	assert.Equal(t, "Lumiere Testard", gotParams.Get("q"))
	assert.Equal(t, "track", gotParams.Get("type"))
	assert.Empty(t, gotParams.Get("limit"), "must rely on the Spotify default limit")

	assert.Equal(t, 27, resp.Tracks.Total)
	assert.Len(t, resp.Tracks.Items, 20)
	assert.Equal(t, "spotify:track:1A1XuDIYZxSKrQ6mzkWwAT", resp.Tracks.Items[0].URI)
	assert.Equal(t, "Lorien Testard, Alice Duport-Percier - Lumière", resp.Tracks.Items[0].ArtistTitle())
}

func TestSearchForTrackError(t *testing.T) {
	client := newTestSpotClient(t, statusHandler(http.StatusInternalServerError))

	_, err := client.SearchForTrack("Lumiere Testard")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "requesting search")
	assert.Contains(t, err.Error(), "unexpected HTTP status 500")
}
