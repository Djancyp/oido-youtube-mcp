package main

import (
	"context"
	"fmt"
	"os"

	"golang.org/x/oauth2"
	"google.golang.org/api/option"
	"google.golang.org/api/youtube/v3"
)

// youtubeService builds a YouTube client from the injected access token.
func youtubeService(ctx context.Context) (*youtube.Service, error) {
	tok := os.Getenv("GOOGLE_ACCESS_TOKEN")
	if tok == "" {
		return nil, fmt.Errorf("not connected: GOOGLE_ACCESS_TOKEN is empty — open the extension settings and click Connect with Google")
	}
	ts := oauth2.StaticTokenSource(&oauth2.Token{AccessToken: tok})
	return youtube.NewService(ctx, option.WithTokenSource(ts))
}

func capCount(count int) int64 {
	if count <= 0 {
		count = 20
	}
	if count > 50 {
		count = 50 // API max per page
	}
	return int64(count)
}

// SearchVideos searches public YouTube videos by query.
func SearchVideos(ctx context.Context, query string, count int) ([]*youtube.SearchResult, error) {
	svc, err := youtubeService(ctx)
	if err != nil {
		return nil, err
	}
	res, err := svc.Search.List([]string{"snippet"}).
		Q(query).
		Type("video").
		MaxResults(capCount(count)).
		Do()
	if err != nil {
		return nil, err
	}
	return res.Items, nil
}

// MyChannel returns the authenticated user's channel.
func MyChannel(ctx context.Context) (*youtube.Channel, error) {
	svc, err := youtubeService(ctx)
	if err != nil {
		return nil, err
	}
	res, err := svc.Channels.List([]string{"snippet", "statistics", "contentDetails"}).Mine(true).Context(ctx).Do()
	if err != nil {
		return nil, err
	}
	if len(res.Items) == 0 {
		return nil, fmt.Errorf("no channel found for this account")
	}
	return res.Items[0], nil
}

// ListMyVideos lists the newest uploads from the user's channel via its
// uploads playlist.
func ListMyVideos(ctx context.Context, count int) ([]*youtube.PlaylistItem, error) {
	ch, err := MyChannel(ctx)
	if err != nil {
		return nil, err
	}
	uploads := ch.ContentDetails.RelatedPlaylists.Uploads
	return ListPlaylistItems(ctx, uploads, count)
}

// ListPlaylists lists the user's playlists.
func ListPlaylists(ctx context.Context, count int) ([]*youtube.Playlist, error) {
	svc, err := youtubeService(ctx)
	if err != nil {
		return nil, err
	}
	res, err := svc.Playlists.List([]string{"snippet", "contentDetails"}).
		Mine(true).
		MaxResults(capCount(count)).
		Do()
	if err != nil {
		return nil, err
	}
	return res.Items, nil
}

// ListPlaylistItems lists videos in a playlist.
func ListPlaylistItems(ctx context.Context, playlistID string, count int) ([]*youtube.PlaylistItem, error) {
	svc, err := youtubeService(ctx)
	if err != nil {
		return nil, err
	}
	res, err := svc.PlaylistItems.List([]string{"snippet", "contentDetails"}).
		PlaylistId(playlistID).
		MaxResults(capCount(count)).
		Do()
	if err != nil {
		return nil, err
	}
	return res.Items, nil
}

// VideoDetails fetches snippet + statistics for a video by ID.
func VideoDetails(ctx context.Context, videoID string) (*youtube.Video, error) {
	svc, err := youtubeService(ctx)
	if err != nil {
		return nil, err
	}
	res, err := svc.Videos.List([]string{"snippet", "statistics", "contentDetails"}).
		Id(videoID).
		Do()
	if err != nil {
		return nil, err
	}
	if len(res.Items) == 0 {
		return nil, fmt.Errorf("video %q not found", videoID)
	}
	return res.Items[0], nil
}

// ListComments lists top-level comments on a video.
func ListComments(ctx context.Context, videoID string, count int) ([]*youtube.CommentThread, error) {
	svc, err := youtubeService(ctx)
	if err != nil {
		return nil, err
	}
	res, err := svc.CommentThreads.List([]string{"snippet"}).
		VideoId(videoID).
		Order("relevance").
		MaxResults(capCount(count)).
		Do()
	if err != nil {
		return nil, err
	}
	return res.Items, nil
}
