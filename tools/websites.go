package tools

import (
	"context"
	"fmt"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/phil616/mcp-1panel-go/panel"
)

type ListWebsitesInput struct {
	Page           int    `json:"page,omitempty" jsonschema:"Page number,default=1"`
	PageSize       int    `json:"page_size,omitempty" jsonschema:"Page size,default=20"`
	Name           string `json:"name,omitempty" jsonschema:"Optional fuzzy website name or domain filter"`
	Type           string `json:"type,omitempty" jsonschema:"Optional website type filter such as static or proxy"`
	Order          string `json:"order,omitempty" jsonschema:"Sort direction, default=descending"`
	OrderBy        string `json:"order_by,omitempty" jsonschema:"Sort field, default=created_at"`
	WebsiteGroupID int    `json:"website_group_id,omitempty" jsonschema:"Optional website group id filter"`
}

func ListWebsitesTool(client *panel.Client) *mcp.ServerTool {
	return mcp.NewServerTool[ListWebsitesInput, any](
		"list_websites",
		"List 1Panel websites",
		func(ctx context.Context, _ *mcp.ServerSession, params *mcp.CallToolParamsFor[ListWebsitesInput]) (*mcp.CallToolResultFor[any], error) {
			return withError(ctx, func(context.Context) (*mcp.CallToolResultFor[any], error) {
				in := params.Arguments
				page := in.Page
				if page <= 0 {
					page = 1
				}
				pageSize := in.PageSize
				if pageSize <= 0 {
					pageSize = 20
				}
				order := in.Order
				if order == "" {
					order = "descending"
				}
				orderBy := in.OrderBy
				if orderBy == "" {
					orderBy = "created_at"
				}
				websites, err := client.SearchWebsites(panel.WebsiteSearchRequest{
					Name:           in.Name,
					Order:          order,
					OrderBy:        orderBy,
					Page:           page,
					PageSize:       pageSize,
					Type:           in.Type,
					WebsiteGroupID: in.WebsiteGroupID,
				})
				if err != nil {
					return nil, err
				}
				return textResult(websites)
			})
		},
	)
}

type WebsiteIDInput struct {
	WebsiteID int `json:"website_id" jsonschema:"1Panel website id,required"`
}

func GetWebsiteTool(client *panel.Client) *mcp.ServerTool {
	return mcp.NewServerTool[WebsiteIDInput, any](
		"get_website",
		"Get website details from 1Panel",
		func(ctx context.Context, _ *mcp.ServerSession, params *mcp.CallToolParamsFor[WebsiteIDInput]) (*mcp.CallToolResultFor[any], error) {
			return withError(ctx, func(context.Context) (*mcp.CallToolResultFor[any], error) {
				if err := requirePositive("website_id", params.Arguments.WebsiteID); err != nil {
					return nil, err
				}
				website, err := client.GetWebsite(params.Arguments.WebsiteID)
				if err != nil {
					return nil, err
				}
				return textResult(website)
			})
		},
	)
}

type CreateWebsiteInput struct {
	PrimaryDomain  string `json:"primary_domain" jsonschema:"Primary domain,required"`
	Alias          string `json:"alias,omitempty" jsonschema:"Website alias, defaults to primary_domain"`
	Type           string `json:"type" jsonschema:"Website type, usually static or proxy,required"`
	ProxyPass      string `json:"proxy_pass,omitempty" jsonschema:"Reverse proxy target, required when type=proxy"`
	ProxyHost      string `json:"proxy_host,omitempty" jsonschema:"Optional proxy host header"`
	WebsiteGroupID int    `json:"website_group_id,omitempty" jsonschema:"Optional website group id, defaults to the default website group"`
	Remark         string `json:"remark,omitempty" jsonschema:"Optional remark"`
	EnableSSL      bool   `json:"enable_ssl,omitempty" jsonschema:"Whether to enable SSL during creation"`
}

