package tests

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"gorm.io/gorm"
)

// mustCreate inserts value and fails the test if the insert errors, so setup
// problems show up at the source instead of as confusing assertion failures.
func mustCreate(t *testing.T, db *gorm.DB, value any) {
	t.Helper()
	if err := db.Create(value).Error; err != nil {
		t.Fatalf("failed to create test fixture: %v", err)
	}
}

func itoa(id uint) string {
	return strconv.FormatUint(uint64(id), 10)
}

// decodeJSON decodes the recorded response body into dst, failing the test on
// malformed JSON.
func decodeJSON(t *testing.T, w *httptest.ResponseRecorder, dst any) {
	t.Helper()
	if err := json.Unmarshal(w.Body.Bytes(), dst); err != nil {
		t.Fatalf("failed to decode response %q: %v", w.Body.String(), err)
	}
}

// relaxRateLimit raises the limiter far enough that tests which send many
// requests from one client don't trip it. Call before setupTestRouter.
func relaxRateLimit(t *testing.T) {
	t.Helper()
	t.Setenv("RATE_LIMIT", "10000")
	t.Setenv("BURST_LIMIT", "10000")
}

// doRequest sends a request with no implicit headers, so tests control auth
// and client identity exactly.
func doRequest(r http.Handler, method, path, body string, headers map[string]string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()

	var reader *bytes.Buffer
	if body != "" {
		reader = bytes.NewBufferString(body)
	} else {
		reader = bytes.NewBuffer(nil)
	}

	req, _ := http.NewRequest(method, path, reader)
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}

	r.ServeHTTP(w, req)
	return w
}

// requestFrom sends an authenticated GET that appears to come from remoteIP at
// the TCP level, with any extra headers applied.
func requestFrom(r http.Handler, path, remoteIP string, headers map[string]string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, path, nil)
	req.Header.Set("Authorization", "Bearer test-token")
	req.RemoteAddr = remoteIP + ":12345"
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	r.ServeHTTP(w, req)
	return w
}
