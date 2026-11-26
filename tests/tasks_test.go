package tests

import (
	"encoding/json"
	"net/http"
	"net/url"
	"testing"
	"time"
	"todoAPI/models"
)

func TestGetTasksSinceDateOnly(t *testing.T) {
	r, db := setupTestRouter(t)

	before := time.Date(2026, 11, 23, 23, 59, 59, 0, time.UTC)
	start := time.Date(2026, 11, 24, 0, 0, 0, 0, time.UTC)
	later := time.Date(2026, 11, 24, 16, 0, 0, 0, time.UTC)

	db.Create(&[]models.Task{
		{Title: "before", DueDate: &before},
		{Title: "start", DueDate: &start},
		{Title: "later", DueDate: &later},
	})

	w := authedGet(r, "/api/tasks/since?date=2026-11-24")
	if w.Code != http.StatusOK {
		t.Fatalf("got status %d, want 200: %s", w.Code, w.Body.String())
	}

	var got []models.Task
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatalf("bad JSON: %v", err)
	}
	if len(got) != 2 {
		t.Errorf("got %d tasks, want 2 (start and later): %+v", len(got), got)
	}
	for _, task := range got {
		if task.Title == "before" {
			t.Errorf("task before the date should be excluded")
		}
	}
}

func TestGetTasksSinceDateTime(t *testing.T) {
	r, db := setupTestRouter(t)

	morning := time.Date(2026, 11, 24, 10, 0, 0, 0, time.UTC)
	afternoon := time.Date(2026, 11, 24, 16, 0, 0, 0, time.UTC)

	db.Create(&[]models.Task{
		{Title: "morning", DueDate: &morning},
		{Title: "afternoon", DueDate: &afternoon},
	})

	w := authedGet(r, "/api/tasks/since?date="+url.QueryEscape("2026-11-24T15:30:00Z"))
	if w.Code != http.StatusOK {
		t.Fatalf("got status %d, want 200: %s", w.Code, w.Body.String())
	}

	var got []models.Task
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatalf("bad JSON: %v", err)
	}
	if len(got) != 1 || got[0].Title != "afternoon" {
		t.Errorf("unexpected response: %+v", got)
	}
}

func TestGetTasksSinceInclusiveBoundary(t *testing.T) {
	r, db := setupTestRouter(t)

	boundary := time.Date(2026, 11, 24, 15, 30, 0, 0, time.UTC)
	db.Create(&models.Task{Title: "boundary", DueDate: &boundary})

	w := authedGet(r, "/api/tasks/since?date="+url.QueryEscape("2026-11-24T15:30:00Z"))
	var got []models.Task
	json.Unmarshal(w.Body.Bytes(), &got)
	if len(got) != 1 {
		t.Errorf("exact match should be included, got %+v", got)
	}

	w = authedGet(r, "/api/tasks/since?date="+url.QueryEscape("2026-11-24T15:30:01Z"))
	got = nil
	json.Unmarshal(w.Body.Bytes(), &got)
	if len(got) != 0 {
		t.Errorf("one second later should exclude it, got %+v", got)
	}
}

func TestGetTasksSinceTimeZones(t *testing.T) {
	r, db := setupTestRouter(t)

	due := time.Date(2026, 11, 24, 15, 30, 0, 0, time.UTC)
	db.Create(&models.Task{Title: "task", DueDate: &due})

	for _, since := range []string{
		"2026-11-24T15:30:00Z",
		"2026-11-24T10:30:00-05:00",
		"2026-11-24T17:30:00+02:00",
	} {
		w := authedGet(r, "/api/tasks/since?date="+url.QueryEscape(since))
		var got []models.Task
		json.Unmarshal(w.Body.Bytes(), &got)
		if len(got) != 1 {
			t.Errorf("%s: got %d tasks, want 1", since, len(got))
		}
	}
}

func TestGetTasksSinceInvalid(t *testing.T) {
	r, _ := setupTestRouter(t)

	for _, path := range []string{
		"/api/tasks/since",
		"/api/tasks/since?date=",
		"/api/tasks/since?date=not-a-date",
		"/api/tasks/since?date=2026-13-45",
		"/api/tasks/since?date=" + url.QueryEscape("2026-11-24T25:00:00Z"),
	} {
		w := authedGet(r, path)
		if w.Code != http.StatusBadRequest {
			t.Errorf("%s: got status %d, want 400", path, w.Code)
		}
	}
}

func TestGetTasksUnchangedWithoutSince(t *testing.T) {
	r, db := setupTestRouter(t)

	due := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
	db.Create(&[]models.Task{
		{Title: "old", DueDate: &due},
		{Title: "done", Completed: true},
	})

	w := authedGet(r, "/api/tasks")
	if w.Code != http.StatusOK {
		t.Fatalf("got status %d, want 200: %s", w.Code, w.Body.String())
	}

	var got []models.Task
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatalf("bad JSON: %v", err)
	}
	if len(got) != 2 {
		t.Errorf("got %d tasks, want 2", len(got))
	}
}
