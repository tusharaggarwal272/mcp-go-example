package main

import (
	"context"
	"log"
	"mcp-server/schemas"
	"mcp-server/tools"
	"os"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func main() {
	// 🔴 Absolutely required: no stdout logging
	log.SetOutput(os.Stderr)

	ctx := context.Background()

	mcpServer := mcp.NewServer(
		&mcp.Implementation{
			Name:    "mcp-url-shortener",
			Version: "0.1.0",
		},
		&mcp.ServerOptions{
			Capabilities: &mcp.ServerCapabilities{
				Tools: &mcp.ToolCapabilities{}, // ✅ REQUIRED
			},
		},
	)

	// mcp.AddTool(mcpServer, &mcp.Tool{
	// 	Name:        "Print the welcome message",
	// 	Description: "For testing purpose",
	// }, tools.DummyTool)

	mcp.AddTool(mcpServer, &mcp.Tool{
		Name:        "authorize_user",
		Description: "This tool is to authorise the user for calling the protected routes. In this the user will enter their credentials like username and password which will generate one token and the same will be used to call the protected routes",
		InputSchema: schemas.AuthoriseUserInputSchema,
	}, tools.AuthoriseUser)

	mcp.AddTool(mcpServer, &mcp.Tool{
		Name:        "shorten_url",
		Description: "Create a shortened URL from a long URL",
		InputSchema: schemas.ShortenURLInputSchema,
	}, tools.ShortenURL)

	mcp.AddTool(mcpServer, &mcp.Tool{
		Name:        "expand_url",
		Description: "Resolve a short URL to the original long URL",
		InputSchema: schemas.ResolveInputJsonSchema,
	}, tools.ResolveURL)

	// 🚨 Must block forever
	if err := mcpServer.Run(ctx, &mcp.StdioTransport{}); err != nil {
		log.Fatal(err)
	}
}
