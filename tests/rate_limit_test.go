package tests

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
)

func authedGetWithIP(r http.Handler, url, ip string) *httptest.ResponseRecorder {
	if ip == "" {
		return authedGet(r, url)
	}

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, url, nil)
	req.Header.Set("Authorization", "Bearer test-token")
	req.RemoteAddr = ip + ":12345"
	req.Header.Set("X-Forwarded-For", ip)
	r.ServeHTTP(w, req)
	return w
}

func TestRateLimits(t *testing.T) {
	const (
		defaultRateLimit   = 10
		defaultBurstLimit  = 20
		defaultClientLimit = 10
	)

	if got := os.Getenv("RATE_LIMIT"); got != "" {
		t.Errorf("expected RATE_LIMIT to be unset by default, got %q", got)
	}
	if got := os.Getenv("BURST_LIMIT"); got != "" {
		t.Errorf("expected BURST_LIMIT to be unset by default, got %q", got)
	}
	if got := os.Getenv("clientLimit"); got != "" {
		t.Errorf("expected clientLimit to be unset by default, got %q", got)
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
	_ = defaultRateLimit
	_ = defaultClientLimit
}

func TestRateLimitsCustomEnv(t *testing.T) {
	t.Setenv("RATE_LIMIT", "5")
	t.Setenv("BURST_LIMIT", "3")

	r, _ := setupTestRouter(t)

	for i := range 3 {
		w := authedGet(r, "/api/health-check")
		if w.Code != http.StatusOK {
			t.Errorf("request %d/3: got status %d, want %d; body: %s",
				i+1, w.Code, http.StatusOK, w.Body.String())
		}
	}

	w := authedGet(r, "/api/health-check")
	if w.Code != http.StatusTooManyRequests {
		t.Errorf("4th request: got status %d, want %d; body: %s",
			w.Code, http.StatusTooManyRequests, w.Body.String())
	}
}

func TestRateLimitsPerClient(t *testing.T) {
	t.Setenv("BURST_LIMIT", "1")
	t.Setenv("clientLimit", "2")

	r, _ := setupTestRouter(t)

	for c := 1; c <= 2; c++ {
		ip := fmt.Sprintf("198.51.100.%d", c)
		first := authedGetWithIP(r, "/api/health-check", ip)
		if first.Code != http.StatusOK {
			t.Errorf("client %s first request: got status %d, want %d; body: %s",
				ip, first.Code, http.StatusOK, first.Body.String())
		}

		second := authedGetWithIP(r, "/api/health-check", ip)
		if second.Code != http.StatusTooManyRequests {
			t.Errorf("client %s second request: got status %d, want %d; body: %s",
				ip, second.Code, http.StatusTooManyRequests, second.Body.String())
		}
	}
}
