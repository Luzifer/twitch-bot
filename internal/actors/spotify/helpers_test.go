package spotify

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTrackItemArtistTitle(t *testing.T) {
	for name, tc := range map[string]struct {
		payload  string
		expected string
	}{
		"single artist": {
			payload:  `{"name":"Lumière","artists":[{"name":"Lorien Testard"}]}`,
			expected: "Lorien Testard - Lumière",
		},
		"multiple artists": {
			payload:  `{"name":"Lumière","artists":[{"name":"Lorien Testard"},{"name":"Alice Duport-Percier"}]}`,
			expected: "Lorien Testard, Alice Duport-Percier - Lumière",
		},
	} {
		t.Run(name, func(t *testing.T) {
			var track trackItem
			require.NoError(t, json.Unmarshal([]byte(tc.payload), &track))

			assert.Equal(t, tc.expected, track.ArtistTitle())
		})
	}
}