func CreateWebsiteTool(client *panel.Client) *mcp.ServerTool {
	return mcp.NewServerTool[CreateWebsiteInput, any](
		"create_website",
		"Create a new 1Panel website",
		func(ctx context.Context, _ *mcp.ServerSession, params *mcp.CallToolParamsFor[CreateWebsiteInput]) (*mcp.CallToolResultFor[any], error) {
			return withError(ctx, func(context.Context) (*mcp.CallToolResultFor[any], error) {
				in := params.Arguments
				if in.PrimaryDomain == "" {
					return nil, fmt.Errorf("primary_domain is required")
				}
				if in.Type == "" {
					return nil, fmt.Errorf("type is required")
				}
				if in.Type == "proxy" && in.ProxyPass == "" {
					return nil, fmt.Errorf("proxy_pass is required when type=proxy")
				}
				groupID := in.WebsiteGroupID
				if groupID <= 0 {
					var err error
					groupID, err = client.DefaultWebsiteGroupID()
					if err != nil {
						return nil, err
					}
				}
				alias := in.Alias
				if alias == "" {
					alias = in.PrimaryDomain
				}
				resp, err := client.CreateWebsite(panel.WebsiteCreateRequest{
					Alias:          alias,
					AppType:        "new",
					Domains:        []panel.WebsiteDomain{{Domain: in.PrimaryDomain, Port: 80, SSL: false}},
					EnableSSL:      in.EnableSSL,
					Proxy:          in.ProxyPass,
					Remark:         in.Remark,
					Type:           in.Type,
					WebSiteGroupID: groupID,
				})
				if err != nil {
					return nil, err
				}
				return successMessage("website created", resp)
			})
		},
	)
}

type UpdateWebsiteInput struct {
	WebsiteID      int    `json:"website_id" jsonschema:"1Panel website id,required"`
	PrimaryDomain  string `json:"primary_domain" jsonschema:"Current or new primary domain,required"`
	Remark         string `json:"remark,omitempty" jsonschema:"Optional remark"`
	WebsiteGroupID int    `json:"website_group_id,omitempty" jsonschema:"Optional website group id"`
	Favorite       *bool  `json:"favorite,omitempty" jsonschema:"Optional favorite flag"`
}

func UpdateWebsiteTool(client *panel.Client) *mcp.ServerTool {
	return mcp.NewServerTool[UpdateWebsiteInput, any](
		"update_website",
		"Update a 1Panel website",
		func(ctx context.Context, _ *mcp.ServerSession, params *mcp.CallToolParamsFor[UpdateWebsiteInput]) (*mcp.CallToolResultFor[any], error) {
			return withError(ctx, func(context.Context) (*mcp.CallToolResultFor[any], error) {
				in := params.Arguments
				if err := requirePositive("website_id", in.WebsiteID); err != nil {
					return nil, err
				}
				if in.PrimaryDomain == "" {
					return nil, fmt.Errorf("primary_domain is required")
				}
				resp, err := client.UpdateWebsite(panel.WebsiteUpdateRequest{
					ID:             in.WebsiteID,
					PrimaryDomain:  in.PrimaryDomain,
					Remark:         in.Remark,
					WebSiteGroupID: in.WebsiteGroupID,
					Favorite:       in.Favorite,
				})
				if err != nil {
					return nil, err
				}
				return successMessage("website updated", resp)
			})
		},
	)
}

type DeleteWebsiteInput struct {
	WebsiteID    int  `json:"website_id" jsonschema:"1Panel website id,required"`
	DeleteApp    bool `json:"delete_app,omitempty" jsonschema:"Delete related app"`
	DeleteBackup bool `json:"delete_backup,omitempty" jsonschema:"Delete related backups"`
	DeleteDB     bool `json:"delete_db,omitempty" jsonschema:"Delete related database"`
	ForceDelete  bool `json:"force_delete,omitempty" jsonschema:"Force delete website resources"`
}

