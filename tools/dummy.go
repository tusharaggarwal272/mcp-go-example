package tools

import (
	"context"
	"mcp-server/schemas"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func DummyTool(
	ctx context.Context,
	req *mcp.CallToolRequest,
	input schemas.ShortenInput,
) (*mcp.CallToolResult, any, error) {

	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{
				Text: "hello from MCP",
			},
		},
	}, nil, nil
}
