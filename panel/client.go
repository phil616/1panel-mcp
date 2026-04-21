package panel

import (
	"bytes"
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

const apiBasePath = "/api/v2"

type Config struct {
	Host   string
	APIKey string
}

type Client struct {
	baseURL    string
	apiKey     string
	httpClient *http.Client
}

type Error struct {
	StatusCode int
	Message    string
	Body       string
}

func (e *Error) Error() string {
	if e.Body != "" {
		return fmt.Sprintf("1Panel API error %d: %s", e.StatusCode, e.Body)
	}
	return fmt.Sprintf("1Panel API error %d: %s", e.StatusCode, e.Message)
}

type apiEnvelope[T any] struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    T      `json:"data"`
}

type apiEnvelopeMeta struct {
	Code    int             `json:"code"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data"`
}

func NewClient(cfg Config) (*Client, error) {
	host := firstNonEmpty(cfg.Host, os.Getenv("ONEPANEL_HOST"), os.Getenv("HOST"), os.Getenv("PANEL_HOST"))
	apiKey := firstNonEmpty(cfg.APIKey, os.Getenv("ONEPANEL_API_KEY"), os.Getenv("API_KEY"), os.Getenv("PANEL_ACCESS_TOKEN"))
	if host == "" {
		return nil, fmt.Errorf("missing 1Panel host: use -host or ONEPANEL_HOST")
	}
	if apiKey == "" {
		return nil, fmt.Errorf("missing 1Panel API key: use -api-key or ONEPANEL_API_KEY")
	}
	host = strings.TrimRight(host, "/")
	return &Client{
		baseURL: host + apiBasePath,
		apiKey:  apiKey,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}, nil
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return value
		}
	}
	return ""
}

func (c *Client) Get(path string, out any) error {
	return c.do(http.MethodGet, path, nil, out)
}

func (c *Client) Post(path string, body any, out any) error {
	return c.do(http.MethodPost, path, body, out)
}

func (c *Client) do(method, path string, body any, out any) error {
	fullURL, err := url.JoinPath(c.baseURL, path)
	if err != nil {
		return err
	}

	var bodyReader io.Reader
	if body != nil {
		payload, err := json.Marshal(body)
		if err != nil {
			return err
		}
		bodyReader = bytes.NewReader(payload)
	}

	req, err := http.NewRequest(method, fullURL, bodyReader)
	if err != nil {
		return err
	}

	timestamp := fmt.Sprintf("%d", time.Now().Unix())
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("1Panel-Timestamp", timestamp)
	req.Header.Set("1Panel-Token", tokenFor(c.apiKey, timestamp))

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return &Error{
			StatusCode: resp.StatusCode,
			Message:    http.StatusText(resp.StatusCode),
			Body:       string(data),
		}
	}

	if out == nil {
		return nil
	}

	var meta apiEnvelopeMeta
	if err := json.Unmarshal(data, &meta); err == nil && meta.Code != 0 && meta.Code != 200 {
		message := meta.Message
		if strings.TrimSpace(message) == "" {
			message = "unknown panel error"
		}
		return &Error{
			StatusCode: meta.Code,
			Message:    message,
			Body:       string(data),
		}
	}

	if raw, ok := out.(*json.RawMessage); ok {
		*raw = append((*raw)[:0], data...)
		return nil
	}

	return json.Unmarshal(data, out)
}

func tokenFor(apiKey, timestamp string) string {
	sum := md5.Sum([]byte("1panel" + apiKey + timestamp))
	return hex.EncodeToString(sum[:])
}