func DeleteWebsiteTool(client *panel.Client) *mcp.ServerTool {
	return mcp.NewServerTool[DeleteWebsiteInput, any](
		"delete_website",
		"Delete a 1Panel website",
		func(ctx context.Context, _ *mcp.ServerSession, params *mcp.CallToolParamsFor[DeleteWebsiteInput]) (*mcp.CallToolResultFor[any], error) {
			return withError(ctx, func(context.Context) (*mcp.CallToolResultFor[any], error) {
				in := params.Arguments
				if err := requirePositive("website_id", in.WebsiteID); err != nil {
					return nil, err
				}
				resp, err := client.DeleteWebsite(panel.WebsiteDeleteRequest{
					ID:           in.WebsiteID,
					DeleteApp:    in.DeleteApp,
					DeleteBackup: in.DeleteBackup,
					DeleteDB:     in.DeleteDB,
					ForceDelete:  in.ForceDelete,
				})
				if err != nil {
					return nil, err
				}
				return successMessage("website deleted", resp)
			})
		},
	)
}

type OperateWebsiteInput struct {
	WebsiteID int    `json:"website_id" jsonschema:"1Panel website id,required"`
	Operate   string `json:"operate" jsonschema:"Operation such as start, stop, restart,required"`
}

func OperateWebsiteTool(client *panel.Client) *mcp.ServerTool {
	return mcp.NewServerTool[OperateWebsiteInput, any](
		"operate_website",
		"Operate a 1Panel website",
		func(ctx context.Context, _ *mcp.ServerSession, params *mcp.CallToolParamsFor[OperateWebsiteInput]) (*mcp.CallToolResultFor[any], error) {
			return withError(ctx, func(context.Context) (*mcp.CallToolResultFor[any], error) {
				in := params.Arguments
				if err := requirePositive("website_id", in.WebsiteID); err != nil {
					return nil, err
				}
				if in.Operate == "" {
					return nil, fmt.Errorf("operate is required")
				}
				resp, err := client.OperateWebsite(panel.WebsiteOperateRequest{ID: in.WebsiteID, Operate: in.Operate})
				if err != nil {
					return nil, err
				}
				return successMessage("website operation submitted", resp)
			})
		},
	)
}

func ListWebsiteDomainsTool(client *panel.Client) *mcp.ServerTool {
	return mcp.NewServerTool[WebsiteIDInput, any](
		"list_website_domains",
		"List domains for a 1Panel website",
		func(ctx context.Context, _ *mcp.ServerSession, params *mcp.CallToolParamsFor[WebsiteIDInput]) (*mcp.CallToolResultFor[any], error) {
			return withError(ctx, func(context.Context) (*mcp.CallToolResultFor[any], error) {
				if err := requirePositive("website_id", params.Arguments.WebsiteID); err != nil {
					return nil, err
				}
				domains, err := client.ListWebsiteDomains(params.Arguments.WebsiteID)
				if err != nil {
					return nil, err
				}
				return textResult(domains)
			})
		},
	)
}

type CreateWebsiteDomainInput struct {
	WebsiteID int    `json:"website_id" jsonschema:"1Panel website id,required"`
	Domain    string `json:"domain" jsonschema:"Domain name,required"`
	Port      int    `json:"port,omitempty" jsonschema:"Port, default=80"`
	SSL       bool   `json:"ssl,omitempty" jsonschema:"Whether to enable SSL for this domain"`
}

func CreateWebsiteDomainTool(client *panel.Client) *mcp.ServerTool {
	return mcp.NewServerTool[CreateWebsiteDomainInput, any](
		"create_website_domain",
		"Add a domain to a 1Panel website",
		func(ctx context.Context, _ *mcp.ServerSession, params *mcp.CallToolParamsFor[CreateWebsiteDomainInput]) (*mcp.CallToolResultFor[any], error) {
			return withError(ctx, func(context.Context) (*mcp.CallToolResultFor[any], error) {
				in := params.Arguments
				if err := requirePositive("website_id", in.WebsiteID); err != nil {
					return nil, err
				}
				if in.Domain == "" {
					return nil, fmt.Errorf("domain is required")
				}
				port := in.Port
				if port <= 0 {
					port = 80
				}
				resp, err := client.CreateWebsiteDomains(panel.WebsiteDomainCreateRequest{
					WebsiteID: in.WebsiteID,
					Domains:   []panel.WebsiteDomain{{Domain: in.Domain, Port: port, SSL: in.SSL}},
				})
				if err != nil {
					return nil, err
				}
				return successMessage("website domain created", resp)
			})
		},
	)
}

