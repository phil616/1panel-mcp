package panel

import (
	"fmt"
)

func (c *Client) ListWebsiteGroups() ([]Group, error) {
	var resp apiEnvelope[[]Group]
	err := c.Post("/groups/search", GroupSearchRequest{Type: "website"}, &resp)
	return resp.Data, err
}

func (c *Client) SearchWebsites(req WebsiteSearchRequest) (PageData[WebsiteSummary], error) {
	var resp apiEnvelope[PageData[WebsiteSummary]]
	err := c.Post("/websites/search", req, &resp)
	return resp.Data, err
}

func (c *Client) ListWebsites() ([]WebsiteSummary, error) {
	var resp apiEnvelope[[]WebsiteSummary]
	err := c.Get("/websites/list", &resp)
	return resp.Data, err
}

func (c *Client) GetWebsite(id int) (Website, error) {
	var resp apiEnvelope[Website]
	err := c.Get(fmt.Sprintf("/websites/%d", id), &resp)
	return resp.Data, err
}

func (c *Client) CreateWebsite(req WebsiteCreateRequest) (apiEnvelope[any], error) {
	var resp apiEnvelope[any]
	err := c.Post("/websites", req, &resp)
	return resp, err
}

func (c *Client) UpdateWebsite(req WebsiteUpdateRequest) (apiEnvelope[any], error) {
	var resp apiEnvelope[any]
	err := c.Post("/websites/update", req, &resp)
	return resp, err
}

func (c *Client) DeleteWebsite(req WebsiteDeleteRequest) (apiEnvelope[any], error) {
	var resp apiEnvelope[any]
	err := c.Post("/websites/del", req, &resp)
	return resp, err
}

func (c *Client) OperateWebsite(req WebsiteOperateRequest) (apiEnvelope[any], error) {
	var resp apiEnvelope[any]
	err := c.Post("/websites/operate", req, &resp)
	return resp, err
}

func (c *Client) ListWebsiteDomains(websiteID int) ([]WebsiteDomain, error) {
	var resp apiEnvelope[[]WebsiteDomain]
	err := c.Get(fmt.Sprintf("/websites/domains/%d", websiteID), &resp)
	return resp.Data, err
}

func (c *Client) CreateWebsiteDomains(req WebsiteDomainCreateRequest) (apiEnvelope[any], error) {
	var resp apiEnvelope[any]
	err := c.Post("/websites/domains", req, &resp)
	return resp, err
}

func (c *Client) UpdateWebsiteDomain(req WebsiteDomainUpdateRequest) (apiEnvelope[any], error) {
	var resp apiEnvelope[any]
	err := c.Post("/websites/domains/update", req, &resp)
	return resp, err
}

func (c *Client) DeleteWebsiteDomain(req WebsiteDomainDeleteRequest) (apiEnvelope[any], error) {
	var resp apiEnvelope[any]
	err := c.Post("/websites/domains/del", req, &resp)
	return resp, err
}

func (c *Client) ListWebsiteProxies(websiteID int) ([]WebsiteProxy, error) {
	var resp apiEnvelope[[]WebsiteProxy]
	err := c.Post("/websites/proxies", WebsiteProxyRequest{ID: websiteID}, &resp)
	return resp.Data, err
}

func (c *Client) UpsertWebsiteProxy(req WebsiteProxyConfig) (apiEnvelope[any], error) {
	var resp apiEnvelope[any]
	err := c.Post("/websites/proxies/update", req, &resp)
	return resp, err
}

func (c *Client) DeleteWebsiteProxy(req WebsiteProxyDeleteRequest) (apiEnvelope[any], error) {
	var resp apiEnvelope[any]
	err := c.Post("/websites/proxies/delete", req, &resp)
	return resp, err
}

func (c *Client) SetWebsiteProxyStatus(req WebsiteProxyStatusUpdateRequest) (apiEnvelope[any], error) {
	var resp apiEnvelope[any]
	err := c.Post("/websites/proxies/status", req, &resp)
	return resp, err
}

func (c *Client) UpdateWebsiteProxyFile(req NginxProxyUpdateRequest) (apiEnvelope[any], error) {
	var resp apiEnvelope[any]
	err := c.Post("/websites/proxies/file", req, &resp)
	return resp, err
}

