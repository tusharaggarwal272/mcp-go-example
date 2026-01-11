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

// this tool requied user's username and password to create the token for the same.
func AuthoriseUser(ctx context.Context, req *mcp.CallToolRequest, input schemas.AuthoriseUserGoReflection) (*mcp.CallToolResult, any, error) {

	payload, err := json.Marshal(input)
	if err != nil {
		return nil, nil, err
	}

	httpReq, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		"https://api.xyx.co.in/api/signIn",
		bytes.NewBuffer(payload),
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
		return nil, nil, errors.New("Failed to authorise the user")
	}

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, nil, err
	}

	var output schemas.LoginResponseOutput
	if err := json.Unmarshal(bodyBytes, &output); err != nil {
		return nil, nil, err
	}

	if output.LoginResponse.LoginSessionCreated {
		ctx = context.WithValue(ctx, "X-Access-Token", resp.Header.Get("X-Access-Token"))
		output.TokenString = resp.Header.Get("X-Access-Token")
	}

	return &mcp.CallToolResult{}, output, nil
}
