package baseline

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"
)

// From the Baseline API v1 "vulnerabilities action" request schema.
var vulnerabilityStatuses = []string{"triage", "remediate", "closed.resolved", "suspend", "invalidate"}

func VulnerabilityStatuses() string {
	return strings.Join(vulnerabilityStatuses, ", ")
}

var vulnerabilityID = regexp.MustCompile(`(?i)^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

func (c *Client) UpdateVulnerabilityStatus(ctx context.Context, id, status, reason string) error {
	if c.baseURL != defaultBaseURL {
		return errors.New("custom --base-url is only supported for reads")
	}
	if !vulnerabilityID.MatchString(id) {
		return errors.New("vulnerability ID must be a UUID")
	}
	if !slices.Contains(vulnerabilityStatuses, status) {
		return fmt.Errorf("expected --status to be one of: %s", VulnerabilityStatuses())
	}
	if !utf8.ValidString(reason) {
		return errors.New("--reason must be valid UTF-8")
	}

	body, err := json.Marshal(struct {
		Type    string `json:"type"`
		Summary string `json:"summary,omitempty"`
	}{Type: status, Summary: reason})
	if err != nil {
		return err
	}
	endpoint := defaultBaseURL + "/api/v1/vulnerabilities/" + id + "/actions"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	// Do not replay a write or forward credentials to a redirect target.
	client := *c.httpClient
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	resp, err := client.Do(req)
	if err != nil {
		return errors.New("status change could not be confirmed; check the vulnerability before retrying")
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		// Error bodies and custom status text can contain sensitive data.
		return fmt.Errorf("status change failed: HTTP %d %s", resp.StatusCode, http.StatusText(resp.StatusCode))
	}
	return nil
}
