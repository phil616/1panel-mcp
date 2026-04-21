package tools

import (
	"context"
	"fmt"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/phil616/mcp-1panel-go/panel"
)

type ListDNSAccountsInput struct {
	Page     int `json:"page,omitempty" jsonschema:"Page number,default=1"`
	PageSize int `json:"page_size,omitempty" jsonschema:"Page size,default=20"`
}

func ListDNSAccountsTool(client *panel.Client) *mcp.ServerTool {
	return mcp.NewServerTool[ListDNSAccountsInput, any](
		"list_dns_accounts",
		"List website DNS provider accounts in 1Panel",
		func(ctx context.Context, _ *mcp.ServerSession, params *mcp.CallToolParamsFor[ListDNSAccountsInput]) (*mcp.CallToolResultFor[any], error) {
			return withError(ctx, func(context.Context) (*mcp.CallToolResultFor[any], error) {
				page := params.Arguments.Page
				if page <= 0 {
					page = 1
				}
				pageSize := params.Arguments.PageSize
				if pageSize <= 0 {
					pageSize = 20
				}
				accounts, err := client.SearchDNSAccounts(panel.PageRequest{Page: page, PageSize: pageSize})
				if err != nil {
					return nil, err
				}
				return textResult(accounts)
			})
		},
	)
}

type CreateDNSAccountInput struct {
	Name          string            `json:"name" jsonschema:"Display name,required"`
	Type          string            `json:"type" jsonschema:"Provider type such as CloudFlare,required"`
	Authorization map[string]string `json:"authorization" jsonschema:"Provider auth fields,required"`
}

func CreateDNSAccountTool(client *panel.Client) *mcp.ServerTool {
	return mcp.NewServerTool[CreateDNSAccountInput, any](
		"create_dns_account",
		"Create a DNS provider account in 1Panel",
		func(ctx context.Context, _ *mcp.ServerSession, params *mcp.CallToolParamsFor[CreateDNSAccountInput]) (*mcp.CallToolResultFor[any], error) {
			return withError(ctx, func(context.Context) (*mcp.CallToolResultFor[any], error) {
				in := params.Arguments
				if in.Name == "" {
					return nil, fmt.Errorf("name is required")
				}
				if in.Type == "" {
					return nil, fmt.Errorf("type is required")
				}
				if len(in.Authorization) == 0 {
					return nil, fmt.Errorf("authorization is required")
				}
				resp, err := client.CreateDNSAccount(panel.DNSAccountCreateRequest{
					Authorization: in.Authorization,
					Name:          in.Name,
					Type:          in.Type,
				})
				if err != nil {
					return nil, err
				}
				return successMessage("dns account created", resp)
			})
		},
	)
}

type UpdateDNSAccountInput struct {
	DNSAccountID  int               `json:"dns_account_id" jsonschema:"DNS account id,required"`
	Name          string            `json:"name" jsonschema:"Display name,required"`
	Type          string            `json:"type" jsonschema:"Provider type,required"`
	Authorization map[string]string `json:"authorization" jsonschema:"Provider auth fields,required"`
}

func UpdateDNSAccountTool(client *panel.Client) *mcp.ServerTool {
	return mcp.NewServerTool[UpdateDNSAccountInput, any](
		"update_dns_account",
		"Update a DNS provider account in 1Panel",
		func(ctx context.Context, _ *mcp.ServerSession, params *mcp.CallToolParamsFor[UpdateDNSAccountInput]) (*mcp.CallToolResultFor[any], error) {
			return withError(ctx, func(context.Context) (*mcp.CallToolResultFor[any], error) {
				in := params.Arguments
				if err := requirePositive("dns_account_id", in.DNSAccountID); err != nil {
					return nil, err
				}
				if in.Name == "" {
					return nil, fmt.Errorf("name is required")
				}
				if in.Type == "" {
					return nil, fmt.Errorf("type is required")
				}
				if len(in.Authorization) == 0 {
					return nil, fmt.Errorf("authorization is required")
				}
				resp, err := client.UpdateDNSAccount(panel.DNSAccountUpdateRequest{
					ID:            in.DNSAccountID,
					Authorization: in.Authorization,
					Name:          in.Name,
					Type:          in.Type,
				})
				if err != nil {
					return nil, err
				}
				return successMessage("dns account updated", resp)
			})
		},
	)
}

type DNSAccountIDInput struct {
	DNSAccountID int `json:"dns_account_id" jsonschema:"DNS account id,required"`
}

func DeleteDNSAccountTool(client *panel.Client) *mcp.ServerTool {
	return mcp.NewServerTool[DNSAccountIDInput, any](
		"delete_dns_account",
		"Delete a DNS provider account in 1Panel",
		func(ctx context.Context, _ *mcp.ServerSession, params *mcp.CallToolParamsFor[DNSAccountIDInput]) (*mcp.CallToolResultFor[any], error) {
			return withError(ctx, func(context.Context) (*mcp.CallToolResultFor[any], error) {
				if err := requirePositive("dns_account_id", params.Arguments.DNSAccountID); err != nil {
					return nil, err
				}
				resp, err := client.DeleteDNSAccount(params.Arguments.DNSAccountID)
				if err != nil {
					return nil, err
				}
				return successMessage("dns account deleted", resp)
			})
		},
	)
}
