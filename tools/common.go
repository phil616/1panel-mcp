package tools

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func textResult(v any) (*mcp.CallToolResultFor[any], error) {
	payload, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return errorResult(err), err
	}
	return &mcp.CallToolResultFor[any]{
		Content: []mcp.Content{
			&mcp.TextContent{Text: string(payload)},
		},
		StructuredContent: v,
	}, nil
}

func successMessage(message string, data any) (*mcp.CallToolResultFor[any], error) {
	result := map[string]any{"ok": true, "message": message}
	if data != nil {
		result["data"] = data
	}
	return textResult(result)
}

func errorResult(err error) *mcp.CallToolResultFor[any] {
	return &mcp.CallToolResultFor[any]{
		Content: []mcp.Content{
			&mcp.TextContent{Text: err.Error()},
		},
		IsError: true,
	}
}

func requirePositive(name string, value int) error {
	if value <= 0 {
		return fmt.Errorf("%s must be greater than 0", name)
	}
	return nil
}

func withError(ctx context.Context, fn func(context.Context) (*mcp.CallToolResultFor[any], error)) (*mcp.CallToolResultFor[any], error) {
	result, err := fn(ctx)
	if err != nil {
		return errorResult(err), err
	}
	return result, nil
}
