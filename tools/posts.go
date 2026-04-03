package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"github.com/creature-engineering/wp-tool/wordpress"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

// postSummary is a flattened post for list responses (no full content).
type postSummary struct {
	ID       int    `json:"id"`
	Title    string `json:"title"`
	Slug     string `json:"slug"`
	Status   string `json:"status"`
	Date     string `json:"date"`
	Modified string `json:"modified"`
	Link     string `json:"link"`
	Excerpt  string `json:"excerpt"`
}

// postDetail is a flattened post for single-post responses.
type postDetail struct {
	ID            int    `json:"id"`
	Title         string `json:"title"`
	Slug          string `json:"slug"`
	Status        string `json:"status"`
	Date          string `json:"date"`
	Modified      string `json:"modified"`
	Link          string `json:"link"`
	Content       string `json:"content"`
	Excerpt       string `json:"excerpt"`
	Author        int    `json:"author"`
	FeaturedMedia int    `json:"featured_media"`
	Categories    []int  `json:"categories"`
	Tags          []int  `json:"tags"`
}

func flattenPost(p *wordpress.Post) postDetail {
	return postDetail{
		ID:            p.ID,
		Title:         p.Title.Rendered,
		Slug:          p.Slug,
		Status:        p.Status,
		Date:          p.Date,
		Modified:      p.Modified,
		Link:          p.Link,
		Content:       p.Content.Rendered,
		Excerpt:       p.Excerpt.Rendered,
		Author:        p.Author,
		FeaturedMedia: p.FeaturedMedia,
		Categories:    p.Categories,
		Tags:          p.Tags,
	}
}

func flattenPostSummary(p *wordpress.Post) postSummary {
	return postSummary{
		ID:       p.ID,
		Title:    p.Title.Rendered,
		Slug:     p.Slug,
		Status:   p.Status,
		Date:     p.Date,
		Modified: p.Modified,
		Link:     p.Link,
		Excerpt:  p.Excerpt.Rendered,
	}
}

func parseIntCSV(s string) ([]int, error) {
	if s == "" {
		return nil, nil
	}
	parts := strings.Split(s, ",")
	result := make([]int, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		n, err := strconv.Atoi(p)
		if err != nil {
			return nil, fmt.Errorf("invalid integer %q", p)
		}
		result = append(result, n)
	}
	return result, nil
}

