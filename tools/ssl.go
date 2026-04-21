package tools

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/phil616/mcp-1panel-go/panel"
)

type ListSSLsInput struct {
	Page          int    `json:"page,omitempty" jsonschema:"Page number,default=1"`
	PageSize      int    `json:"page_size,omitempty" jsonschema:"Page size,default=20"`
	Domain        string `json:"domain,omitempty" jsonschema:"Optional domain filter"`
	AcmeAccountID string `json:"acme_account_id,omitempty" jsonschema:"Optional ACME account id filter"`
	Order         string `json:"order,omitempty" jsonschema:"Sort direction"`
	OrderBy       string `json:"order_by,omitempty" jsonschema:"Sort field"`
}

func ListSSLsTool(client *panel.Client) *mcp.ServerTool {
	return mcp.NewServerTool[ListSSLsInput, any](
		"list_ssl_certificates",
		"List website SSL certificates in 1Panel",
		func(ctx context.Context, _ *mcp.ServerSession, params *mcp.CallToolParamsFor[ListSSLsInput]) (*mcp.CallToolResultFor[any], error) {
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
				resp, err := client.SearchSSLs(panel.WebsiteSSLSearchRequest{
					Page:          page,
					PageSize:      pageSize,
					Domain:        in.Domain,
					AcmeAccountID: in.AcmeAccountID,
					Order:         in.Order,
					OrderBy:       in.OrderBy,
				})
				if err != nil {
					return nil, err
				}
				return textResult(resp)
			})
		},
	)
}

func GetWebsiteSSLTool(client *panel.Client) *mcp.ServerTool {
	return mcp.NewServerTool[WebsiteIDInput, any](
		"get_website_ssl",
		"Get the SSL certificate currently associated with a website in 1Panel",
		func(ctx context.Context, _ *mcp.ServerSession, params *mcp.CallToolParamsFor[WebsiteIDInput]) (*mcp.CallToolResultFor[any], error) {
			return withError(ctx, func(context.Context) (*mcp.CallToolResultFor[any], error) {
				if err := requirePositive("website_id", params.Arguments.WebsiteID); err != nil {
					return nil, err
				}
				ssl, err := client.GetWebsiteSSL(params.Arguments.WebsiteID)
				if err != nil {
					return nil, err
				}
				return textResult(ssl)
			})
		},
	)
}

type ListAcmeAccountsInput struct {
	Page     int `json:"page,omitempty" jsonschema:"Page number,default=1"`
	PageSize int `json:"page_size,omitempty" jsonschema:"Page size,default=20"`
}

func ListAcmeAccountsTool(client *panel.Client) *mcp.ServerTool {
	return mcp.NewServerTool[ListAcmeAccountsInput, any](
		"list_acme_accounts",
		"List ACME accounts from 1Panel",
		func(ctx context.Context, _ *mcp.ServerSession, params *mcp.CallToolParamsFor[ListAcmeAccountsInput]) (*mcp.CallToolResultFor[any], error) {
			return withError(ctx, func(context.Context) (*mcp.CallToolResultFor[any], error) {
				page := params.Arguments.Page
				if page <= 0 {
					page = 1
				}
				pageSize := params.Arguments.PageSize
				if pageSize <= 0 {
					pageSize = 20
				}
				acmes, err := client.SearchAcmeAccounts(panel.PageRequest{Page: page, PageSize: pageSize})
				if err != nil {
					return nil, err
				}
				return textResult(acmes)
			})
		},
	)
}

