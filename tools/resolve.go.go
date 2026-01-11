package tools

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mcp-server/schemas"
	"net/http"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func ResolveURL(ctx context.Context, req *mcp.CallToolRequest, input schemas.ResolveInput) (*mcp.CallToolResult, any, error) {

	httpReq, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		fmt.Sprintf("https://api.xyx.co.in/api/getShortUrl?code=%s", input.Code), nil,
	)
	if err != nil {
		return nil, nil, err
	}

	httpReq.Header.Set("Content-Type", "application/json")

	// 3️⃣ Execute request
	resp, err := http.DefaultClient.Do(httpReq)
	if err != nil {
		return nil, nil, err
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, nil, errors.New("Failed to resolve the url")
	}

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, nil, err
	}

	var output schemas.ResolveOutput
	if err := json.Unmarshal(bodyBytes, &output); err != nil {
		return nil, nil, err
	}

	return &mcp.CallToolResult{}, output, err
}
