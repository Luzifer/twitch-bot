package spotify

import (
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/oauth2"
)

func TestGetAuthorizedClientRefreshFailsOnProfileError(t *testing.T) {
	client := newTestSpotClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/token":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"access_token":"new-access-token","token_type":"Bearer","refresh_token":"rotated-refresh-token","expires_in":3600}`))

		default:
			w.WriteHeader(http.StatusInternalServerError)
		}
	}))

	storeExpiredToken(t)

	_, err := client.getAuthorizedClient("")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "requesting user profile")
}

func TestGetAuthorizedClientRefreshesToken(t *testing.T) {
	var (
		gotBearer     string
		tokenRequests int
	)

	profileHandler := fixtureHandler(t, "v1_me.json")
	client := newTestSpotClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/token":
			tokenRequests++
			assert.NoError(t, r.ParseForm())
			assert.Equal(t, "old-refresh-token", r.PostForm.Get("refresh_token"))

			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"access_token":"new-access-token","token_type":"Bearer","refresh_token":"rotated-refresh-token","expires_in":3600}`))

		case "/v1/me":
			gotBearer = r.Header.Get("Authorization")
			profileHandler.ServeHTTP(w, r)

		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))

	storeExpiredToken(t)

	_, err := client.getAuthorizedClient("")
	require.NoError(t, err)

	assert.Equal(t, "Bearer new-access-token", gotBearer, "profile request must use the refreshed token")
	assert.Equal(t, 1, tokenRequests, "token must be refreshed exactly once")

	var stored *oauth2.Token
	require.NoError(t, db.ReadEncryptedCoreMeta("spotify-auth:"+testChannel, &stored))
	assert.Equal(t, "new-access-token", stored.AccessToken)
	assert.Equal(t, "rotated-refresh-token", stored.RefreshToken, "rotated refresh token must be stored back")
}

func storeExpiredToken(t *testing.T) {
	t.Helper()

	storeToken(t, &oauth2.Token{
		AccessToken:  "old-access-token",
		Expiry:       time.Now().Add(-time.Hour),
		RefreshToken: "old-refresh-token",
		TokenType:    "Bearer",
	})
}
