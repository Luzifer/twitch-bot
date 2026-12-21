---
title: Spotify Integration
---

> [!TIP]
> You are using Spotify and are tired of not working third-party overlays and chat commands? The bot has you covered with its Spotify integration. The integration can retrieve the current playing track and show that in templating as for example through the [EventClient]({{< ref "../overlays/eventclient.md" >}}) and its `renderTemplate` function or the `respond` actor in a rule. It can also add songs requested in chat to the playback queue.

## Setting up

You will need

- a Spotify Premium account for the owner of the Spotify app on the Personal tier
- an instance of the bot with access to the configuration

For this documentation we assume your bots web-interface is available at `https://example.com/` and everywhere you see that below, you need to replace it with your own instance URL.

Start with going to the [Spotify for Developers Dashboard](https://developer.spotify.com/dashboard) and create a new app:

- "App name" is something you can choose yourself
- "App description" is also required, choose yourself
- "Redirect URI" must be `https://example.com/spotify/<channel>/read-only` and `https://example.com/spotify/<channel>/with-songrequest` so for example `https://example.com/spotify/luziferus/read-only` and `https://example.com/spotify/luziferus/with-songrequest`
- Select "Web API" for the "API/SDKs you are planning to use"
- Check the ToS box (of course after reading those!)
- Click "Save"
- From the "Settings" button of your app get the "Client ID" and note it down
- Optional: If you need to authorize multiple channels (i.e. for multiple users of the bot instance) you can edit the "Redirect URIs" on the "Settings" page and add more. Each channel needs both URIs.

> [!INFO]
> Each channel owner should create their own Spotify app and use its `clientId` for their channel. On the [Personal tier](https://developer.spotify.com/personal/documentation/web-api/concepts/access-tiers), Spotify requires the app owner to keep Premium. If the owner of a shared app loses Premium, Spotify API requests fail for every channel using that app. With a separate app per channel, only the channel whose app owner loses Premium is affected. A shared app can still be used by its owner and up to five other Spotify users added under "User Management" in the Spotify Developer Dashboard.

Now head into the configuration file and configure the Spotify module:

```yaml
# Module configuration by channel or defining bot-wide defaults. See
# module specific documentation for options to configure in this
# section.
module_config:
  spotify:
    # Recommended: use the client ID from each channel owner's app
    anotherttvuser:
      clientId: 'put the client ID they sent you here'
    # Optional: share an app with channels that have no client ID of their own
    # default:
    #   clientId: 'put the shared app client ID here'
```

## Authorizing the account

Send the channel owner to one of these URLs:

- `https://example.com/spotify/<channel>/read-only` – allows the bot to read the currently playing track
- `https://example.com/spotify/<channel>/with-songrequest` – additionally allows the bot to add songs to the playback queue

So I for example would visit `https://example.com/spotify/luziferus/read-only`. They are redirected to Spotify, need to authorize the app and if everything went well the bot tells them "Spotify is now authorized for this channel, you can close this page".

> [!INFO]
> You can call either URL at any time to change the permissions. The bot stores whatever was authorized during the last call: using the `read-only` URL after the `with-songrequest` one removes the permission to add songs again.

## Showing the current track

Now you can for example add a new rule for the channel:
```yaml
- uuid: 0cd18de8-d70b-4651-a51a-3de1a2eb87c5
  description: Spotify
  actions:
    - type: respond
      attributes:
        message: '{{ spotifyCurrentPlaying .channel }}'
  match_message: '^!spotify$'
```

## Song requests

With the `with-songrequest` authorization you can use the `spotifyrequest` actor to add a song requested in chat to the playback queue. It searches the Spotify track database, queues the first match and reports the result through variables the following actions of the same rule can use.

The [Spotify queue API](https://developer.spotify.com/personal/documentation/web-api/reference/add-to-queue) requires Spotify Premium for the account that authorizes playback for the channel.

```yaml
- uuid: 3ac6f6d2-26f2-4938-be7b-98baf73a77b5
  description: Spotify Songrequest
  actions:
    - type: spotifyrequest
      attributes:
        query: '{{ group 1 }}'
        allowExplicit: false
    - type: respond
      attributes:
        message: >-
          {{ if .spotify_success }}
          {{ mention .username }} queued {{ .spotify_track }}
          {{ else }}
          {{ mention .username }} no matching track was found
          {{ end }}
  match_message: '^!sr (.+)$'
```

- `query` (required, supports templating) – the search term, in the example the first capture group of the command
- `allowExplicit` (optional, defaults to `false`) – when disabled explicit tracks are skipped and the next match is used

The actor provides these variables to the following actions:

- `spotify_success` – `true` when a track was added to the queue, `false` when no matching track was found
- `spotify_track` – `Artist - Title` of the queued track, only set when the request succeeded

> [!INFO]
> The song is added to the currently active Spotify device, so playback needs to be running. If adding the song fails (for example no active device or the channel was only authorized using the `read-only` URL) the actor returns an error: the rule stops, the `respond` action is not executed and the reason is only written to the log.
