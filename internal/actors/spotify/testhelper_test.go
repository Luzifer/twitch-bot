package spotify

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/Luzifer/go_helpers/fieldcollection"
	"github.com/stretchr/testify/require"
	"golang.org/x/oauth2"

	"github.com/Luzifer/twitch-bot/v3/pkg/database"
)

const testChannel = "spotifytest"

func fixtureHandler(t *testing.T, fixture string) http.Handler {
	t.Helper()

	payload, err := os.ReadFile(filepath.Join("testdata", fixture)) //#nosec:G304 // fixture name is a test constant
	require.NoError(t, err, "reading fixture %q", fixture)

	return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(payload)
	})
}

func newTestSpotClient(t *testing.T, handler http.Handler) *spotClient {
	t.Helper()

	prevDB, prevModuleConfig := db, getModuleConfig
	t.Cleanup(func() { db, getModuleConfig = prevDB, prevModuleConfig })

	db = database.GetTestDatabase(t)
	getModuleConfig = func(_, _ string) *fieldcollection.FieldCollection {
		return fieldcollection.FromData(map[string]any{"clientId": "test-client-id"})
	}

	storeToken(t, &oauth2.Token{
		AccessToken:  "test-access-token",
		Expiry:       time.Now().Add(time.Hour),
		RefreshToken: "test-refresh-token",
		TokenType:    "Bearer",
	})

	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)

	client, err := newSpotClient(testChannel, withAPIBaseOverride(srv.URL))
	require.NoError(t, err, "creating test client")

	return client
}

func statusHandler(status int) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(status)
	})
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

func storeToken(t *testing.T, token *oauth2.Token) {
	t.Helper()

	require.NoError(t, db.StoreEncryptedCoreMeta("spotify-auth:"+testChannel, token), "storing test token")
}
