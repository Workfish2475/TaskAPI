package tests

import (
	"net/http"
	"testing"
	"todoAPI/routes"
)

var protectedEndpoints = []struct {
	method string
	path   string
}{
	{http.MethodGet, "/api/health-check"},
	{http.MethodGet, "/api/tags"},
	{http.MethodPost, "/api/tags"},
	{http.MethodGet, "/api/lists"},
	{http.MethodPost, "/api/lists"},
	{http.MethodGet, "/api/tasks"},
	{http.MethodGet, "/api/tasks/since?date=2026-01-01"},
	{http.MethodPost, "/api/tasks"},
	{http.MethodGet, "/api/metrics/tasks/timespan/today"},
	{http.MethodGet, "/api/metrics/tasks/by-list/today"},
	{http.MethodGet, "/api/metrics/tasks/by-tag/today"},
}

func TestAuthRejectsBadCredentials(t *testing.T) {
	relaxRateLimit(t)
	r, _ := setupTestRouter(t)

	headers := []struct {
		name  string
		value string
		set   bool
	}{
		{"no header", "", false},
		{"empty header", "", true},
		{"wrong scheme", "Basic dGVzdC10b2tlbg==", true},
		{"bare token without scheme", "test-token", true},
		{"wrong token", "Bearer not-the-token", true},
		{"empty bearer value", "Bearer ", true},
		{"whitespace bearer value", "Bearer    ", true},
		{"token prefix only", "Bearer test-toke", true},
		{"token with suffix", "Bearer test-token-extra", true},
	}

	for _, h := range headers {
		for _, ep := range protectedEndpoints {
			hdrs := map[string]string{}
			if h.set {
				hdrs["Authorization"] = h.value
			}

			w := doRequest(r, ep.method, ep.path, `{}`, hdrs)
			if w.Code != http.StatusUnauthorized {
				t.Errorf("%s %s with %s: got status %d, want %d",
					ep.method, ep.path, h.name, w.Code, http.StatusUnauthorized)
			}
		}
	}
}

func TestAuthAcceptsCorrectToken(t *testing.T) {
	r, _ := setupTestRouter(t)

	w := doRequest(r, http.MethodGet, "/api/health-check", "", map[string]string{
		"Authorization": "Bearer test-token",
	})

	if w.Code != http.StatusOK {
		t.Errorf("got status %d, want %d; body: %s", w.Code, http.StatusOK, w.Body.String())
	}
}

func TestAuthFailsClosedWhenTokenNotConfigured(t *testing.T) {
	relaxRateLimit(t)
	r, _ := setupTestRouterWithToken(t, "")

	// Even a request that "matches" an empty token must not get through.
	for _, header := range []string{"", "Bearer ", "Bearer test-token"} {
		hdrs := map[string]string{}
		if header != "" {
			hdrs["Authorization"] = header
		}

		w := doRequest(r, http.MethodGet, "/api/tags", "", hdrs)
		if w.Code != http.StatusInternalServerError {
			t.Errorf("Authorization %q: got status %d, want %d", header, w.Code, http.StatusInternalServerError)
		}
	}
}

func TestValidateConfigRequiresAPIToken(t *testing.T) {
	t.Setenv("API_TOKEN", "")
	if err := routes.ValidateConfig(); err == nil {
		t.Error("ValidateConfig() = nil with API_TOKEN unset, want an error")
	}

	t.Setenv("API_TOKEN", "some-secret")
	if err := routes.ValidateConfig(); err != nil {
		t.Errorf("ValidateConfig() = %v with API_TOKEN set, want nil", err)
	}
}
