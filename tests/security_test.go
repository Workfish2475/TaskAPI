package tests

import (
	"net/http"
	"net/url"
	"strings"
	"testing"
	"todoAPI/models"
)

// Path IDs must only ever be bound as query parameters. If a handler hands the
// raw string to GORM as an inline condition, input like "0 OR 1=1" becomes SQL
// and matches every row.
func TestIDLookupsAreNotInjectable(t *testing.T) {
	relaxRateLimit(t)
	r, db := setupTestRouter(t)

	mustCreate(t, db, &models.Tag{Name: "secret-tag"})
	mustCreate(t, db, &models.List{Name: "secret-list"})
	mustCreate(t, db, &models.Task{Title: "secret-task"})

	payloads := []string{
		"0 OR 1=1",
		"1 OR 1=1",
		"0 OR id IS NOT NULL",
		"' OR '1'='1",
		"1; DROP TABLE tags",
		"-1 UNION SELECT 1,2,3",
		"abc",
	}
	resources := []string{"tags", "lists", "tasks"}

	for _, resource := range resources {
		for _, payload := range payloads {
			path := "/api/" + resource + "/" + url.PathEscape(payload)

			w := authedGet(r, path)
			if w.Code != http.StatusNotFound {
				t.Errorf("GET %s: got status %d, want %d; body: %s", path, w.Code, http.StatusNotFound, w.Body.String())
			}
			if strings.Contains(w.Body.String(), "secret") {
				t.Errorf("GET %s leaked a record: %s", path, w.Body.String())
			}
		}
	}

	// The write paths look records up by ID too.
	for _, payload := range payloads {
		escaped := url.PathEscape(payload)

		if w := authedPatch(r, "/api/tags/"+escaped, `{"name":"pwned"}`); w.Code != http.StatusNotFound {
			t.Errorf("PATCH tag %q: got status %d, want %d", payload, w.Code, http.StatusNotFound)
		}
		if w := authedPost(r, "/api/lists/"+escaped, `{"name":"pwned"}`); w.Code != http.StatusNotFound {
			t.Errorf("POST list %q: got status %d, want %d", payload, w.Code, http.StatusNotFound)
		}
		if w := authedPost(r, "/api/tasks/"+escaped, `{"title":"pwned"}`); w.Code != http.StatusNotFound {
			t.Errorf("POST task %q: got status %d, want %d", payload, w.Code, http.StatusNotFound)
		}
		for _, resource := range resources {
			if w := authedDelete(r, "/api/"+resource+"/"+escaped); w.Code != http.StatusNotFound {
				t.Errorf("DELETE %s %q: got status %d, want %d", resource, payload, w.Code, http.StatusNotFound)
			}
		}
	}

	// Nothing was modified or removed along the way.
	var tag models.Tag
	var list models.List
	var task models.Task
	if err := db.First(&tag).Error; err != nil || tag.Name != "secret-tag" {
		t.Errorf("tag changed or missing: %+v, err=%v", tag, err)
	}
	if err := db.First(&list).Error; err != nil || list.Name != "secret-list" {
		t.Errorf("list changed or missing: %+v, err=%v", list, err)
	}
	if err := db.First(&task).Error; err != nil || task.Title != "secret-task" {
		t.Errorf("task changed or missing: %+v, err=%v", task, err)
	}
}

// When the database fails, clients get a generic 500 rather than driver text
// such as table names or "sql: database is closed".
func TestInternalErrorsDoNotLeakDatabaseDetails(t *testing.T) {
	relaxRateLimit(t)
	r, db := setupTestRouter(t)

	mustCreate(t, db, &models.Tag{Name: "errands"})
	mustCreate(t, db, &models.List{Name: "Work"})
	mustCreate(t, db, &models.Task{Title: "task"})

	sqlDB, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	if err := sqlDB.Close(); err != nil {
		t.Fatal(err)
	}

	requests := []struct {
		method string
		path   string
		body   string
	}{
		{http.MethodGet, "/api/tags", ""},
		{http.MethodGet, "/api/tags/1", ""},
		{http.MethodPost, "/api/tags", `{"name":"new"}`},
		{http.MethodPatch, "/api/tags/1", `{"name":"new"}`},
		{http.MethodDelete, "/api/tags/1", ""},
		{http.MethodGet, "/api/lists", ""},
		{http.MethodGet, "/api/lists/1", ""},
		{http.MethodPost, "/api/lists", `{"name":"new"}`},
		{http.MethodPost, "/api/lists/1", `{"name":"new"}`},
		{http.MethodDelete, "/api/lists/1", ""},
		{http.MethodDelete, "/api/lists/1?include_tasks=true", ""},
		{http.MethodGet, "/api/tasks", ""},
		{http.MethodGet, "/api/tasks/1", ""},
		{http.MethodGet, "/api/tasks/since?date=2026-01-01", ""},
		{http.MethodPost, "/api/tasks", `{"title":"new"}`},
		{http.MethodPost, "/api/tasks", `{"title":"new","list_id":1}`},
		{http.MethodPost, "/api/tasks", `{"title":"new","tags":[{"id":1}]}`},
		{http.MethodPost, "/api/tasks/1", `{"title":"new"}`},
		{http.MethodDelete, "/api/tasks/1", ""},
		{http.MethodGet, "/api/metrics/tasks/timespan/today", ""},
		{http.MethodGet, "/api/metrics/tasks/by-list/today", ""},
		{http.MethodGet, "/api/metrics/tasks/by-tag/today", ""},
	}

	for _, req := range requests {
		w := doRequest(r, req.method, req.path, req.body, map[string]string{
			"Authorization": "Bearer test-token",
		})

		if w.Code != http.StatusInternalServerError {
			t.Errorf("%s %s: got status %d, want %d (a database failure is not a 404)",
				req.method, req.path, w.Code, http.StatusInternalServerError)
		}

		body := strings.ToLower(w.Body.String())
		for _, leak := range []string{"sql", "database", "closed", "sqlite", "gorm", "tags", "tasks", "lists", "task_tags"} {
			if strings.Contains(body, leak) {
				t.Errorf("%s %s: response leaks %q: %s", req.method, req.path, leak, w.Body.String())
			}
		}
	}
}

func TestRequestBodyTooLargeIsRejected(t *testing.T) {
	relaxRateLimit(t)
	r, db := setupTestRouter(t)

	huge := `{"name":"` + strings.Repeat("a", 2<<20) + `"}`

	for _, path := range []string{"/api/tags", "/api/lists"} {
		w := authedPost(r, path, huge)
		if w.Code != http.StatusRequestEntityTooLarge {
			t.Errorf("POST %s: got status %d, want %d", path, w.Code, http.StatusRequestEntityTooLarge)
		}
	}

	hugeTask := `{"title":"` + strings.Repeat("a", 2<<20) + `"}`
	if w := authedPost(r, "/api/tasks", hugeTask); w.Code != http.StatusRequestEntityTooLarge {
		t.Errorf("POST /api/tasks: got status %d, want %d", w.Code, http.StatusRequestEntityTooLarge)
	}

	var tags, lists, tasks int64
	db.Model(&models.Tag{}).Count(&tags)
	db.Model(&models.List{}).Count(&lists)
	db.Model(&models.Task{}).Count(&tasks)
	if tags+lists+tasks != 0 {
		t.Errorf("oversized requests created records: tags=%d lists=%d tasks=%d", tags, lists, tasks)
	}
}
