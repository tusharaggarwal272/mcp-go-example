package tools

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"mcp-server/schemas"
	"net/http"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func ShortenURL(ctx context.Context, req *mcp.CallToolRequest, input schemas.ShortenInput) (*mcp.CallToolResult, any, error) {

	// var authorizationToken string
	// var ok bool
	// if authorizationToken, ok = ctx.Value("X-Authorization").(string); !ok || len(authorizationToken) == 0 {
	// 	return nil, map[string]any{
	// 		"Code":  401,
	// 		"Error": "You must login to use this tool",
	// 	}, errors.New("You must login to use this tool")
	// }

	if len(input.Authorization) == 0 {
		return nil, nil, errors.ErrUnsupported
	}

	payload, err := json.Marshal(input)
	if err != nil {
		return nil, nil, err
	}

	httpReq, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		"https://api.xyx.co.in/api/createShortUrl",
		bytes.NewBuffer(payload),
	)
	if err != nil {
		return nil, nil, err
	}

	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+input.Authorization)

	resp, err := http.DefaultClient.Do(httpReq)
	if err != nil {
		return nil, nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, nil, errors.New("failed to create short URL")
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, nil, err
	}

	var output schemas.ShortenResponse
	err = json.Unmarshal(body, &output)

	return &mcp.CallToolResult{}, output, err
}
