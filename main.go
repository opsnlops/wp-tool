package main

import (
	"fmt"
	"os"

	"github.com/creature-engineering/wp-tool/tools"
	"github.com/creature-engineering/wp-tool/wordpress"
	"github.com/mark3labs/mcp-go/server"
)

func main() {
	wpURL := os.Getenv("WP_URL")
	username := os.Getenv("WP_USERNAME")
	appPassword := os.Getenv("WP_APP_PASSWORD")

	if wpURL == "" || username == "" || appPassword == "" {
		fmt.Fprintln(os.Stderr, "Error: WP_URL, WP_USERNAME, and WP_APP_PASSWORD environment variables must be set")
		os.Exit(1)
	}

	client := wordpress.NewClient(wpURL, username, appPassword)

	s := server.NewMCPServer(
		"wp-tool",
		"0.1.0",
		server.WithToolCapabilities(false),
	)

	tools.RegisterPostTools(s, client)
	tools.RegisterPageTools(s, client)

	if err := server.ServeStdio(s); err != nil {
		fmt.Fprintf(os.Stderr, "Server error: %v\n", err)
		os.Exit(1)
	}
}
