package spotify

import (
	"fmt"

	"github.com/Luzifer/go_helpers/fieldcollection"
	"gopkg.in/irc.v4"

	"github.com/Luzifer/twitch-bot/v3/plugins"
)

const songrequestActorName = "spotifyrequest"

type songrequestActor struct{}

func (songrequestActor) Execute(_ *irc.Client, m *irc.Message, r *plugins.Rule, eventData *fieldcollection.FieldCollection, attrs *fieldcollection.FieldCollection) (preventCooldown bool, err error) {
	query, err := formatMessage(attrs.MustString("query", new("")), m, r, eventData)
	if err != nil {
		return false, fmt.Errorf("executing query template: %w", err)
	}

	client := mustNewSpotClient(plugins.DeriveChannel(m, eventData))
	resp, err := client.SearchForTrack(query)
	if err != nil {
		return false, fmt.Errorf("searching for track: %w", err)
	}

	var (
		songURI  string
		songName string
	)

	for _, itm := range resp.Tracks.Items {
		if itm.Explicit && !attrs.MustBool("allowExplicit", new(false)) {
			continue
		}

		songURI = itm.URI
		songName = itm.ArtistTitle()
		break
	}

	if songURI == "" {
		eventData.Set("spotify_success", false)
		return false, nil
	}

	if err = client.AddTrackToQueue(songURI); err != nil {
		return false, fmt.Errorf("adding track to queue: %w", err)
	}

	eventData.Set("spotify_success", true)
	eventData.Set("spotify_track", songName)

	return false, nil
}

func (songrequestActor) IsAsync() bool { return false }
func (songrequestActor) Name() string  { return songrequestActorName }

func (songrequestActor) Validate(_ plugins.TemplateValidatorFunc, attrs *fieldcollection.FieldCollection) (err error) {
	if err = attrs.ValidateSchema(
		fieldcollection.MustHaveField(fieldcollection.SchemaField{
			Name:     "query",
			NonEmpty: true,
			Type:     fieldcollection.SchemaFieldTypeString,
		}),
		fieldcollection.CanHaveField(fieldcollection.SchemaField{
			Name: "allowExplicit",
			Type: fieldcollection.SchemaFieldTypeBool,
		}),
		fieldcollection.MustHaveNoUnknowFields,
	); err != nil {
		return fmt.Errorf("validating attributes: %w", err)
	}

	return nil
}
