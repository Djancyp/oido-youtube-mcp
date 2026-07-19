# Oido YouTube

Search YouTube and inspect your channel, playlists, videos, and comments.
Authenticated with your own Google OAuth connection (set up in the extension
settings → Connect with Google). Read-only.

## Setup

1. In Google Cloud, enable the **YouTube Data API v3**, create an OAuth client
   (type: Web application) and add the redirect URI shown by your Oido studio:
   `https://<studio>/api/oauth/callback`.
2. In the extension settings, paste the **Client ID** and **Client secret**, Save.
3. Click **Connect with Google** and grant access.

## Tools

- `youtube_search` — search public videos by query.
- `youtube_my_channel` — your channel info and stats.
- `youtube_list_my_videos` — newest uploads on your channel.
- `youtube_list_playlists` — your playlists.
- `youtube_list_playlist_items` — videos in a playlist by ID.
- `youtube_video_details` — title, stats, duration, description for a video.
- `youtube_list_comments` — top-level comments on a video.
