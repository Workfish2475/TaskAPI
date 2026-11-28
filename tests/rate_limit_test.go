package tests

import (
	"encoding/json"
	"net/http"
	"os"
	"testing"
)

func TestRateLimits(t *testing.T) {

	const (
		defaultRateLimit  = 10
		defaultBurstLimit = 20
	)

	if got := os.Getenv("RATE_LIMIT"); got != "" {
		t.Errorf("expected RATE_LIMIT to be unset by default, got %q", got)
	}
	if got := os.Getenv("BURST_LIMIT"); got != "" {
		t.Errorf("expected BURST_LIMIT to be unset by default, got %q", got)
	}

	r, _ := setupTestRouter(t)

	for i := range defaultBurstLimit {
		w := authedGet(r, "/api/health-check")
		if w.Code != http.StatusOK {
			t.Errorf("request %d/%d: got status %d, want %d; body: %s",
				i+1, defaultBurstLimit, w.Code, http.StatusOK, w.Body.String())
		}
	}

	w := authedGet(r, "/api/health-check")
	if w.Code != http.StatusTooManyRequests {
		t.Errorf("rate-limited request: got status %d, want %d; body: %s",
			w.Code, http.StatusTooManyRequests, w.Body.String())
	}

	var body map[string]string
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Errorf("failed to decode rate-limit response: %v", err)
	}
	if body["error"] != "rate limit exceeded" {
		t.Errorf("error message = %q, want %q", body["error"], "rate limit exceeded")
	}
}