type UpdateWebsiteDomainInput struct {
	DomainID int  `json:"domain_id" jsonschema:"Website domain id,required"`
	SSL      bool `json:"ssl" jsonschema:"Whether SSL is enabled for this domain,required"`
}

func UpdateWebsiteDomainTool(client *panel.Client) *mcp.ServerTool {
	return mcp.NewServerTool[UpdateWebsiteDomainInput, any](
		"update_website_domain",
		"Update a website domain in 1Panel",
		func(ctx context.Context, _ *mcp.ServerSession, params *mcp.CallToolParamsFor[UpdateWebsiteDomainInput]) (*mcp.CallToolResultFor[any], error) {
			return withError(ctx, func(context.Context) (*mcp.CallToolResultFor[any], error) {
				in := params.Arguments
				if err := requirePositive("domain_id", in.DomainID); err != nil {
					return nil, err
				}
				resp, err := client.UpdateWebsiteDomain(panel.WebsiteDomainUpdateRequest{ID: in.DomainID, SSL: in.SSL})
				if err != nil {
					return nil, err
				}
				return successMessage("website domain updated", resp)
			})
		},
	)
}

type DomainIDInput struct {
	DomainID int `json:"domain_id" jsonschema:"Website domain id,required"`
}

func DeleteWebsiteDomainTool(client *panel.Client) *mcp.ServerTool {
	return mcp.NewServerTool[DomainIDInput, any](
		"delete_website_domain",
		"Delete a domain from a 1Panel website",
		func(ctx context.Context, _ *mcp.ServerSession, params *mcp.CallToolParamsFor[DomainIDInput]) (*mcp.CallToolResultFor[any], error) {
			return withError(ctx, func(context.Context) (*mcp.CallToolResultFor[any], error) {
				if err := requirePositive("domain_id", params.Arguments.DomainID); err != nil {
					return nil, err
				}
				resp, err := client.DeleteWebsiteDomain(panel.WebsiteDomainDeleteRequest{ID: params.Arguments.DomainID})
				if err != nil {
					return nil, err
				}
				return successMessage("website domain deleted", resp)
			})
		},
	)
}

func ListWebsiteProxiesTool(client *panel.Client) *mcp.ServerTool {
	return mcp.NewServerTool[WebsiteIDInput, any](
		"list_website_proxies",
		"List reverse proxy rules for a 1Panel website",
		func(ctx context.Context, _ *mcp.ServerSession, params *mcp.CallToolParamsFor[WebsiteIDInput]) (*mcp.CallToolResultFor[any], error) {
			return withError(ctx, func(context.Context) (*mcp.CallToolResultFor[any], error) {
				if err := requirePositive("website_id", params.Arguments.WebsiteID); err != nil {
					return nil, err
				}
				proxies, err := client.ListWebsiteProxies(params.Arguments.WebsiteID)
				if err != nil {
					return nil, err
				}
				return textResult(proxies)
			})
		},
	)
}