func (c *Client) SearchSSLs(req WebsiteSSLSearchRequest) (PageData[WebsiteSSL], error) {
	var resp apiEnvelope[PageData[WebsiteSSL]]
	err := c.Post("/websites/ssl/search", req, &resp)
	return resp.Data, err
}

func (c *Client) GetWebsiteSSL(websiteID int) (WebsiteSSL, error) {
	var resp apiEnvelope[WebsiteSSL]
	err := c.Get(fmt.Sprintf("/websites/ssl/website/%d", websiteID), &resp)
	return resp.Data, err
}

func (c *Client) SearchAcmeAccounts(req PageRequest) (PageData[AcmeAccount], error) {
	var resp apiEnvelope[PageData[AcmeAccount]]
	err := c.Post("/websites/acme/search", req, &resp)
	return resp.Data, err
}

func (c *Client) CreateSSL(req WebsiteSSLCreateRequest) (apiEnvelope[any], error) {
	var resp apiEnvelope[any]
	err := c.Post("/websites/ssl", req, &resp)
	return resp, err
}

func (c *Client) ObtainSSL(req WebsiteSSLApplyRequest) (apiEnvelope[any], error) {
	var resp apiEnvelope[any]
	err := c.Post("/websites/ssl/obtain", req, &resp)
	return resp, err
}

func (c *Client) UpdateSSL(req WebsiteSSLUpdateRequest) (apiEnvelope[any], error) {
	var resp apiEnvelope[any]
	err := c.Post("/websites/ssl/update", req, &resp)
	return resp, err
}

func (c *Client) DeleteSSL(req BatchDeleteRequest) (apiEnvelope[any], error) {
	var resp apiEnvelope[any]
	err := c.Post("/websites/ssl/del", req, &resp)
	return resp, err
}

func (c *Client) SetWebsiteHTTPS(id int, req WebsiteHTTPSOp) (apiEnvelope[any], error) {
	var resp apiEnvelope[any]
	err := c.Post(fmt.Sprintf("/websites/%d/https", id), req, &resp)
	return resp, err
}

func (c *Client) UpdateWebsiteNginx(id int, content string) (apiEnvelope[any], error) {
	var resp apiEnvelope[any]
	err := c.Post("/websites/nginx/update", map[string]any{
		"id":      id,
		"content": content,
	}, &resp)
	return resp, err
}

func (c *Client) SearchDNSAccounts(req PageRequest) (PageData[DNSAccount], error) {
	var resp apiEnvelope[PageData[DNSAccount]]
	err := c.Post("/websites/dns/search", req, &resp)
	return resp.Data, err
}

func (c *Client) CreateDNSAccount(req DNSAccountCreateRequest) (apiEnvelope[any], error) {
	var resp apiEnvelope[any]
	err := c.Post("/websites/dns", req, &resp)
	return resp, err
}

func (c *Client) UpdateDNSAccount(req DNSAccountUpdateRequest) (apiEnvelope[any], error) {
	var resp apiEnvelope[any]
	err := c.Post("/websites/dns/update", req, &resp)
	return resp, err
}

func (c *Client) DeleteDNSAccount(id int) (apiEnvelope[any], error) {
	var resp apiEnvelope[any]
	err := c.Post("/websites/dns/del", ResourceIDRequest{ID: id}, &resp)
	return resp, err
}

func (c *Client) DefaultWebsiteGroupID() (int, error) {
	groups, err := c.ListWebsiteGroups()
	if err != nil {
		return 0, err
	}
	for _, group := range groups {
		if group.IsDefault {
			return group.ID, nil
		}
	}
	if len(groups) == 0 {
		return 0, fmt.Errorf("no website groups returned by 1Panel")
	}
	return groups[0].ID, nil
}

func (c *Client) DefaultAcmeAccountID() (int, error) {
	page, err := c.SearchAcmeAccounts(PageRequest{Page: 1, PageSize: 100})
	if err != nil {
		return 0, err
	}
	if len(page.Items) == 0 {
		return 0, fmt.Errorf("no ACME accounts found in 1Panel")
	}
	return page.Items[0].ID, nil
}