type CreateSSLInput struct {
	PrimaryDomain string `json:"primary_domain" jsonschema:"Primary domain,required"`
	Provider      string `json:"provider" jsonschema:"Provider such as dnsAccount or http,required"`
	AcmeAccountID int    `json:"acme_account_id,omitempty" jsonschema:"Optional ACME account id, defaults to the first account"`
	DNSAccountID  int    `json:"dns_account_id,omitempty" jsonschema:"DNS account id, required for dnsAccount provider"`
	AutoRenew     bool   `json:"auto_renew,omitempty" jsonschema:"Enable auto renew"`
	Apply         bool   `json:"apply,omitempty" jsonschema:"Immediately request the certificate"`
	KeyType       string `json:"key_type,omitempty" jsonschema:"Key type such as P256 or 2048"`
	OtherDomains  string `json:"other_domains,omitempty" jsonschema:"Comma-separated SAN domains"`
	Description   string `json:"description,omitempty" jsonschema:"Optional description"`
	SkipDNS       bool   `json:"skip_dns,omitempty" jsonschema:"Skip DNS provider validation"`
}

func CreateSSLTool(client *panel.Client) *mcp.ServerTool {
	return mcp.NewServerTool[CreateSSLInput, any](
		"create_ssl_certificate",
		"Create a website SSL certificate resource in 1Panel",
		func(ctx context.Context, _ *mcp.ServerSession, params *mcp.CallToolParamsFor[CreateSSLInput]) (*mcp.CallToolResultFor[any], error) {
			return withError(ctx, func(context.Context) (*mcp.CallToolResultFor[any], error) {
				in := params.Arguments
				if in.PrimaryDomain == "" {
					return nil, fmt.Errorf("primary_domain is required")
				}
				if in.Provider == "" {
					return nil, fmt.Errorf("provider is required")
				}
				acmeID := in.AcmeAccountID
				if acmeID <= 0 {
					var err error
					acmeID, err = client.DefaultAcmeAccountID()
					if err != nil {
						return nil, err
					}
				}
				if in.Provider == "dnsAccount" && in.DNSAccountID <= 0 {
					return nil, fmt.Errorf("dns_account_id is required when provider=dnsAccount")
				}
				keyType := in.KeyType
				if keyType == "" {
					keyType = "P256"
				}
				resp, err := client.CreateSSL(panel.WebsiteSSLCreateRequest{
					AcmeAccountID: acmeID,
					Apply:         in.Apply,
					AutoRenew:     in.AutoRenew,
					Description:   in.Description,
					DNSAccountID:  in.DNSAccountID,
					KeyType:       keyType,
					OtherDomains:  in.OtherDomains,
					PrimaryDomain: in.PrimaryDomain,
					Provider:      in.Provider,
					SkipDNS:       in.SkipDNS,
				})
				if err != nil {
					return nil, err
				}
				return successMessage("ssl certificate created", resp)
			})
		},
	)
}

type ObtainSSLInput struct {
	SSLID        int      `json:"ssl_id" jsonschema:"SSL certificate id,required"`
	SkipDNSCheck bool     `json:"skip_dns_check,omitempty" jsonschema:"Skip DNS check during obtain"`
	DisableLog   bool     `json:"disable_log,omitempty" jsonschema:"Disable ACME log output"`
	Nameservers  []string `json:"nameservers,omitempty" jsonschema:"Optional nameserver list"`
}

func ObtainSSLTool(client *panel.Client) *mcp.ServerTool {
	return mcp.NewServerTool[ObtainSSLInput, any](
		"obtain_ssl_certificate",
		"Trigger certificate issuance for an existing 1Panel SSL resource",
		func(ctx context.Context, _ *mcp.ServerSession, params *mcp.CallToolParamsFor[ObtainSSLInput]) (*mcp.CallToolResultFor[any], error) {
			return withError(ctx, func(context.Context) (*mcp.CallToolResultFor[any], error) {
				in := params.Arguments
				if err := requirePositive("ssl_id", in.SSLID); err != nil {
					return nil, err
				}
				resp, err := client.ObtainSSL(panel.WebsiteSSLApplyRequest{
					ID:           in.SSLID,
					DisableLog:   in.DisableLog,
					Nameservers:  in.Nameservers,
					SkipDNSCheck: in.SkipDNSCheck,
				})
				if err != nil {
					return nil, err
				}
				return successMessage("ssl obtain submitted", resp)
			})
		},
	)
}

