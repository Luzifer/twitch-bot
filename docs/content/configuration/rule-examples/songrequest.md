---
title: Spotify song request with enable/disable toggle
---

These rules implement a per-channel Spotify song request queue. Broadcasters and moderators can enable or disable requests with `!sron` and `!sroff`, requests are automatically disabled when the stream goes offline, and `!sr <query>` queues a matching track through the `spotifyrequest` actor. Requests are disabled by default until explicitly enabled.

<!--more-->

Before using these rules, you need to set up the Spotify integration with the `with-songrequest` authorization as described in the [Spotify module documentation]({{< ref "../../modules/spotify.md" >}}).

```yaml
- uuid: 6c244ee0-368d-4cb0-949e-93115305b6ec
  description: 'SongRequest: Enable/Disable'
  actions:
    - type: setvariable
      attributes:
        set: '{{ group 1 }}'
        variable: '{{ printf "songrequest-enabled:%s" .channel }}'
  match_message: ^!sr(on|off)\b
  enable_on: [broadcaster, moderator]

- uuid: a53f9b38-a362-41f4-85b9-c9bd7c02d415
  description: 'SongRequest: Disable on Stream-Offline'
  actions:
    - type: setvariable
      attributes:
        set: "off"
        variable: '{{ printf "songrequest-enabled:%s" .channel }}'
  match_event: stream_offline

- uuid: 38715fd3-135c-45d2-9ada-0c37381c4c2c
  description: 'SongRequest: Enqueue Songs'
  actions:
    - type: spotifyrequest
      attributes:
        query: '{{ group 1 }}'
    - type: respond
      attributes:
        as_reply: true
        message: |-
          {{ mention .username }}
          {{ if .spotify_success }}
          der Track "{{ .spotify_track }}" ist
          in der Liste gelandet!
          {{ else }}
          der Titel wurde nicht gefunden.
          {{ end }}
  match_message: ^!sr (.*)
  disable_on_template: |-
    {{
      ne "on" (variable
        (printf "songrequest-enabled:%s" .channel)
        "off"
      )
    }}
```
