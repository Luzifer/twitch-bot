package spotify

import "strings"

func (t trackItem) ArtistTitle() string {
	var artistNames []string
	for _, artist := range t.Artists {
		artistNames = append(artistNames, artist.Name)
	}

	return strings.Join([]string{
		strings.Join(artistNames, ", "),
		t.Name,
	}, " - ")
}
