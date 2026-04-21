package tools

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/phil616/mcp-1panel-go/panel"
)

type CreateManagedProxyWebsiteInput struct {
	Domain       string `json:"domain" jsonschema:"Website domain to create,required"`
	ProxyAddress string `json:"proxy_address" jsonschema:"Reverse proxy target URL, for example http://127.0.0.1:5244,required"`
}

func CreateManagedProxyWebsiteTool(client *panel.Client) *mcp.ServerTool {
	return mcp.NewServerTool[CreateManagedProxyWebsiteInput, any](
		"create_managed_proxy_website",
		"Create one reverse-proxy website with IPv6, HTTPS, and HSTS enabled; rollback the website if any step fails",
		func(ctx context.Context, _ *mcp.ServerSession, params *mcp.CallToolParamsFor[CreateManagedProxyWebsiteInput]) (*mcp.CallToolResultFor[any], error) {
			return withError(ctx, func(context.Context) (*mcp.CallToolResultFor[any], error) {
				in := params.Arguments
				domain := strings.TrimSpace(strings.ToLower(in.Domain))
				proxyAddress := strings.TrimSpace(in.ProxyAddress)
				if domain == "" {
					return nil, fmt.Errorf("domain is required")
				}
				if proxyAddress == "" {
					return nil, fmt.Errorf("proxy_address is required")
				}
				proxyURL, err := url.ParseRequestURI(proxyAddress)
				if err != nil {
					return nil, fmt.Errorf("proxy_address must be a valid absolute URL: %w", err)
				}
				if proxyURL.Scheme != "http" && proxyURL.Scheme != "https" {
					return nil, fmt.Errorf("proxy_address scheme must be http or https")
				}
				if proxyURL.Host == "" {
					return nil, fmt.Errorf("proxy_address must include a host")
				}

				existing, err := client.SearchWebsites(panel.WebsiteSearchRequest{
					Name:     domain,
					Order:    "descending",
					OrderBy:  "created_at",
					Page:     1,
					PageSize: 20,
				})
				if err != nil {
					return nil, err
				}
				for _, item := range existing.Items {
					if strings.EqualFold(item.PrimaryDomain, domain) {
						return nil, fmt.Errorf("website %s already exists with id %d", domain, item.ID)
					}
				}

				ssl, err := selectWebsiteCertificate(client, domain)
				if err != nil {
					return nil, err
				}

				groupID, err := client.DefaultWebsiteGroupID()
				if err != nil {
					return nil, err
				}

				if _, err := client.CreateWebsite(panel.WebsiteCreateRequest{
					Alias:          domain,
					AppType:        "new",
					Domains:        []panel.WebsiteDomain{{Domain: domain, Port: 80, SSL: false}},
					IPV6:           true,
					Proxy:          proxyAddress,
					Type:           "proxy",
					WebSiteGroupID: groupID,
				}); err != nil {
					if websiteID, findErr := findWebsiteID(client, domain); findErr == nil {
						return nil, rollbackWebsite(client, websiteID, fmt.Errorf("create website returned an error after creating %s: %w", domain, err))
					}
					return nil, err
				}

				websiteID, err := findWebsiteID(client, domain)
				if err != nil {
					return nil, rollbackWebsite(client, 0, fmt.Errorf("website was created but could not be found for %s: %w", domain, err))
				}

				if _, err := client.SetWebsiteHTTPS(websiteID, panel.WebsiteHTTPSOp{
					Enable:                true,
					HTTPConfig:            "HTTPToHTTPS",
					Type:                  "existed",
					WebsiteID:             websiteID,
					WebsiteSSLID:          ssl.ID,
					HSTS:                  true,
					HSTSIncludeSubDomains: false,
				}); err != nil {
					return nil, rollbackWebsite(client, websiteID, fmt.Errorf("enable HTTPS failed: %w", err))
				}

				if err := ensureWebsiteHSTS(client, websiteID); err != nil {
					return nil, rollbackWebsite(client, websiteID, fmt.Errorf("enable HSTS failed: %w", err))
				}

				website, err := client.GetWebsite(websiteID)
				if err != nil {
					return nil, rollbackWebsite(client, websiteID, fmt.Errorf("load created website failed: %w", err))
				}

				return textResult(map[string]any{
					"ok":                      true,
					"message":                 "managed proxy website created",
					"website":                 website,
					"selected_ssl_id":         ssl.ID,
					"selected_ssl_domain":     ssl.PrimaryDomain,
					"hsts":                    true,
					"hsts_include_subdomains": false,
					"ipv6":                    true,
					"http_config":             "HTTPToHTTPS",
				})
			})
		},
	)
}

func findWebsiteID(client *panel.Client, domain string) (int, error) {
	page, err := client.SearchWebsites(panel.WebsiteSearchRequest{
		Name:     domain,
		Order:    "descending",
		OrderBy:  "created_at",
		Page:     1,
		PageSize: 20,
	})
	if err != nil {
		return 0, err
	}
	for _, item := range page.Items {
		if strings.EqualFold(item.PrimaryDomain, domain) {
			return item.ID, nil
		}
	}
	return 0, fmt.Errorf("website %s not found", domain)
}

func selectWebsiteCertificate(client *panel.Client, domain string) (panel.WebsiteSSL, error) {
	page, err := client.SearchSSLs(panel.WebsiteSSLSearchRequest{
		Page:     1,
		PageSize: 500,
	})
	if err != nil {
		return panel.WebsiteSSL{}, err
	}

	var wildcardCandidate *panel.WebsiteSSL
	for _, cert := range page.Items {
		if !isUsableCertificate(cert) {
			continue
		}
		if strings.EqualFold(cert.PrimaryDomain, domain) {
			return cert, nil
		}
		if certificateCoversDomain(cert.PrimaryDomain, domain) && wildcardCandidate == nil {
			c := cert
			wildcardCandidate = &c
		}
	}
	if wildcardCandidate != nil {
		return *wildcardCandidate, nil
	}
	return panel.WebsiteSSL{}, fmt.Errorf("no ready SSL certificate found for %s", domain)
}

func isUsableCertificate(cert panel.WebsiteSSL) bool {
	status := strings.ToLower(strings.TrimSpace(cert.Status))
	return status == "ready" || status == "success"
}

func certificateCoversDomain(certDomain, domain string) bool {
	certDomain = strings.ToLower(strings.TrimSpace(certDomain))
	domain = strings.ToLower(strings.TrimSpace(domain))
	if certDomain == domain {
		return true
	}
	if !strings.HasPrefix(certDomain, "*.") {
		return false
	}
	base := strings.TrimPrefix(certDomain, "*.")
	suffix := "." + base
	if !strings.HasSuffix(domain, suffix) {
		return false
	}
	left := strings.TrimSuffix(domain, suffix)
	return left != "" && !strings.Contains(left, ".")
}

func rollbackWebsite(client *panel.Client, websiteID int, originalErr error) error {
	if websiteID <= 0 {
		return originalErr
	}
	_, cleanupErr := client.DeleteWebsite(panel.WebsiteDeleteRequest{
		ID:          websiteID,
		ForceDelete: true,
	})
	if cleanupErr != nil {
		return fmt.Errorf("%w; rollback delete website %d also failed: %v", originalErr, websiteID, cleanupErr)
	}
	return fmt.Errorf("%w; rolled back website %d", originalErr, websiteID)
}
