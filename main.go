package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"os"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/phil616/mcp-1panel-go/panel"
	"github.com/phil616/mcp-1panel-go/tools"
)

var (
	version = "dev"
	commit  = "none"
	date    = "unknown"
)

func newServer() *mcp.Server {
	return mcp.NewServer("github.com/phil616/mcp-1panel-go", version, nil)
}

func registerTools(server *mcp.Server, client *panel.Client) {
	server.AddTools(
		tools.CreateManagedProxyWebsiteTool(client),
		tools.ListWebsitesTool(client),
		tools.GetWebsiteTool(client),
		tools.CreateWebsiteTool(client),
		tools.UpdateWebsiteTool(client),
		tools.DeleteWebsiteTool(client),
		tools.OperateWebsiteTool(client),
		tools.ListWebsiteDomainsTool(client),
		tools.CreateWebsiteDomainTool(client),
		tools.UpdateWebsiteDomainTool(client),
		tools.DeleteWebsiteDomainTool(client),
		tools.ListWebsiteProxiesTool(client),
		tools.UpsertWebsiteProxyTool(client),
		tools.DeleteWebsiteProxyTool(client),
		tools.SetWebsiteProxyStatusTool(client),
		tools.UpdateWebsiteProxyFileTool(client),
		tools.ListSSLsTool(client),
		tools.GetWebsiteSSLTool(client),
		tools.ListAcmeAccountsTool(client),
		tools.CreateSSLTool(client),
		tools.ObtainSSLTool(client),
		tools.UpdateSSLTool(client),
		tools.DeleteSSLTool(client),
		tools.SetWebsiteHTTPSTool(client),
		tools.ListDNSAccountsTool(client),
		tools.CreateDNSAccountTool(client),
		tools.UpdateDNSAccountTool(client),
		tools.DeleteDNSAccountTool(client),
	)
}

func main() {
	var (
		transport string
		addr      string
		host      string
		apiKey    string
		showVer   bool
	)
	flag.StringVar(&transport, "transport", "stdio", "Transport type: stdio, sse, streamable-http")
	flag.StringVar(&addr, "addr", "http://127.0.0.1:8000", "Base URL for HTTP transports")
	flag.StringVar(&host, "host", "", "1Panel base host, for example http://127.0.0.1:10010")
	flag.StringVar(&apiKey, "api-key", "", "1Panel API key")
	flag.BoolVar(&showVer, "version", false, "Print version information and exit")
	flag.Parse()

	if showVer {
		fmt.Printf("mcp-1panel-go %s\ncommit: %s\nbuilt: %s\n", version, commit, date)
		return
	}

	client, err := panel.NewClient(panel.Config{
		Host:   host,
		APIKey: apiKey,
	})
	if err != nil {
		log.Fatal(err)
	}

	server := newServer()
	registerTools(server, client)

	switch strings.ToLower(transport) {
	case "stdio":
		if err := server.Run(context.Background(), mcp.NewStdioTransport()); err != nil {
			log.Fatal(err)
		}
	case "sse":
		if err := serveHTTP(addr, mcp.NewSSEHandler(func(*http.Request) *mcp.Server { return server })); err != nil {
			log.Fatal(err)
		}
	case "streamable-http", "streamable":
		if err := serveHTTP(addr, mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server { return server }, nil)); err != nil {
			log.Fatal(err)
		}
	default:
		log.Fatalf("unsupported transport %q", transport)
	}
}

func serveHTTP(raw string, handler http.Handler) error {
	listenAddr, path, err := parseHTTPAddress(raw)
	if err != nil {
		return err
	}

	mux := http.NewServeMux()
	mux.Handle(path, handler)
	if path != "/" && !strings.HasSuffix(path, "/") {
		mux.Handle(path+"/", handler)
	}

	fmt.Fprintf(os.Stderr, "listening on %s%s\n", listenAddr, path)
	return http.ListenAndServe(listenAddr, mux)
}

func parseHTTPAddress(raw string) (listenAddr string, path string, err error) {
	if raw == "" {
		return "", "", fmt.Errorf("addr must not be empty")
	}
	parsedInput := raw
	if !strings.Contains(parsedInput, "://") {
		parsedInput = "http://" + parsedInput
	}
	u, err := url.Parse(parsedInput)
	if err != nil {
		return "", "", fmt.Errorf("invalid addr %q: %w", raw, err)
	}
	if u.Host == "" {
		return "", "", fmt.Errorf("addr %q must include host and port", raw)
	}
	path = u.Path
	if path == "" {
		path = "/"
	}
	return u.Host, path, nil
}
