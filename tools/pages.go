package tools

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/creature-engineering/wp-tool/wordpress"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

// pageSummary is a flattened page for list responses.
type pageSummary struct {
	ID        int    `json:"id"`
	Title     string `json:"title"`
	Slug      string `json:"slug"`
	Status    string `json:"status"`
	Date      string `json:"date"`
	Modified  string `json:"modified"`
	Link      string `json:"link"`
	Excerpt   string `json:"excerpt"`
	Parent    int    `json:"parent"`
	MenuOrder int    `json:"menu_order"`
}

// pageDetail is a flattened page for single-page responses.
type pageDetail struct {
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
	Parent        int    `json:"parent"`
	MenuOrder     int    `json:"menu_order"`
	Template      string `json:"template"`
}

func flattenPage(p *wordpress.Page) pageDetail {
	return pageDetail{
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
		Parent:        p.Parent,
		MenuOrder:     p.MenuOrder,
		Template:      p.Template,
	}
}

func flattenPageSummary(p *wordpress.Page) pageSummary {
	return pageSummary{
		ID:        p.ID,
		Title:     p.Title.Rendered,
		Slug:      p.Slug,
		Status:    p.Status,
		Date:      p.Date,
		Modified:  p.Modified,
		Link:      p.Link,
		Excerpt:   p.Excerpt.Rendered,
		Parent:    p.Parent,
		MenuOrder: p.MenuOrder,
	}
}

