package provider

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type client struct{ endpoint, token string }

var transport = &http.Client{Timeout: 60 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}

func (c *client) request(ctx context.Context, method, path string, body any, out any) (int, error) {
	return c.requestWithKey(ctx, method, path, body, out, "")
}

func (c *client) requestWithKey(ctx context.Context, method, path string, body any, out any, key string) (int, error) {
	var buf bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&buf).Encode(body); err != nil {
			return 0, err
		}
	}
	req, err := http.NewRequestWithContext(ctx, method, c.endpoint+path, &buf)
	if err != nil {
		return 0, err
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	if key != "" {
		req.Header.Set("Idempotency-Key", key)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := transport.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	if resp.StatusCode == 409 && method == "PATCH" && strings.HasPrefix(path, "/v1/agents/") {
		return 409, fmt.Errorf("the agent changed since planning; refresh and review a new plan")
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return resp.StatusCode, fmt.Errorf("Agents API returned HTTP %d for %s", resp.StatusCode, method)
	}
	if out != nil {
		err = json.NewDecoder(resp.Body).Decode(out)
	}
	return resp.StatusCode, err
}

func agentPath(id string) string { return "/v1/agents/" + url.PathEscape(id) }

func deploymentPath(id string) string { return "/v1/deployments/" + url.PathEscape(id) }
