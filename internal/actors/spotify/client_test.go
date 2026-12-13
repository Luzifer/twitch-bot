package spotify

import (
	"net/http"
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMustNewSpotClient(t *testing.T) {
	var client *spotClient

	require.NotPanics(t, func() {
		client = mustNewSpotClient("test-channel")
	})

	require.NotNil(t, client, "must return a client")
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