type UpdateSSLInput struct {
	SSLID         int    `json:"ssl_id" jsonschema:"SSL certificate id,required"`
	PrimaryDomain string `json:"primary_domain" jsonschema:"Primary domain,required"`
	Provider      string `json:"provider" jsonschema:"Provider such as dnsAccount or http,required"`
	AcmeAccountID int    `json:"acme_account_id,omitempty" jsonschema:"Optional ACME account id"`
	DNSAccountID  int    `json:"dns_account_id,omitempty" jsonschema:"Optional DNS account id"`
	AutoRenew     bool   `json:"auto_renew,omitempty" jsonschema:"Enable auto renew"`
	Apply         bool   `json:"apply,omitempty" jsonschema:"Immediately request certificate after update"`
	KeyType       string `json:"key_type,omitempty" jsonschema:"Key type"`
	OtherDomains  string `json:"other_domains,omitempty" jsonschema:"Comma-separated SAN domains"`
	Description   string `json:"description,omitempty" jsonschema:"Optional description"`
	SkipDNS       bool   `json:"skip_dns,omitempty" jsonschema:"Skip DNS provider validation"`
}

func UpdateSSLTool(client *panel.Client) *mcp.ServerTool {
	return mcp.NewServerTool[UpdateSSLInput, any](
		"update_ssl_certificate",
		"Update a website SSL certificate resource in 1Panel",
		func(ctx context.Context, _ *mcp.ServerSession, params *mcp.CallToolParamsFor[UpdateSSLInput]) (*mcp.CallToolResultFor[any], error) {
			return withError(ctx, func(context.Context) (*mcp.CallToolResultFor[any], error) {
				in := params.Arguments
				if err := requirePositive("ssl_id", in.SSLID); err != nil {
					return nil, err
				}
				if in.PrimaryDomain == "" {
					return nil, fmt.Errorf("primary_domain is required")
				}
				if in.Provider == "" {
					return nil, fmt.Errorf("provider is required")
				}
				acmeID := in.AcmeAccountID
				if acmeID <= 0 {
					var err error
					acmeID, err = client.DefaultAcmeAccountID()
					if err != nil {
						return nil, err
					}
				}
				resp, err := client.UpdateSSL(panel.WebsiteSSLUpdateRequest{
					ID:            in.SSLID,
					AcmeAccountID: acmeID,
					Apply:         in.Apply,
					AutoRenew:     in.AutoRenew,
					Description:   in.Description,
					DNSAccountID:  in.DNSAccountID,
					KeyType:       in.KeyType,
					OtherDomains:  in.OtherDomains,
					PrimaryDomain: in.PrimaryDomain,
					Provider:      in.Provider,
					SkipDNS:       in.SkipDNS,
				})
				if err != nil {
					return nil, err
				}
				return successMessage("ssl certificate updated", resp)
			})
		},
	)
}

type DeleteSSLInput struct {
	SSLIDs []int `json:"ssl_ids" jsonschema:"SSL certificate ids,required"`
}

func DeleteSSLTool(client *panel.Client) *mcp.ServerTool {
	return mcp.NewServerTool[DeleteSSLInput, any](
		"delete_ssl_certificates",
		"Delete website SSL certificates in 1Panel",
		func(ctx context.Context, _ *mcp.ServerSession, params *mcp.CallToolParamsFor[DeleteSSLInput]) (*mcp.CallToolResultFor[any], error) {
			return withError(ctx, func(context.Context) (*mcp.CallToolResultFor[any], error) {
				if len(params.Arguments.SSLIDs) == 0 {
					return nil, fmt.Errorf("ssl_ids is required")
				}
				resp, err := client.DeleteSSL(panel.BatchDeleteRequest{IDs: params.Arguments.SSLIDs})
				if err != nil {
					return nil, err
				}
				return successMessage("ssl certificates deleted", resp)
			})
		},
	)
}