type UpsertWebsiteProxyInput struct {
	WebsiteID        int    `json:"website_id" jsonschema:"1Panel website id,required"`
	Name             string `json:"name" jsonschema:"Proxy rule name,required"`
	Match            string `json:"match" jsonschema:"Location match rule such as / or /api,required"`
	ProxyPass        string `json:"proxy_pass" jsonschema:"Target upstream address,required"`
	ProxyHost        string `json:"proxy_host,omitempty" jsonschema:"Host header, default=$host"`
	Operate          string `json:"operate,omitempty" jsonschema:"Operation type, default=create"`
	Modifier         string `json:"modifier,omitempty" jsonschema:"Nginx location modifier such as ^~"`
	Enable           bool   `json:"enable,omitempty" jsonschema:"Whether rule is enabled"`
	Cache            bool   `json:"cache,omitempty" jsonschema:"Enable proxy cache"`
	CacheTime        int    `json:"cache_time,omitempty" jsonschema:"Cache time"`
	CacheUnit        string `json:"cache_unit,omitempty" jsonschema:"Cache time unit"`
	ServerCacheTime  int    `json:"server_cache_time,omitempty" jsonschema:"Server cache time"`
	ServerCacheUnit  string `json:"server_cache_unit,omitempty" jsonschema:"Server cache time unit"`
	CORS             bool   `json:"cors,omitempty" jsonschema:"Enable CORS headers"`
	AllowOrigins     string `json:"allow_origins,omitempty" jsonschema:"CORS allow origins"`
	AllowMethods     string `json:"allow_methods,omitempty" jsonschema:"CORS allow methods"`
	AllowHeaders     string `json:"allow_headers,omitempty" jsonschema:"CORS allow headers"`
	AllowCredentials bool   `json:"allow_credentials,omitempty" jsonschema:"CORS allow credentials"`
	Preflight        bool   `json:"preflight,omitempty" jsonschema:"Handle preflight requests"`
	SNI              bool   `json:"sni,omitempty" jsonschema:"Enable proxy SSL SNI"`
	SSLVerify        bool   `json:"ssl_verify,omitempty" jsonschema:"Enable upstream certificate verification"`
	ProxySSLName     string `json:"proxy_ssl_name,omitempty" jsonschema:"Upstream SSL name"`
	FilePath         string `json:"file_path,omitempty" jsonschema:"Optional existing proxy config file path"`
	Content          string `json:"content,omitempty" jsonschema:"Optional full nginx content"`
}

func UpsertWebsiteProxyTool(client *panel.Client) *mcp.ServerTool {
	return mcp.NewServerTool[UpsertWebsiteProxyInput, any](
		"upsert_website_proxy",
		"Create or update a reverse proxy rule in 1Panel",
		func(ctx context.Context, _ *mcp.ServerSession, params *mcp.CallToolParamsFor[UpsertWebsiteProxyInput]) (*mcp.CallToolResultFor[any], error) {
			return withError(ctx, func(context.Context) (*mcp.CallToolResultFor[any], error) {
				in := params.Arguments
				if err := requirePositive("website_id", in.WebsiteID); err != nil {
					return nil, err
				}
				if in.Name == "" {
					return nil, fmt.Errorf("name is required")
				}
				if in.Match == "" {
					return nil, fmt.Errorf("match is required")
				}
				if in.ProxyPass == "" {
					return nil, fmt.Errorf("proxy_pass is required")
				}
				proxyHost := in.ProxyHost
				if proxyHost == "" {
					proxyHost = "$host"
				}
				operate := in.Operate
				if operate == "" {
					operate = "create"
				}
				resp, err := client.UpsertWebsiteProxy(panel.WebsiteProxyConfig{
					ID:               in.WebsiteID,
					AllowCredentials: in.AllowCredentials,
					AllowHeaders:     in.AllowHeaders,
					AllowMethods:     in.AllowMethods,
					AllowOrigins:     in.AllowOrigins,
					Cache:            in.Cache,
					CacheTime:        in.CacheTime,
					CacheUnit:        in.CacheUnit,
					Content:          in.Content,
					CORS:             in.CORS,
					Enable:           in.Enable,
					FilePath:         in.FilePath,
					Match:            in.Match,
					Modifier:         in.Modifier,
					Name:             in.Name,
					Operate:          operate,
					Preflight:        in.Preflight,
					ProxyHost:        proxyHost,
					ProxyPass:        in.ProxyPass,
					ProxySSLName:     in.ProxySSLName,
					ServerCacheTime:  in.ServerCacheTime,
					ServerCacheUnit:  in.ServerCacheUnit,
					SNI:              in.SNI,
					SSLVerify:        in.SSLVerify,
				})
				if err != nil {
					return nil, err
				}
				return successMessage("website proxy updated", resp)
			})
		},
	)
}

type DeleteWebsiteProxyInput struct {
	WebsiteID int    `json:"website_id" jsonschema:"1Panel website id,required"`
	Name      string `json:"name" jsonschema:"Proxy rule name,required"`
}

