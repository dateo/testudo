package pushrelay

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/dateo/testudo/internal/push"
)

// Client is a node's side of the relay.
type Client struct {
	URL            string // the relay's base URL
	NodeID, Secret string
	HTTP           *http.Client
}

func (c *Client) http() *http.Client {
	if c.HTTP != nil {
		return c.HTTP
	}
	return &http.Client{Timeout: 15 * time.Second}
}

func (c *Client) call(ctx context.Context, path string, in, out any) (int, error) {
	raw, _ := json.Marshal(in)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimSuffix(c.URL, "/")+path, bytes.NewReader(raw))
	if err != nil {
		return 0, err
	}
	req.Header.Set("Content-Type", "application/json")
	if c.NodeID != "" {
		req.Header.Set("Authorization", "Bearer "+c.NodeID+"."+c.Secret)
	}
	resp, err := c.http().Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
	if resp.StatusCode/100 != 2 {
		var e struct {
			Error string `json:"error"`
		}
		_ = json.Unmarshal(body, &e)
		if e.Error == "" {
			e.Error = http.StatusText(resp.StatusCode)
		}
		return resp.StatusCode, fmt.Errorf("push relay: %d %s", resp.StatusCode, e.Error)
	}
	if out != nil && len(body) > 0 {
		if err := json.Unmarshal(body, out); err != nil {
			return resp.StatusCode, fmt.Errorf("push relay: %w", err)
		}
	}
	return resp.StatusCode, nil
}

// Register makes this node known to the relay.
func (c *Client) Register(ctx context.Context) (id, secret string, err error) {
	var out struct {
		ID     string `json:"node_id"`
		Secret string `json:"secret"`
	}
	if _, err := c.call(ctx, "/v1/nodes", struct{}{}, &out); err != nil {
		return "", "", err
	}
	return out.ID, out.Secret, nil
}

// Handle trades a phone's APNs token for a handle; status 401 says the
// relay no longer knows this node.
func (c *Client) Handle(ctx context.Context, token, environment, kind string) (string, int, error) {
	var out struct {
		Handle string `json:"handle"`
	}
	status, err := c.call(ctx, "/v1/handles", map[string]string{"apns_token": token, "environment": environment, "kind": kind}, &out)
	return out.Handle, status, err
}

// Send delivers a content-free notice; d.Token is the handle.
func (c *Client) Send(ctx context.Context, d push.Device, collapse string) push.Result {
	return c.result(c.call(ctx, "/v1/push", map[string]any{"handle": d.Token, "collapse": collapse}, nil))
}

// SendActivity updates or ends a Live Activity; d.Token is its handle.
func (c *Client) SendActivity(ctx context.Context, d push.Device, a push.Activity) push.Result {
	ends := 0.0
	if !a.EndsAt.IsZero() {
		ends = float64(a.EndsAt.Unix())
	}
	return c.result(c.call(ctx, "/v1/push", map[string]any{"handle": d.Token,
		"activity": map[string]any{"state": a.State, "ends_at": ends, "end": a.End}}, nil))
}

func (c *Client) result(status int, err error) push.Result {
	if err == nil {
		return push.Result{OK: true, Status: status}
	}
	return push.Result{Status: status, Reason: err.Error(), Gone: status == http.StatusGone || status == http.StatusBadRequest && strings.Contains(err.Error(), "not a handle")}
}
