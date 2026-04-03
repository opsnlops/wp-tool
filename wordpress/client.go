package wordpress

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// Client is a WordPress REST API client.
type Client struct {
	baseURL     string
	username    string
	appPassword string
	http        *http.Client
}

// NewClient creates a new WordPress API client.
func NewClient(baseURL, username, appPassword string) *Client {
	baseURL = strings.TrimRight(baseURL, "/")
	return &Client{
		baseURL:     baseURL + "/wp-json/wp/v2",
		username:    username,
		appPassword: appPassword,
		http: &http.Client{
			Transport: &http.Transport{
				TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
			},
		},
	}
}

func (c *Client) do(ctx context.Context, method, path string, body any) (*http.Response, error) {
	var bodyReader io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("marshal body: %w", err)
		}
		bodyReader = bytes.NewReader(data)
	}

	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, bodyReader)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}

	req.SetBasicAuth(c.username, c.appPassword)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("execute request: %w", err)
	}

	if resp.StatusCode >= 400 {
		defer resp.Body.Close()
		respBody, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("WordPress API error (HTTP %d): %s", resp.StatusCode, string(respBody))
	}

	return resp, nil
}

func buildListQuery(params ListParams) string {
	q := url.Values{}
	if params.Search != "" {
		q.Set("search", params.Search)
	}
	if params.Status != "" {
		q.Set("status", params.Status)
	}
	if params.Page > 0 {
		q.Set("page", strconv.Itoa(params.Page))
	}
	if params.PerPage > 0 {
		q.Set("per_page", strconv.Itoa(params.PerPage))
	}
	if params.OrderBy != "" {
		q.Set("orderby", params.OrderBy)
	}
	if params.Order != "" {
		q.Set("order", params.Order)
	}
	if params.Parent > 0 {
		q.Set("parent", strconv.Itoa(params.Parent))
	}
	if len(q) == 0 {
		return ""
	}
	return "?" + q.Encode()
}

// ListPosts retrieves a list of posts.
func (c *Client) ListPosts(ctx context.Context, params ListParams) (*ListResponse[Post], error) {
	resp, err := c.do(ctx, http.MethodGet, "/posts"+buildListQuery(params), nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var posts []Post
	if err := json.NewDecoder(resp.Body).Decode(&posts); err != nil {
		return nil, fmt.Errorf("decode posts: %w", err)
	}

	total, _ := strconv.Atoi(resp.Header.Get("X-WP-Total"))
	totalPages, _ := strconv.Atoi(resp.Header.Get("X-WP-TotalPages"))

	return &ListResponse[Post]{Items: posts, Total: total, TotalPages: totalPages}, nil
}

// GetPost retrieves a single post by ID.
func (c *Client) GetPost(ctx context.Context, id int) (*Post, error) {
	resp, err := c.do(ctx, http.MethodGet, fmt.Sprintf("/posts/%d", id), nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var post Post
	if err := json.NewDecoder(resp.Body).Decode(&post); err != nil {
		return nil, fmt.Errorf("decode post: %w", err)
	}
	return &post, nil
}

// CreatePost creates a new post.
func (c *Client) CreatePost(ctx context.Context, input PostInput) (*Post, error) {
	resp, err := c.do(ctx, http.MethodPost, "/posts", input)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var post Post
	if err := json.NewDecoder(resp.Body).Decode(&post); err != nil {
		return nil, fmt.Errorf("decode post: %w", err)
	}
	return &post, nil
}

// UpdatePost updates an existing post.
func (c *Client) UpdatePost(ctx context.Context, id int, input PostInput) (*Post, error) {
	resp, err := c.do(ctx, http.MethodPost, fmt.Sprintf("/posts/%d", id), input)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var post Post
	if err := json.NewDecoder(resp.Body).Decode(&post); err != nil {
		return nil, fmt.Errorf("decode post: %w", err)
	}
	return &post, nil
}

// DeletePost deletes a post. If force is true, it is permanently deleted.
func (c *Client) DeletePost(ctx context.Context, id int, force bool) (*Post, error) {
	path := fmt.Sprintf("/posts/%d", id)
	if force {
		path += "?force=true"
	}
	resp, err := c.do(ctx, http.MethodDelete, path, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var post Post
	if err := json.NewDecoder(resp.Body).Decode(&post); err != nil {
		return nil, fmt.Errorf("decode post: %w", err)
	}
	return &post, nil
}

// ListPages retrieves a list of pages.
func (c *Client) ListPages(ctx context.Context, params ListParams) (*ListResponse[Page], error) {
	resp, err := c.do(ctx, http.MethodGet, "/pages"+buildListQuery(params), nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var pages []Page
	if err := json.NewDecoder(resp.Body).Decode(&pages); err != nil {
		return nil, fmt.Errorf("decode pages: %w", err)
	}

	total, _ := strconv.Atoi(resp.Header.Get("X-WP-Total"))
	totalPages, _ := strconv.Atoi(resp.Header.Get("X-WP-TotalPages"))

	return &ListResponse[Page]{Items: pages, Total: total, TotalPages: totalPages}, nil
}

// GetPage retrieves a single page by ID.
func (c *Client) GetPage(ctx context.Context, id int) (*Page, error) {
	resp, err := c.do(ctx, http.MethodGet, fmt.Sprintf("/pages/%d", id), nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var page Page
	if err := json.NewDecoder(resp.Body).Decode(&page); err != nil {
		return nil, fmt.Errorf("decode page: %w", err)
	}
	return &page, nil
}

// CreatePage creates a new page.
func (c *Client) CreatePage(ctx context.Context, input PageInput) (*Page, error) {
	resp, err := c.do(ctx, http.MethodPost, "/pages", input)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var page Page
	if err := json.NewDecoder(resp.Body).Decode(&page); err != nil {
		return nil, fmt.Errorf("decode page: %w", err)
	}
	return &page, nil
}

// UpdatePage updates an existing page.
func (c *Client) UpdatePage(ctx context.Context, id int, input PageInput) (*Page, error) {
	resp, err := c.do(ctx, http.MethodPost, fmt.Sprintf("/pages/%d", id), input)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var page Page
	if err := json.NewDecoder(resp.Body).Decode(&page); err != nil {
		return nil, fmt.Errorf("decode page: %w", err)
	}
	return &page, nil
}

// DeletePage deletes a page. If force is true, it is permanently deleted.
func (c *Client) DeletePage(ctx context.Context, id int, force bool) (*Page, error) {
	path := fmt.Sprintf("/pages/%d", id)
	if force {
		path += "?force=true"
	}
	resp, err := c.do(ctx, http.MethodDelete, path, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var page Page
	if err := json.NewDecoder(resp.Body).Decode(&page); err != nil {
		return nil, fmt.Errorf("decode page: %w", err)
	}
	return &page, nil
}
