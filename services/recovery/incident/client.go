package incident

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const StateRecovering = "RECOVERING"

// Client calls Charlie team's Incident state-transition API.
type Client struct {
	baseURL string
	http    *http.Client
}

func NewClient(baseURL string) *Client {
	return &Client{
		baseURL: strings.TrimRight(baseURL, "/"),
		http:    &http.Client{Timeout: 5 * time.Second},
	}
}

func (c *Client) UpdateState(ctx context.Context, incidentID, state string) error {
	if c == nil || c.baseURL == "" {
		return fmt.Errorf("Incident Service URL is not configured")
	}
	if strings.TrimSpace(incidentID) == "" {
		return fmt.Errorf("incidentId is required for state update")
	}
	base, err := url.Parse(c.baseURL)
	if err != nil || (base.Scheme != "http" && base.Scheme != "https") || base.Host == "" {
		return fmt.Errorf("invalid Incident Service URL")
	}
	body, err := json.Marshal(struct {
		NewState string `json:"newState"`
	}{NewState: state})
	if err != nil {
		return err
	}
	endpoint := c.baseURL + "/api/v1/incidents/" + url.PathEscape(incidentID) + "/state"
	req, err := http.NewRequestWithContext(ctx, http.MethodPatch, endpoint, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("create incident state request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("update incident %s state: %w", incidentID, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		detail, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return fmt.Errorf("update incident %s state: HTTP %d: %s", incidentID, resp.StatusCode, strings.TrimSpace(string(detail)))
	}
	return nil
}
