package main

import (
	"context"
	"fmt"
	"log"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"google.golang.org/api/youtube/v3"
)

type handler struct{}

type SearchArgs struct {
	Query string `json:"query" jsonschema:"Search query"`
	Count int    `json:"count" jsonschema:"Max results (default 20, max 50)"`
}

type MyChannelArgs struct{}

type ListMyVideosArgs struct {
	Count int `json:"count" jsonschema:"Max results (default 20, max 50)"`
}

type ListPlaylistsArgs struct {
	Count int `json:"count" jsonschema:"Max results (default 20, max 50)"`
}

type ListPlaylistItemsArgs struct {
	PlaylistID string `json:"playlist_id" jsonschema:"Playlist ID"`
	Count      int    `json:"count" jsonschema:"Max results (default 20, max 50)"`
}

type VideoDetailsArgs struct {
	VideoID string `json:"video_id" jsonschema:"Video ID"`
}

type ListCommentsArgs struct {
	VideoID string `json:"video_id" jsonschema:"Video ID"`
	Count   int    `json:"count" jsonschema:"Max results (default 20, max 50)"`
}

func textResult(s string) *mcp.CallToolResult {
	return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: s}}}
}

func errResult(err error) *mcp.CallToolResult {
	return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: "Error: " + err.Error()}}, IsError: true}
}

func (h *handler) Search(ctx context.Context, _ *mcp.CallToolRequest, a SearchArgs) (*mcp.CallToolResult, any, error) {
	items, err := SearchVideos(ctx, a.Query, a.Count)
	if err != nil {
		return errResult(err), nil, nil
	}
	if len(items) == 0 {
		return textResult("No videos found."), nil, nil
	}
	var b strings.Builder
	b.WriteString(fmt.Sprintf("Videos (%d):\n\nID | Published | Channel | Title\n", len(items)))
	for _, it := range items {
		b.WriteString(fmt.Sprintf("%s | %s | %s | %s\n", it.Id.VideoId, it.Snippet.PublishedAt, it.Snippet.ChannelTitle, it.Snippet.Title))
	}
	return textResult(b.String()), nil, nil
}

func (h *handler) MyChannel(ctx context.Context, _ *mcp.CallToolRequest, _ MyChannelArgs) (*mcp.CallToolResult, any, error) {
	ch, err := MyChannel(ctx)
	if err != nil {
		return errResult(err), nil, nil
	}
	return textResult(fmt.Sprintf(
		"Channel: %s (id: %s)\nSubscribers: %d\nVideos: %d\nViews: %d\nUploads playlist: %s",
		ch.Snippet.Title, ch.Id,
		ch.Statistics.SubscriberCount, ch.Statistics.VideoCount, ch.Statistics.ViewCount,
		ch.ContentDetails.RelatedPlaylists.Uploads,
	)), nil, nil
}

func (h *handler) ListMyVideos(ctx context.Context, _ *mcp.CallToolRequest, a ListMyVideosArgs) (*mcp.CallToolResult, any, error) {
	items, err := ListMyVideos(ctx, a.Count)
	if err != nil {
		return errResult(err), nil, nil
	}
	return textResult(formatPlaylistItems(items)), nil, nil
}

func (h *handler) ListPlaylists(ctx context.Context, _ *mcp.CallToolRequest, a ListPlaylistsArgs) (*mcp.CallToolResult, any, error) {
	pls, err := ListPlaylists(ctx, a.Count)
	if err != nil {
		return errResult(err), nil, nil
	}
	if len(pls) == 0 {
		return textResult("No playlists found."), nil, nil
	}
	var b strings.Builder
	b.WriteString(fmt.Sprintf("Playlists (%d):\n\nID | Videos | Title\n", len(pls)))
	for _, p := range pls {
		b.WriteString(fmt.Sprintf("%s | %d | %s\n", p.Id, p.ContentDetails.ItemCount, p.Snippet.Title))
	}
	return textResult(b.String()), nil, nil
}