// RegisterPageTools adds all page-related MCP tools to the server.
func RegisterPageTools(s *server.MCPServer, client *wordpress.Client) {
	// list_pages
	s.AddTool(
		mcp.NewTool("list_pages",
			mcp.WithDescription("List WordPress pages with optional filtering, search, and pagination"),
			mcp.WithString("search", mcp.Description("Search pages by keyword")),
			mcp.WithString("status",
				mcp.Description("Filter by page status (default: publish)"),
				mcp.Enum("publish", "draft", "pending", "private", "trash"),
			),
			mcp.WithNumber("page", mcp.Description("Page number (default: 1)")),
			mcp.WithNumber("per_page", mcp.Description("Results per page, max 100 (default: 10)")),
			mcp.WithString("orderby",
				mcp.Description("Sort field (default: date)"),
				mcp.Enum("date", "title", "id", "modified", "slug", "menu_order"),
			),
			mcp.WithString("order",
				mcp.Description("Sort direction (default: desc)"),
				mcp.Enum("asc", "desc"),
			),
			mcp.WithNumber("parent", mcp.Description("Filter by parent page ID")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			params := wordpress.ListParams{
				Search:  req.GetString("search", ""),
				Status:  req.GetString("status", ""),
				Page:    req.GetInt("page", 0),
				PerPage: req.GetInt("per_page", 0),
				OrderBy: req.GetString("orderby", ""),
				Order:   req.GetString("order", ""),
				Parent:  req.GetInt("parent", 0),
			}

			result, err := client.ListPages(ctx, params)
			if err != nil {
				return mcp.NewToolResultError(err.Error()), nil
			}

			summaries := make([]pageSummary, len(result.Items))
			for i := range result.Items {
				summaries[i] = flattenPageSummary(&result.Items[i])
			}

			data, _ := json.MarshalIndent(summaries, "", "  ")
			pg := params.Page
			if pg == 0 {
				pg = 1
			}
			header := fmt.Sprintf("Page %d of %d (%d total pages)\n\n", pg, result.TotalPages, result.Total)
			return mcp.NewToolResultText(header + string(data)), nil
		},
	)

	// get_page
	s.AddTool(
		mcp.NewTool("get_page",
			mcp.WithDescription("Retrieve a single WordPress page by ID"),
			mcp.WithNumber("id", mcp.Required(), mcp.Description("The page ID")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id, err := req.RequireInt("id")
			if err != nil {
				return mcp.NewToolResultError(err.Error()), nil
			}

			page, err := client.GetPage(ctx, id)
			if err != nil {
				return mcp.NewToolResultError(err.Error()), nil
			}

			data, _ := json.MarshalIndent(flattenPage(page), "", "  ")
			return mcp.NewToolResultText(string(data)), nil
		},
	)

	// create_page
	s.AddTool(
		mcp.NewTool("create_page",
			mcp.WithDescription("Create a new WordPress page (defaults to draft status)"),
			mcp.WithString("title", mcp.Required(), mcp.Description("Page title")),
			mcp.WithString("content", mcp.Required(), mcp.Description("Page content (HTML)")),
			mcp.WithString("status",
				mcp.Description("Page status (default: draft)"),
				mcp.Enum("publish", "draft", "pending", "private"),
			),
			mcp.WithString("excerpt", mcp.Description("Page excerpt")),
			mcp.WithString("slug", mcp.Description("URL slug")),
			mcp.WithNumber("parent", mcp.Description("Parent page ID")),
			mcp.WithNumber("menu_order", mcp.Description("Menu order")),
			mcp.WithString("template", mcp.Description("Theme template file name")),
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
			input := wordpress.PageInput{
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
			if v := req.GetString("template", ""); v != "" {
				input.Template = &v
			}
			if v := req.GetInt("parent", 0); v != 0 {
				input.Parent = &v
			}
			if v := req.GetInt("menu_order", 0); v != 0 {
				input.MenuOrder = &v
			}
			if v := req.GetInt("featured_media", 0); v != 0 {
				input.FeaturedMedia = &v
			}

			page, err := client.CreatePage(ctx, input)
			if err != nil {
				return mcp.NewToolResultError(err.Error()), nil
			}

			data, _ := json.MarshalIndent(flattenPage(page), "", "  ")
			return mcp.NewToolResultText("Page created successfully.\n\n" + string(data)), nil
		},
	)

	// update_page
	s.AddTool(
		mcp.NewTool("update_page",
			mcp.WithDescription("Update an existing WordPress page. Only provided fields are changed."),
			mcp.WithNumber("id", mcp.Required(), mcp.Description("The page ID to update")),
			mcp.WithString("title", mcp.Description("New page title")),
			mcp.WithString("content", mcp.Description("New page content (HTML)")),
			mcp.WithString("status",
				mcp.Description("New page status"),
				mcp.Enum("publish", "draft", "pending", "private"),
			),
			mcp.WithString("excerpt", mcp.Description("New page excerpt")),
			mcp.WithString("slug", mcp.Description("New URL slug")),
			mcp.WithNumber("parent", mcp.Description("New parent page ID")),
			mcp.WithNumber("menu_order", mcp.Description("New menu order")),
			mcp.WithString("template", mcp.Description("New theme template")),
			mcp.WithNumber("featured_media", mcp.Description("Featured image media ID")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id, err := req.RequireInt("id")
			if err != nil {
				return mcp.NewToolResultError(err.Error()), nil
			}

			input := wordpress.PageInput{}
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
			if v, ok := args["template"].(string); ok {
				input.Template = &v
			}
			if v, ok := args["parent"].(float64); ok {
				n := int(v)
				input.Parent = &n
			}
			if v, ok := args["menu_order"].(float64); ok {
				n := int(v)
				input.MenuOrder = &n
			}
			if v, ok := args["featured_media"].(float64); ok {
				n := int(v)
				input.FeaturedMedia = &n
			}

			page, err := client.UpdatePage(ctx, id, input)
			if err != nil {
				return mcp.NewToolResultError(err.Error()), nil
			}

			data, _ := json.MarshalIndent(flattenPage(page), "", "  ")
			return mcp.NewToolResultText("Page updated successfully.\n\n" + string(data)), nil
		},
	)

	// delete_page
	s.AddTool(
		mcp.NewTool("delete_page",
			mcp.WithDescription("Delete a WordPress page. Moves to trash by default; set force=true to permanently delete."),
			mcp.WithNumber("id", mcp.Required(), mcp.Description("The page ID to delete")),
			mcp.WithBoolean("force", mcp.Description("Permanently delete instead of trashing (default: false)")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id, err := req.RequireInt("id")
			if err != nil {
				return mcp.NewToolResultError(err.Error()), nil
			}
			force := req.GetBool("force", false)

			page, err := client.DeletePage(ctx, id, force)
			if err != nil {
				return mcp.NewToolResultError(err.Error()), nil
			}

			action := "trashed"
			if force {
				action = "permanently deleted"
			}
			return mcp.NewToolResultText(fmt.Sprintf("Page %d (%q) %s.", page.ID, page.Title.Rendered, action)), nil
		},
	)
}
