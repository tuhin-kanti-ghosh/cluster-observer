// Package cost queries OpenCost-style cost allocation APIs.
package cost

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"time"
)

var validWindows = map[string]bool{
	"1h": true, "24h": true, "7d": true, "30d": true,
}

var validAggregates = map[string]bool{
	"namespace": true, "service": true, "cluster": true, "node": true, "controller": true,
}

type Client struct {
	BaseURL string
	HTTP    *http.Client
}

func New(baseURL string) *Client {
	return &Client{BaseURL: baseURL, HTTP: &http.Client{Timeout: 10 * time.Second}}
}

func (c *Client) http() *http.Client {
	if c.HTTP != nil {
		return c.HTTP
	}
	return &http.Client{Timeout: 10 * time.Second}
}

func (c *Client) Allocation(ctx context.Context, window, aggregate string) (json.RawMessage, error) {
	if !validWindows[window] {
		return nil, fmt.Errorf("cost: invalid window %q (allowed: 1h, 24h, 7d, 30d)", window)
	}
	if !validAggregates[aggregate] {
		return nil, fmt.Errorf("cost: invalid aggregate %q", aggregate)
	}
	base, err := url.Parse(c.BaseURL)
	if err != nil || base.Scheme == "" || base.Host == "" {
		return nil, errors.New("cost: invalid base URL")
	}
	q := url.Values{}
	q.Set("window", window)
	q.Set("aggregate", aggregate)
	q.Set("accumulate", "false")
	endpoint := base.ResolveReference(&url.URL{Path: "/allocation/compute", RawQuery: q.Encode()})
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("cost: build request: %w", err)
	}
	req.Header.Set("Accept", "application/json")
	resp, err := c.http().Do(req)
	if err != nil {
		return nil, fmt.Errorf("cost: request failed: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("cost: upstream status %d", resp.StatusCode)
	}
	var body json.RawMessage
	dec := json.NewDecoder(resp.Body)
	if err := dec.Decode(&body); err != nil {
		return nil, fmt.Errorf("cost: invalid JSON response: %w", err)
	}
	var envelope struct {
		Code   int    `json:"code"`
		Status string `json:"status"`
		Error  string `json:"error"`
	}
	if err := json.Unmarshal(body, &envelope); err != nil {
		return nil, errors.New("cost: invalid response envelope")
	}
	if envelope.Code >= 400 || envelope.Status == "error" || envelope.Error != "" {
		return nil, errors.New("cost: upstream reported an error")
	}
	return normalize(window, aggregate, body), nil
}

func normalize(window, aggregate string, data json.RawMessage) json.RawMessage {
	out := map[string]any{
		"source":    "opencost",
		"kind":      "estimate",
		"window":    window,
		"aggregate": aggregate,
		"currency":  "USD",
		"fetchedAt": time.Now().UTC().Format(time.RFC3339),
	}
	var parsed any
	if err := json.Unmarshal(data, &parsed); err == nil {
		out["data"] = parsed
	} else {
		out["data"] = nil
	}
	b, err := json.Marshal(out)
	if err != nil {
		return json.RawMessage(`{"error":"normalize failed"}`)
	}
	return b
}