// RegisterPostTools adds all post-related MCP tools to the server.
func RegisterPostTools(s *server.MCPServer, client *wordpress.Client) {
	// list_posts
	s.AddTool(
		mcp.NewTool("list_posts",
			mcp.WithDescription("List WordPress posts with optional filtering, search, and pagination"),
			mcp.WithString("search", mcp.Description("Search posts by keyword")),
			mcp.WithString("status",
				mcp.Description("Filter by post status (default: publish)"),
				mcp.Enum("publish", "draft", "pending", "private", "trash"),
			),
			mcp.WithNumber("page", mcp.Description("Page number (default: 1)")),
			mcp.WithNumber("per_page", mcp.Description("Results per page, max 100 (default: 10)")),
			mcp.WithString("orderby",
				mcp.Description("Sort field (default: date)"),
				mcp.Enum("date", "title", "id", "modified", "slug"),
			),
			mcp.WithString("order",
				mcp.Description("Sort direction (default: desc)"),
				mcp.Enum("asc", "desc"),
			),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			params := wordpress.ListParams{
				Search:  req.GetString("search", ""),
				Status:  req.GetString("status", ""),
				Page:    req.GetInt("page", 0),
				PerPage: req.GetInt("per_page", 0),
				OrderBy: req.GetString("orderby", ""),
				Order:   req.GetString("order", ""),
			}

			result, err := client.ListPosts(ctx, params)
			if err != nil {
				return mcp.NewToolResultError(err.Error()), nil
			}

			summaries := make([]postSummary, len(result.Items))
			for i := range result.Items {
				summaries[i] = flattenPostSummary(&result.Items[i])
			}

			data, _ := json.MarshalIndent(summaries, "", "  ")
			page := params.Page
			if page == 0 {
				page = 1
			}
			header := fmt.Sprintf("Page %d of %d (%d total posts)\n\n", page, result.TotalPages, result.Total)
			return mcp.NewToolResultText(header + string(data)), nil
		},
	)

	// get_post
	s.AddTool(
		mcp.NewTool("get_post",
			mcp.WithDescription("Retrieve a single WordPress post by ID"),
			mcp.WithNumber("id", mcp.Required(), mcp.Description("The post ID")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id, err := req.RequireInt("id")
			if err != nil {
				return mcp.NewToolResultError(err.Error()), nil
			}

			post, err := client.GetPost(ctx, id)
			if err != nil {
				return mcp.NewToolResultError(err.Error()), nil
			}

			data, _ := json.MarshalIndent(flattenPost(post), "", "  ")
			return mcp.NewToolResultText(string(data)), nil
		},
	)

	// create_post
	s.AddTool(
		mcp.NewTool("create_post",
			mcp.WithDescription("Create a new WordPress post (defaults to draft status)"),
			mcp.WithString("title", mcp.Required(), mcp.Description("Post title")),
			mcp.WithString("content", mcp.Required(), mcp.Description("Post content (HTML)")),
			mcp.WithString("status",
				mcp.Description("Post status (default: draft)"),
				mcp.Enum("publish", "draft", "pending", "private"),
			),
			mcp.WithString("excerpt", mcp.Description("Post excerpt")),
			mcp.WithString("slug", mcp.Description("URL slug")),
			mcp.WithString("categories", mcp.Description("Comma-separated category IDs")),
			mcp.WithString("tags", mcp.Description("Comma-separated tag IDs")),
			mcp.WithNumber("featured_media", mcp.Description("Featured image media ID")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			title, err := req.RequireString("title")
			if err != nil {
				return mcp.NewToolResultError(err.Error()), nil
			}
			content, err := req.RequireString("content")
			if err != nil {
				return mcp.NewToolResultError(err.Error()), nil
			}

			status := req.GetString("status", "draft")
			input := wordpress.PostInput{
				Title:   &title,
				Content: &content,
				Status:  &status,
			}

			if v := req.GetString("excerpt", ""); v != "" {
				input.Excerpt = &v
			}
			if v := req.GetString("slug", ""); v != "" {
				input.Slug = &v
			}
			if v := req.GetString("categories", ""); v != "" {
				cats, err := parseIntCSV(v)
				if err != nil {
					return mcp.NewToolResultError("invalid categories: " + err.Error()), nil
				}
				input.Categories = cats
			}
			if v := req.GetString("tags", ""); v != "" {
				tags, err := parseIntCSV(v)
				if err != nil {
					return mcp.NewToolResultError("invalid tags: " + err.Error()), nil
				}
				input.Tags = tags
			}
			if v := req.GetInt("featured_media", 0); v != 0 {
				input.FeaturedMedia = &v
			}

			post, err := client.CreatePost(ctx, input)
			if err != nil {
				return mcp.NewToolResultError(err.Error()), nil
			}

			data, _ := json.MarshalIndent(flattenPost(post), "", "  ")
			return mcp.NewToolResultText("Post created successfully.\n\n" + string(data)), nil
		},
	)

	// update_post
	s.AddTool(
		mcp.NewTool("update_post",
			mcp.WithDescription("Update an existing WordPress post. Only provided fields are changed."),
			mcp.WithNumber("id", mcp.Required(), mcp.Description("The post ID to update")),
			mcp.WithString("title", mcp.Description("New post title")),
			mcp.WithString("content", mcp.Description("New post content (HTML)")),
			mcp.WithString("status",
				mcp.Description("New post status"),
				mcp.Enum("publish", "draft", "pending", "private"),
			),
			mcp.WithString("excerpt", mcp.Description("New post excerpt")),
			mcp.WithString("slug", mcp.Description("New URL slug")),
			mcp.WithString("categories", mcp.Description("Comma-separated category IDs")),
			mcp.WithString("tags", mcp.Description("Comma-separated tag IDs")),
			mcp.WithNumber("featured_media", mcp.Description("Featured image media ID")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id, err := req.RequireInt("id")
			if err != nil {
				return mcp.NewToolResultError(err.Error()), nil
			}

			input := wordpress.PostInput{}
			args := req.GetArguments()

			if v, ok := args["title"].(string); ok {
				input.Title = &v
			}
			if v, ok := args["content"].(string); ok {
				input.Content = &v
			}
			if v, ok := args["status"].(string); ok {
				input.Status = &v
			}
			if v, ok := args["excerpt"].(string); ok {
				input.Excerpt = &v
			}
			if v, ok := args["slug"].(string); ok {
				input.Slug = &v
			}
			if v, ok := args["categories"].(string); ok {
				cats, err := parseIntCSV(v)
				if err != nil {
					return mcp.NewToolResultError("invalid categories: " + err.Error()), nil
				}
				input.Categories = cats
			}
			if v, ok := args["tags"].(string); ok {
				tags, err := parseIntCSV(v)
				if err != nil {
					return mcp.NewToolResultError("invalid tags: " + err.Error()), nil
				}
				input.Tags = tags
			}
			if v, ok := args["featured_media"].(float64); ok {
				n := int(v)
				input.FeaturedMedia = &n
			}

			post, err := client.UpdatePost(ctx, id, input)
			if err != nil {
				return mcp.NewToolResultError(err.Error()), nil
			}

			data, _ := json.MarshalIndent(flattenPost(post), "", "  ")
			return mcp.NewToolResultText("Post updated successfully.\n\n" + string(data)), nil
		},
	)

	// delete_post
	s.AddTool(
		mcp.NewTool("delete_post",
			mcp.WithDescription("Delete a WordPress post. Moves to trash by default; set force=true to permanently delete."),
			mcp.WithNumber("id", mcp.Required(), mcp.Description("The post ID to delete")),
			mcp.WithBoolean("force", mcp.Description("Permanently delete instead of trashing (default: false)")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id, err := req.RequireInt("id")
			if err != nil {
				return mcp.NewToolResultError(err.Error()), nil
			}
			force := req.GetBool("force", false)

			post, err := client.DeletePost(ctx, id, force)
			if err != nil {
				return mcp.NewToolResultError(err.Error()), nil
			}

			action := "trashed"
			if force {
				action = "permanently deleted"
			}
			return mcp.NewToolResultText(fmt.Sprintf("Post %d (%q) %s.", post.ID, post.Title.Rendered, action)), nil
		},
	)
}