type SetWebsiteHTTPSInput struct {
	WebsiteID             int    `json:"website_id" jsonschema:"Website id,required"`
	Enable                bool   `json:"enable" jsonschema:"Enable HTTPS,required"`
	WebsiteSSLID          int    `json:"website_ssl_id,omitempty" jsonschema:"Existing SSL certificate id to bind"`
	HTTPConfig            string `json:"http_config,omitempty" jsonschema:"HTTP behavior such as HTTPToHTTPS"`
	Type                  string `json:"type,omitempty" jsonschema:"Certificate source type"`
	HSTS                  *bool  `json:"hsts,omitempty" jsonschema:"Enable HSTS, defaults to true when HTTPS is enabled"`
	HSTSIncludeSubDomains *bool  `json:"hsts_include_subdomains,omitempty" jsonschema:"Whether HSTS covers subdomains, defaults to false"`
}

func SetWebsiteHTTPSTool(client *panel.Client) *mcp.ServerTool {
	return mcp.NewServerTool[SetWebsiteHTTPSInput, any](
		"set_website_https",
		"Update HTTPS binding for a website in 1Panel",
		func(ctx context.Context, _ *mcp.ServerSession, params *mcp.CallToolParamsFor[SetWebsiteHTTPSInput]) (*mcp.CallToolResultFor[any], error) {
			return withError(ctx, func(context.Context) (*mcp.CallToolResultFor[any], error) {
				in := params.Arguments
				if err := requirePositive("website_id", in.WebsiteID); err != nil {
					return nil, err
				}
				if in.Enable && in.WebsiteSSLID <= 0 {
					return nil, fmt.Errorf("website_ssl_id is required when enable=true")
				}
				httpsType := in.Type
				if httpsType == "" && in.Enable && in.WebsiteSSLID > 0 {
					httpsType = "existed"
				}
				hsts := false
				if in.Enable {
					hsts = true
				}
				if in.HSTS != nil {
					hsts = *in.HSTS
				}
				hstsIncludeSubDomains := false
				if in.HSTSIncludeSubDomains != nil {
					hstsIncludeSubDomains = *in.HSTSIncludeSubDomains
				}
				resp, err := client.SetWebsiteHTTPS(in.WebsiteID, panel.WebsiteHTTPSOp{
					Enable:                in.Enable,
					HTTPConfig:            in.HTTPConfig,
					Type:                  httpsType,
					WebsiteID:             in.WebsiteID,
					WebsiteSSLID:          in.WebsiteSSLID,
					HSTS:                  hsts,
					HSTSIncludeSubDomains: hstsIncludeSubDomains,
				})
				if err != nil {
					return nil, err
				}
				if in.Enable {
					if err := ensureWebsiteHSTS(client, in.WebsiteID); err != nil {
						return nil, err
					}
				}
				return successMessage("website https updated", resp)
			})
		},
	)
}

