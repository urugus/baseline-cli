package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"maps"
	"net/http"
	"strings"
	"testing"
)

const testID = "11111111-2222-4333-8444-555555555555"
const testURL = "https://baseline-api.issuehunt.io/api/v1/vulnerabilities"
const testToken = "mock-only-credential"

type transportFunc func(*http.Request) (*http.Response, error)

func (f transportFunc) RoundTrip(r *http.Request) (*http.Response, error) {
	if r.Body != nil {
		defer r.Body.Close()
	}
	return f(r)
}

// Intercept all requests, including ones to an unexpected host or path.
func runVulnerabilities(t *testing.T, transport transportFunc, args ...string) (string, error) {
	t.Helper()
	t.Setenv("BASELINE_API_KEY", testToken)
	t.Setenv("BASELINE_CONFIG", t.TempDir()+"/config.json")
	original := http.DefaultTransport
	http.DefaultTransport = transport
	defer func() { http.DefaultTransport = original }()
	var out bytes.Buffer
	cmd := NewRootCommand()
	cmd.SetOut(&out)
	cmd.SetErr(&out)
	cmd.SetArgs(append([]string{"vulnerabilities"}, args...))
	err := cmd.Execute()
	if strings.Contains(out.String(), testToken) || (err != nil && strings.Contains(err.Error(), testToken)) {
		t.Fatal("credential exposed")
	}
	return out.String(), err
}

func TestVulnerabilitiesUpdate(t *testing.T) {
	for _, status := range []string{"triage", "remediate", "closed.resolved", "suspend", "invalidate"} {
		t.Run(status, func(t *testing.T) {
			args := []string{"update", testID, "--status", status}
			want := map[string]string{"type": status}
			if status == "invalidate" {
				want["summary"] = "再確認済み, \"example\""
				args = append(args, "--reason", want["summary"])
			}
			calls := 0
			out, err := runVulnerabilities(t, func(r *http.Request) (*http.Response, error) {
				calls++
				if r.Method != "POST" || r.URL.String() != testURL+"/"+testID+"/actions" {
					t.Fatalf("unexpected request: %s %s", r.Method, r.URL)
				}
				if r.Header.Get("Authorization") != "Bearer "+testToken || r.Header.Get("Content-Type") != "application/json" {
					t.Fatal("incorrect authentication or content type")
				}
				var got map[string]string
				if err := json.NewDecoder(r.Body).Decode(&got); err != nil || !maps.Equal(got, want) {
					t.Fatalf("unexpected body %v, error %v", got, err)
				}
				return &http.Response{StatusCode: 201, Body: http.NoBody}, nil
			}, args...)
			if err != nil || calls != 1 || !strings.Contains(out, status) || !strings.Contains(out, testID) {
				t.Fatalf("calls=%d, output=%q, error=%v", calls, out, err)
			}
		})
	}
}

func TestVulnerabilitiesUpdateInvalidInputSendsNothing(t *testing.T) {
	for _, args := range [][]string{
		{"--status", "triage"},
		{testID, testID, "--status", "triage"},
		{"", "--status", "triage"},
		{"NB123", "--status", "triage"},
		{"../" + testID, "--status", "triage"},
		{testID + "?extra", "--status", "triage"},
		{testID},
		{testID, "--status="},
		{testID, "--status", "closed"},
		{testID, "--status", "invalid", "--status", "triage"},
		{testID, "--status", "triage", "--reason", "  "},
		{testID, "--status", "triage", "--reason", "\xff"},
		{testID, "--status", "triage", "--reason", "a", "--reason", "b"},
		{testID, "--status", "triage", "--base-url", "https://example.com"},
		{testID, "--status", "triage", "--base-url="},
		{testID, "--status", "triage", "--format", "yaml"},
		{testID, "--status", "triage", "--json"},
	} {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			_, err := runVulnerabilities(t, func(*http.Request) (*http.Response, error) {
				t.Fatal("unexpected request")
				return nil, nil
			}, append([]string{"update"}, args...)...)
			if err == nil {
				t.Fatal("expected error")
			}
		})
	}
}

func TestVulnerabilitiesUpdateErrorsDoNotRetryOrFollowRedirects(t *testing.T) {
	for _, code := range []int{0, 307, 401, 403, 422, 500} {
		calls := 0
		_, err := runVulnerabilities(t, func(r *http.Request) (*http.Response, error) {
			calls++
			if code == 0 {
				return nil, errors.New(testToken)
			}
			return &http.Response{
				StatusCode: code, Status: testToken,
				Header: http.Header{"Location": {"https://example.com/"}},
				Body:   io.NopCloser(strings.NewReader(testToken)),
			}, nil
		}, "update", testID, "--status", "invalidate")
		if err == nil || calls != 1 || (code != 0 && !strings.Contains(err.Error(), http.StatusText(code))) {
			t.Fatalf("code=%d, calls=%d, error=%v", code, calls, err)
		}
	}
}

func TestVulnerabilityReadsRemainGETOnly(t *testing.T) {
	for _, tt := range []struct {
		args      []string
		url, body string
	}{
		{[]string{"get", testID}, testURL + "/" + testID, `{"data":{}}`},
		{[]string{"list", "--status", "invalidate"}, testURL + "?page=1&perPage=20", `{"data":[]}`},
	} {
		calls := 0
		_, err := runVulnerabilities(t, func(r *http.Request) (*http.Response, error) {
			calls++
			if r.Method != "GET" || r.URL.String() != tt.url || r.Body != nil {
				t.Fatalf("unexpected request: %s %s", r.Method, r.URL)
			}
			return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(tt.body))}, nil
		}, tt.args...)
		if err != nil || calls != 1 {
			t.Fatalf("calls=%d, error=%v", calls, err)
		}
	}
}
