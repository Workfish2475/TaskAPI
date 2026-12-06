package tests

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"todoAPI/routes"

	"github.com/gin-gonic/gin"
)

// authedGetWithIP sends an authenticated GET that arrives from ip at the TCP
// level. It deliberately sets no forwarding headers.
func authedGetWithIP(r http.Handler, url, ip string) *httptest.ResponseRecorder {
	if ip == "" {
		return authedGet(r, url)
	}
	return requestFrom(r, url, ip, nil)
}

func TestRateLimits(t *testing.T) {
	const defaultBurstLimit = 20

	// Empty values fall back to the built-in defaults, whatever the caller's
	// environment looks like.
	t.Setenv("RATE_LIMIT", "")
	t.Setenv("BURST_LIMIT", "")
	t.Setenv("clientLimit", "")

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

// Auth failures must count against the limiter, otherwise the token can be
// guessed as fast as the server can answer.
func TestRateLimitAppliesToUnauthenticatedRequests(t *testing.T) {
	t.Setenv("RATE_LIMIT", "1")
	t.Setenv("BURST_LIMIT", "3")

	r, _ := setupTestRouter(t)

	for i := range 3 {
		w := doRequest(r, http.MethodGet, "/api/tags", "", map[string]string{
			"Authorization": "Bearer wrong-guess",
		})
		if w.Code != http.StatusUnauthorized {
			t.Errorf("guess %d: got status %d, want %d", i+1, w.Code, http.StatusUnauthorized)
		}
	}

	w := doRequest(r, http.MethodGet, "/api/tags", "", map[string]string{
		"Authorization": "Bearer wrong-guess",
	})
	if w.Code != http.StatusTooManyRequests {
		t.Errorf("4th guess: got status %d, want %d; body: %s", w.Code, http.StatusTooManyRequests, w.Body.String())
	}

	// Once throttled, even the correct token is held back until tokens refill.
	w = authedGet(r, "/api/tags")
	if w.Code != http.StatusTooManyRequests {
		t.Errorf("correct token while throttled: got status %d, want %d", w.Code, http.StatusTooManyRequests)
	}
}

// With no trusted proxies configured, X-Forwarded-For is attacker-controlled
// and must not be used to pick a rate-limit bucket.
func TestRateLimitIgnoresSpoofedForwardedFor(t *testing.T) {
	t.Setenv("RATE_LIMIT", "1")
	t.Setenv("BURST_LIMIT", "1")
	t.Setenv("TRUSTED_PLATFORM", "")
	t.Setenv("TRUSTED_PROXIES", "")

	r, _ := setupTestRouter(t)

	first := requestFrom(r, "/api/health-check", "198.51.100.1", map[string]string{
		"X-Forwarded-For": "203.0.113.1",
	})
	if first.Code != http.StatusOK {
		t.Fatalf("first request: got status %d, want %d", first.Code, http.StatusOK)
	}

	for i := 2; i <= 5; i++ {
		w := requestFrom(r, "/api/health-check", "198.51.100.1", map[string]string{
			"X-Forwarded-For": fmt.Sprintf("203.0.113.%d", i),
		})
		if w.Code != http.StatusTooManyRequests {
			t.Errorf("request %d with a new spoofed X-Forwarded-For: got status %d, want %d",
				i, w.Code, http.StatusTooManyRequests)
		}
	}
}

func TestRateLimitIgnoresSpoofedPlatformHeaderByDefault(t *testing.T) {
	t.Setenv("RATE_LIMIT", "1")
	t.Setenv("BURST_LIMIT", "1")
	t.Setenv("TRUSTED_PLATFORM", "")
	t.Setenv("TRUSTED_PROXIES", "")

	r, _ := setupTestRouter(t)

	first := requestFrom(r, "/api/health-check", "198.51.100.1", map[string]string{"Fly-Client-IP": "203.0.113.1"})
	second := requestFrom(r, "/api/health-check", "198.51.100.1", map[string]string{"Fly-Client-IP": "203.0.113.2"})

	if first.Code != http.StatusOK {
		t.Fatalf("first request: got status %d, want %d", first.Code, http.StatusOK)
	}
	if second.Code != http.StatusTooManyRequests {
		t.Errorf("second request with a different Fly-Client-IP: got status %d, want %d; the header must be ignored unless TRUSTED_PLATFORM=fly",
			second.Code, http.StatusTooManyRequests)
	}
}

// Behind Fly's edge every request shares the proxy's TCP address, so the
// limiter has to key on Fly-Client-IP when that platform is trusted.
func TestRateLimitUsesFlyClientIPWhenPlatformTrusted(t *testing.T) {
	t.Setenv("RATE_LIMIT", "1")
	t.Setenv("BURST_LIMIT", "1")
	t.Setenv("TRUSTED_PLATFORM", "fly")

	r, _ := setupTestRouter(t)

	const proxyIP = "172.16.0.1"

	a1 := requestFrom(r, "/api/health-check", proxyIP, map[string]string{"Fly-Client-IP": "203.0.113.1"})
	b1 := requestFrom(r, "/api/health-check", proxyIP, map[string]string{"Fly-Client-IP": "203.0.113.2"})
	a2 := requestFrom(r, "/api/health-check", proxyIP, map[string]string{"Fly-Client-IP": "203.0.113.1"})

	if a1.Code != http.StatusOK {
		t.Errorf("client A first request: got status %d, want %d", a1.Code, http.StatusOK)
	}
	if b1.Code != http.StatusOK {
		t.Errorf("client B first request: got status %d, want %d; clients behind the proxy must not share a bucket", b1.Code, http.StatusOK)
	}
	if a2.Code != http.StatusTooManyRequests {
		t.Errorf("client A second request: got status %d, want %d", a2.Code, http.StatusTooManyRequests)
	}
}

func TestRateLimitHonorsForwardedForOnlyFromTrustedProxy(t *testing.T) {
	t.Setenv("RATE_LIMIT", "1")
	t.Setenv("BURST_LIMIT", "1")
	t.Setenv("TRUSTED_PLATFORM", "")
	t.Setenv("TRUSTED_PROXIES", "10.0.0.1")

	r, _ := setupTestRouter(t)

	// From the trusted proxy, distinct forwarded clients get distinct buckets.
	a := requestFrom(r, "/api/health-check", "10.0.0.1", map[string]string{"X-Forwarded-For": "203.0.113.1"})
	b := requestFrom(r, "/api/health-check", "10.0.0.1", map[string]string{"X-Forwarded-For": "203.0.113.2"})
	if a.Code != http.StatusOK || b.Code != http.StatusOK {
		t.Errorf("trusted proxy: got statuses %d and %d, want both %d", a.Code, b.Code, http.StatusOK)
	}

	// From anyone else, the header is ignored.
	first := requestFrom(r, "/api/health-check", "198.51.100.9", map[string]string{"X-Forwarded-For": "203.0.113.50"})
	second := requestFrom(r, "/api/health-check", "198.51.100.9", map[string]string{"X-Forwarded-For": "203.0.113.51"})
	if first.Code != http.StatusOK {
		t.Fatalf("untrusted peer first request: got status %d, want %d", first.Code, http.StatusOK)
	}
	if second.Code != http.StatusTooManyRequests {
		t.Errorf("untrusted peer with spoofed header: got status %d, want %d", second.Code, http.StatusTooManyRequests)
	}
}

func TestConfigureClientIPRejectsBadConfig(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Setenv("TRUSTED_PLATFORM", "not-a-platform")
	if err := routes.ConfigureClientIP(gin.New()); err == nil {
		t.Error("unknown TRUSTED_PLATFORM was accepted, want an error")
	}

	t.Setenv("TRUSTED_PLATFORM", "")
	t.Setenv("TRUSTED_PROXIES", "not-an-ip")
	if err := routes.ConfigureClientIP(gin.New()); err == nil {
		t.Error("invalid TRUSTED_PROXIES entry was accepted, want an error")
	}
}