func ensureWebsiteHSTS(client *panel.Client, websiteID int) error {
	website, err := client.GetWebsite(websiteID)
	if err != nil {
		return err
	}

	confPath := filepath.Join("/opt/1panel/www/conf.d", website.PrimaryDomain+".conf")
	contentBytes, err := os.ReadFile(confPath)
	if err != nil {
		return fmt.Errorf("read nginx config %s: %w", confPath, err)
	}
	content := string(contentBytes)

	const desired = `add_header Strict-Transport-Security "max-age=31536000" always;`
	if strings.Contains(content, desired) {
		return nil
	}

	lines := strings.Split(content, "\n")
	replaced := false
	for i, line := range lines {
		if strings.Contains(line, "Strict-Transport-Security") {
			lines[i] = "    " + desired
			replaced = true
		}
	}
	if !replaced {
		for i, line := range lines {
			if strings.Contains(line, "include /www/sites/") {
				lines = append(lines[:i], append([]string{"    " + desired}, lines[i:]...)...)
				replaced = true
				break
			}
		}
	}
	if !replaced {
		return fmt.Errorf("could not determine where to inject HSTS header for website %d", websiteID)
	}

	updated := strings.Join(lines, "\n")
	if err := writeOpenRestyFile(hostPathToContainerPath(confPath), updated); err != nil {
		return err
	}

	proxyFiles, err := filepath.Glob(filepath.Join("/opt/1panel/www/sites", website.PrimaryDomain, "proxy", "*.conf"))
	if err != nil {
		return fmt.Errorf("list proxy config files for website %d: %w", websiteID, err)
	}
	slices.Sort(proxyFiles)
	for _, proxyPath := range proxyFiles {
		if err := patchHSTSFile(proxyPath); err != nil {
			return err
		}
	}
	return reloadOpenResty()
}

func patchHSTSFile(path string) error {
	contentBytes, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read nginx config %s: %w", path, err)
	}
	content := string(contentBytes)
	const desired = `add_header Strict-Transport-Security "max-age=31536000" always;`
	if strings.Contains(content, desired) {
		return nil
	}

	lines := strings.Split(content, "\n")
	replaced := false
	for i, line := range lines {
		if strings.Contains(line, "Strict-Transport-Security") {
			lines[i] = "    " + desired
			replaced = true
		}
	}
	if !replaced {
		for i, line := range lines {
			if strings.Contains(line, "proxy_ssl_name") || strings.Contains(line, "proxy_http_version") {
				insertAt := i + 1
				lines = append(lines[:insertAt], append([]string{"    " + desired}, lines[insertAt:]...)...)
				replaced = true
				break
			}
		}
	}
	if !replaced {
		return fmt.Errorf("could not determine where to inject HSTS header in %s", path)
	}

	if err := writeOpenRestyFile(hostPathToContainerPath(path), strings.Join(lines, "\n")); err != nil {
		return err
	}
	return nil
}

func reloadOpenResty() error {
	container, err := openRestyContainerName()
	if err != nil {
		return err
	}
	cmd := exec.Command("docker", "exec", container, "openresty", "-s", "reload")
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("reload openresty: %w: %s", err, strings.TrimSpace(string(output)))
	}
	return nil
}

func writeOpenRestyFile(containerPath, content string) error {
	container, err := openRestyContainerName()
	if err != nil {
		return err
	}
	cmd := exec.Command("docker", "exec", "-i", container, "sh", "-lc", "cat > "+shellQuote(containerPath))
	cmd.Stdin = strings.NewReader(content)
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("write nginx config %s: %w: %s", containerPath, err, strings.TrimSpace(string(output)))
	}
	return nil
}

func openRestyContainerName() (string, error) {
	out, err := exec.Command("bash", "-lc", `docker ps --format '{{.Names}}' | rg 'openresty' | head -n 1`).Output()
	if err != nil {
		return "", fmt.Errorf("find openresty container: %w", err)
	}
	container := strings.TrimSpace(string(out))
	if container == "" {
		return "", fmt.Errorf("openresty container not found")
	}
	return container, nil
}

func hostPathToContainerPath(hostPath string) string {
	switch {
	case strings.HasPrefix(hostPath, "/opt/1panel/www/conf.d/"):
		return strings.Replace(hostPath, "/opt/1panel/www/conf.d/", "/usr/local/openresty/nginx/conf/conf.d/", 1)
	case strings.HasPrefix(hostPath, "/opt/1panel/www/"):
		return strings.Replace(hostPath, "/opt/1panel/www/", "/www/", 1)
	default:
		return hostPath
	}
}

func shellQuote(value string) string {
	return "'" + strings.ReplaceAll(value, "'", `'\''`) + "'"
}
