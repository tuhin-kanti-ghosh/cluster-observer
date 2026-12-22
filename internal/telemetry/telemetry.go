// Package telemetry provides an HTTP client for querying telemetry backends
// such as Prometheus and Loki, with response size limits and timeouts.
package telemetry


import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	defaultTimeout = 10 * time.Second
	maxResponse    = 4 << 20
	userAgent      = "cluster-observer-telemetry/1.0"
)

type Client struct {
	BaseURL string
	HTTP    *http.Client
}

func New(baseURL string) *Client {
	return &Client{
		BaseURL: baseURL,
		HTTP: &http.Client{
			Timeout: defaultTimeout,
		},
	}
}

func (c *Client) Get(ctx context.Context, path string, query url.Values) (json.RawMessage, error) {
	base, err := validateBaseURL(c.BaseURL)
	if err != nil {
		return nil, err
	}
	ref, err := url.Parse(path)
	if err != nil {
		return nil, fmt.Errorf("telemetry: invalid path: %w", err)
	}
	if ref.IsAbs() {
		return nil, errors.New("telemetry: invalid path")
	}
	endpoint := base.ResolveReference(ref)
	if query != nil {
		endpoint.RawQuery = query.Encode()
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("telemetry: build request: %w", err)
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", userAgent)

	resp, err := c.http().Do(req)
	if err != nil {
		return nil, fmt.Errorf("telemetry: request failed: %w", sanitizedError(err))
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return nil, fmt.Errorf("telemetry: upstream status %d", resp.StatusCode)
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxResponse+1))
	if err != nil {
		return nil, fmt.Errorf("telemetry: read response: %w", sanitizedError(err))
	}
	if len(body) > maxResponse {
		return nil, errors.New("telemetry: response exceeds 4MiB limit")
	}
	var raw json.RawMessage
	if err := json.Unmarshal(body, &raw); err != nil {
		return nil, fmt.Errorf("telemetry: invalid JSON response: %w", err)
	}
	return raw, nil
}

func (c *Client) http() *http.Client {
	if c.HTTP != nil {
		return c.HTTP
	}
	return &http.Client{Timeout: defaultTimeout}
}

func validateBaseURL(raw string) (*url.URL, error) {	if strings.TrimSpace(raw) == "" {
		return nil, errors.New("telemetry: base URL is empty")
	}
	u, err := url.Parse(raw)
	if err != nil {
		return nil, fmt.Errorf("telemetry: invalid base URL: %w", err)
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return nil, errors.New("telemetry: base URL scheme must be http or https")
	}
	if u.Host == "" {
		return nil, errors.New("telemetry: base URL host is required")
	}
	return u, nil
}

func sanitizedError(err error) error {
	var ue *url.Error
	if errors.As(err, &ue) {
		return errors.New(ue.Op)
	}
	var te interface{ Timeout() bool }
	if errors.As(err, &te) && te.Timeout() {
		return errors.New("request timeout")
	}
	return err
}