func (h *handler) ListPlaylistItems(ctx context.Context, _ *mcp.CallToolRequest, a ListPlaylistItemsArgs) (*mcp.CallToolResult, any, error) {
	items, err := ListPlaylistItems(ctx, a.PlaylistID, a.Count)
	if err != nil {
		return errResult(err), nil, nil
	}
	return textResult(formatPlaylistItems(items)), nil, nil
}

func (h *handler) VideoDetails(ctx context.Context, _ *mcp.CallToolRequest, a VideoDetailsArgs) (*mcp.CallToolResult, any, error) {
	v, err := VideoDetails(ctx, a.VideoID)
	if err != nil {
		return errResult(err), nil, nil
	}
	return textResult(fmt.Sprintf(
		"Title: %s\nChannel: %s\nPublished: %s\nDuration: %s\nViews: %d | Likes: %d | Comments: %d\nURL: https://youtu.be/%s\n\n%s",
		v.Snippet.Title, v.Snippet.ChannelTitle, v.Snippet.PublishedAt,
		v.ContentDetails.Duration,
		v.Statistics.ViewCount, v.Statistics.LikeCount, v.Statistics.CommentCount,
		v.Id, v.Snippet.Description,
	)), nil, nil
}

func (h *handler) ListComments(ctx context.Context, _ *mcp.CallToolRequest, a ListCommentsArgs) (*mcp.CallToolResult, any, error) {
	threads, err := ListComments(ctx, a.VideoID, a.Count)
	if err != nil {
		return errResult(err), nil, nil
	}
	if len(threads) == 0 {
		return textResult("No comments found."), nil, nil
	}
	var b strings.Builder
	b.WriteString(fmt.Sprintf("Comments (%d):\n\n", len(threads)))
	for _, t := range threads {
		c := t.Snippet.TopLevelComment.Snippet
		b.WriteString(fmt.Sprintf("%s (%d likes): %s\n", c.AuthorDisplayName, c.LikeCount, c.TextDisplay))
	}
	return textResult(b.String()), nil, nil
}

func formatPlaylistItems(items []*youtube.PlaylistItem) string {
	if len(items) == 0 {
		return "No videos found."
	}
	var b strings.Builder
	b.WriteString(fmt.Sprintf("Videos (%d):\n\nID | Published | Title\n", len(items)))
	for _, it := range items {
		b.WriteString(fmt.Sprintf("%s | %s | %s\n", it.ContentDetails.VideoId, it.Snippet.PublishedAt, it.Snippet.Title))
	}
	return b.String()
}

// RunMCPServer registers tools and serves over stdio.
func RunMCPServer() {
	h := &handler{}
	server := mcp.NewServer(&mcp.Implementation{Name: "oido-youtube", Version: "1.0.0"}, nil)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "youtube_search",
		Description: "Search public YouTube videos by query.",
	}, h.Search)
	mcp.AddTool(server, &mcp.Tool{
		Name:        "youtube_my_channel",
		Description: "Get the authenticated user's channel info and stats.",
	}, h.MyChannel)
	mcp.AddTool(server, &mcp.Tool{
		Name:        "youtube_list_my_videos",
		Description: "List the newest uploads on the user's own channel.",
	}, h.ListMyVideos)
	mcp.AddTool(server, &mcp.Tool{
		Name:        "youtube_list_playlists",
		Description: "List the user's playlists.",
	}, h.ListPlaylists)
	mcp.AddTool(server, &mcp.Tool{
		Name:        "youtube_list_playlist_items",
		Description: "List videos in a playlist by ID.",
	}, h.ListPlaylistItems)
	mcp.AddTool(server, &mcp.Tool{
		Name:        "youtube_video_details",
		Description: "Get title, stats, duration, and description for a video by ID.",
	}, h.VideoDetails)
	mcp.AddTool(server, &mcp.Tool{
		Name:        "youtube_list_comments",
		Description: "List top-level comments on a video by ID.",
	}, h.ListComments)

	log.Println("Oido YouTube MCP Server starting on stdio...")
	if err := server.Run(context.Background(), &mcp.StdioTransport{}); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
