# wp-tool

A Go [MCP](https://modelcontextprotocol.io/) server that gives Claude Code (or any MCP client) the ability to manage WordPress posts and pages via the [WP REST API](https://developer.wordpress.org/rest-api/).

## Tools

| Tool | Description |
|------|-------------|
| `list_posts` | List/search posts with filtering and pagination |
| `get_post` | Retrieve a single post by ID |
| `create_post` | Create a new post (defaults to draft) |
| `update_post` | Update an existing post (only sends provided fields) |
| `delete_post` | Trash or permanently delete a post |
| `list_pages` | List/search pages with filtering and pagination |
| `get_page` | Retrieve a single page by ID |
| `create_page` | Create a new page (defaults to draft) |
| `update_page` | Update an existing page (only sends provided fields) |
| `delete_page` | Trash or permanently delete a page |

## Prerequisites

- Go 1.23+
- A WordPress site with the REST API enabled (it is by default)
- A WordPress [application password](https://make.wordpress.org/core/2020/11/05/application-passwords-integration-guide/) for authentication

To create an application password, go to your WordPress admin panel: **Users → Profile → Application Passwords**.

## Build

```bash
go build -o wp-tool .
```

## Configuration

The server requires three environment variables:

| Variable | Description |
|----------|-------------|
| `WP_URL` | Your WordPress site URL (e.g. `https://example.com`) |
| `WP_USERNAME` | WordPress username |
| `WP_APP_PASSWORD` | Application password |

### Register with Claude Code

```bash
claude mcp add wp-tool \
  --transport stdio \
  --env WP_URL=https://example.com \
  --env WP_USERNAME=your-username \
  --env WP_APP_PASSWORD='xxxx xxxx xxxx xxxx xxxx xxxx' \
  -- /path/to/wp-tool
```

Add `-s user` to make it available globally (all projects), or `-s project` for the current project only.

## Notes

- **Create defaults to draft.** Posts and pages are created with `status: draft` unless you explicitly set `status: publish`.
- **Updates are partial.** Only the fields you provide are sent to WordPress — everything else is left unchanged.
- **Content is HTML.** WordPress content is natively HTML, so all content fields accept and return HTML.
- **TLS verification is disabled** to support internal/self-signed certificates.
