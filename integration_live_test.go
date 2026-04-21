package main

import (
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/phil616/mcp-1panel-go/panel"
)

func liveClient(t *testing.T) *panel.Client {
	t.Helper()
	client, err := panel.NewClient(panel.Config{})
	if err != nil {
		t.Skipf("skipping live integration test: %v", err)
	}
	return client
}

func TestWebsiteLifecycle(t *testing.T) {
	client := liveClient(t)
	groupID, err := client.DefaultWebsiteGroupID()
	if err != nil {
		t.Fatal(err)
	}

	domain := fmt.Sprintf("mcp-it-%d.example.invalid", time.Now().UnixNano())
	createResp, err := client.CreateWebsite(panel.WebsiteCreateRequest{
		Alias:          domain,
		AppType:        "new",
		Domains:        []panel.WebsiteDomain{{Domain: domain, Port: 80, SSL: false}},
		Proxy:          "http://127.0.0.1:65535",
		Type:           "proxy",
		WebSiteGroupID: groupID,
	})
	if err != nil {
		t.Fatal(err)
	}
	_ = createResp

	page, err := client.SearchWebsites(panel.WebsiteSearchRequest{
		Name:     domain,
		Order:    "descending",
		OrderBy:  "created_at",
		Page:     1,
		PageSize: 20,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Items) == 0 {
		t.Fatalf("created website %q not found", domain)
	}
	websiteID := page.Items[0].ID

	proxies, err := client.ListWebsiteProxies(websiteID)
	if err != nil {
		t.Fatal(err)
	}
	if len(proxies) == 0 {
		t.Fatalf("expected at least one proxy on website %d", websiteID)
	}

	_, err = client.DeleteWebsite(panel.WebsiteDeleteRequest{ID: websiteID, ForceDelete: true})
	if err != nil {
		t.Fatal(err)
	}
}

func TestDNSAccountLifecycle(t *testing.T) {
	client := liveClient(t)
	page, err := client.SearchDNSAccounts(panel.PageRequest{Page: 1, PageSize: 20})
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Items) == 0 {
		t.Skip("no existing DNS account available to clone authorization for integration test")
	}

	source := page.Items[0]
	name := fmt.Sprintf("MCP_IT_%d", time.Now().UnixNano())
	_, err = client.CreateDNSAccount(panel.DNSAccountCreateRequest{
		Authorization: source.Authorization,
		Name:          name,
		Type:          source.Type,
	})
	if err != nil {
		t.Fatal(err)
	}

	page, err = client.SearchDNSAccounts(panel.PageRequest{Page: 1, PageSize: 100})
	if err != nil {
		t.Fatal(err)
	}
	var createdID int
	for _, item := range page.Items {
		if item.Name == name {
			createdID = item.ID
			break
		}
	}
	if createdID == 0 {
		t.Fatalf("created DNS account %q not found", name)
	}

	_, err = client.UpdateDNSAccount(panel.DNSAccountUpdateRequest{
		ID:            createdID,
		Authorization: source.Authorization,
		Name:          name + "_UPD",
		Type:          source.Type,
	})
	if err != nil {
		t.Fatal(err)
	}

	_, err = client.DeleteDNSAccount(createdID)
	if err != nil {
		t.Fatal(err)
	}
}

func TestSSLLifecycle(t *testing.T) {
	client := liveClient(t)
	acmes, err := client.SearchAcmeAccounts(panel.PageRequest{Page: 1, PageSize: 20})
	if err != nil {
		t.Fatal(err)
	}
	if len(acmes.Items) == 0 {
		t.Skip("no ACME account available")
	}

	dnsAccounts, err := client.SearchDNSAccounts(panel.PageRequest{Page: 1, PageSize: 20})
	if err != nil {
		t.Fatal(err)
	}
	if len(dnsAccounts.Items) == 0 {
		t.Skip("no DNS account available")
	}

	domain := fmt.Sprintf("mcp-it-%d.example.invalid", time.Now().UnixNano())
	_, err = client.CreateSSL(panel.WebsiteSSLCreateRequest{
		AcmeAccountID: acmes.Items[0].ID,
		Apply:         false,
		AutoRenew:     false,
		DNSAccountID:  dnsAccounts.Items[0].ID,
		KeyType:       "P256",
		PrimaryDomain: domain,
		Provider:      "dnsAccount",
	})
	if err != nil {
		t.Fatal(err)
	}

	page, err := client.SearchSSLs(panel.WebsiteSSLSearchRequest{
		Page:     1,
		PageSize: 100,
		Domain:   domain,
	})
	if err != nil {
		t.Fatal(err)
	}
	var sslID int
	for _, item := range page.Items {
		if strings.EqualFold(item.PrimaryDomain, domain) {
			sslID = item.ID
			break
		}
	}
	if sslID == 0 {
		t.Fatalf("created SSL for %q not found", domain)
	}

	_, err = client.DeleteSSL(panel.BatchDeleteRequest{IDs: []int{sslID}})
	if err != nil {
		t.Fatal(err)
	}
}

func TestMain(m *testing.M) {
	for _, path := range []string{"test_instance_data", "../test_instance_data"} {
		if _, err := os.Stat(path); err == nil {
			loadEnvFile(path)
			break
		}
	}
	os.Exit(m.Run())
}

func loadEnvFile(path string) {
	for _, line := range strings.Split(readFile(path), "\n") {
		if line == "" || strings.HasPrefix(line, "#") || !strings.Contains(line, "=") {
			continue
		}
		parts := strings.SplitN(line, "=", 2)
		os.Setenv(parts[0], parts[1])
	}
}

func readFile(path string) string {
	data, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	return string(data)
}