func DeleteWebsiteProxyTool(client *panel.Client) *mcp.ServerTool {
	return mcp.NewServerTool[DeleteWebsiteProxyInput, any](
		"delete_website_proxy",
		"Delete a reverse proxy rule in 1Panel",
		func(ctx context.Context, _ *mcp.ServerSession, params *mcp.CallToolParamsFor[DeleteWebsiteProxyInput]) (*mcp.CallToolResultFor[any], error) {
			return withError(ctx, func(context.Context) (*mcp.CallToolResultFor[any], error) {
				in := params.Arguments
				if err := requirePositive("website_id", in.WebsiteID); err != nil {
					return nil, err
				}
				if in.Name == "" {
					return nil, fmt.Errorf("name is required")
				}
				resp, err := client.DeleteWebsiteProxy(panel.WebsiteProxyDeleteRequest{ID: in.WebsiteID, Name: in.Name})
				if err != nil {
					return nil, err
				}
				return successMessage("website proxy deleted", resp)
			})
		},
	)
}

type SetWebsiteProxyStatusInput struct {
	WebsiteID int    `json:"website_id" jsonschema:"1Panel website id,required"`
	Name      string `json:"name" jsonschema:"Proxy rule name,required"`
	Status    string `json:"status" jsonschema:"Status such as enable or disable,required"`
}

func SetWebsiteProxyStatusTool(client *panel.Client) *mcp.ServerTool {
	return mcp.NewServerTool[SetWebsiteProxyStatusInput, any](
		"set_website_proxy_status",
		"Enable or disable a reverse proxy rule in 1Panel",
		func(ctx context.Context, _ *mcp.ServerSession, params *mcp.CallToolParamsFor[SetWebsiteProxyStatusInput]) (*mcp.CallToolResultFor[any], error) {
			return withError(ctx, func(context.Context) (*mcp.CallToolResultFor[any], error) {
				in := params.Arguments
				if err := requirePositive("website_id", in.WebsiteID); err != nil {
					return nil, err
				}
				if in.Name == "" {
					return nil, fmt.Errorf("name is required")
				}
				if in.Status == "" {
					return nil, fmt.Errorf("status is required")
				}
				resp, err := client.SetWebsiteProxyStatus(panel.WebsiteProxyStatusUpdateRequest{ID: in.WebsiteID, Name: in.Name, Status: in.Status})
				if err != nil {
					return nil, err
				}
				return successMessage("website proxy status updated", resp)
			})
		},
	)
}

type UpdateWebsiteProxyFileInput struct {
	WebsiteID int    `json:"website_id" jsonschema:"1Panel website id,required"`
	Name      string `json:"name" jsonschema:"Proxy rule name,required"`
	Content   string `json:"content" jsonschema:"Full nginx proxy configuration content,required"`
}

func UpdateWebsiteProxyFileTool(client *panel.Client) *mcp.ServerTool {
	return mcp.NewServerTool[UpdateWebsiteProxyFileInput, any](
		"update_website_proxy_file",
		"Replace the nginx config file content for a website proxy rule",
		func(ctx context.Context, _ *mcp.ServerSession, params *mcp.CallToolParamsFor[UpdateWebsiteProxyFileInput]) (*mcp.CallToolResultFor[any], error) {
			return withError(ctx, func(context.Context) (*mcp.CallToolResultFor[any], error) {
				in := params.Arguments
				if err := requirePositive("website_id", in.WebsiteID); err != nil {
					return nil, err
				}
				if in.Name == "" {
					return nil, fmt.Errorf("name is required")
				}
				if in.Content == "" {
					return nil, fmt.Errorf("content is required")
				}
				resp, err := client.UpdateWebsiteProxyFile(panel.NginxProxyUpdateRequest{
					Content:   in.Content,
					Name:      in.Name,
					WebsiteID: in.WebsiteID,
				})
				if err != nil {
					return nil, err
				}
				return successMessage("website proxy file updated", resp)
			})
		},
	)
}
