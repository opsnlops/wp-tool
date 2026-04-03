package wordpress

// Rendered wraps the WP REST API's {"rendered": "..."} pattern.
type Rendered struct {
	Rendered string `json:"rendered"`
}

// Post represents a WordPress post from the REST API.
type Post struct {
	ID            int      `json:"id"`
	Title         Rendered `json:"title"`
	Content       Rendered `json:"content"`
	Excerpt       Rendered `json:"excerpt"`
	Slug          string   `json:"slug"`
	Status        string   `json:"status"`
	Date          string   `json:"date"`
	Modified      string   `json:"modified"`
	Link          string   `json:"link"`
	Author        int      `json:"author"`
	FeaturedMedia int      `json:"featured_media"`
	Categories    []int    `json:"categories"`
	Tags          []int    `json:"tags"`
}

// Page represents a WordPress page from the REST API.
type Page struct {
	ID            int      `json:"id"`
	Title         Rendered `json:"title"`
	Content       Rendered `json:"content"`
	Excerpt       Rendered `json:"excerpt"`
	Slug          string   `json:"slug"`
	Status        string   `json:"status"`
	Date          string   `json:"date"`
	Modified      string   `json:"modified"`
	Link          string   `json:"link"`
	Author        int      `json:"author"`
	FeaturedMedia int      `json:"featured_media"`
	Parent        int      `json:"parent"`
	MenuOrder     int      `json:"menu_order"`
	Template      string   `json:"template"`
}

// ListParams holds query parameters for listing posts or pages.
type ListParams struct {
	Search  string
	Status  string
	Page    int
	PerPage int
	OrderBy string
	Order   string
	Parent  int // pages only
}

// PostInput holds fields for creating or updating a post.
type PostInput struct {
	Title         *string `json:"title,omitempty"`
	Content       *string `json:"content,omitempty"`
	Status        *string `json:"status,omitempty"`
	Excerpt       *string `json:"excerpt,omitempty"`
	Slug          *string `json:"slug,omitempty"`
	Categories    []int   `json:"categories,omitempty"`
	Tags          []int   `json:"tags,omitempty"`
	FeaturedMedia *int    `json:"featured_media,omitempty"`
}

// PageInput holds fields for creating or updating a page.
type PageInput struct {
	Title         *string `json:"title,omitempty"`
	Content       *string `json:"content,omitempty"`
	Status        *string `json:"status,omitempty"`
	Excerpt       *string `json:"excerpt,omitempty"`
	Slug          *string `json:"slug,omitempty"`
	Parent        *int    `json:"parent,omitempty"`
	MenuOrder     *int    `json:"menu_order,omitempty"`
	Template      *string `json:"template,omitempty"`
	FeaturedMedia *int    `json:"featured_media,omitempty"`
}

// ListResponse wraps a list result with pagination metadata.
type ListResponse[T any] struct {
	Items      []T
	Total      int
	TotalPages int
}
