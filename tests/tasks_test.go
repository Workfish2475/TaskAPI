package tests

import (
	"encoding/json"
	"net/http"
	"net/url"
	"testing"
	"time"
	"todoAPI/models"
)

func TestGetTasksSince(t *testing.T) {
	t.Setenv("API_TOKEN", "test-token")
	r, db := setupTestRouter(t)

	now := time.Now().UTC().Truncate(time.Second)
	pastDue := now.Add(-48 * time.Hour)
	futureDue := now.Add(48 * time.Hour)
	completedFutureDue := now.Add(72 * time.Hour)

	seedTasks := []models.Task{
		{
			Title:     "Past open task",
			Completed: false,
			DueDate:   &pastDue,
		},
		{
			Title:     "Upcoming open task",
			Completed: false,
			DueDate:   &futureDue,
		},
		{
			Title:     "Upcoming completed task",
			Completed: true,
			DueDate:   &completedFutureDue,
		},
	}

	if err := db.Create(&seedTasks).Error; err != nil {
		t.Fatalf("failed to seed tasks: %v", err)
	}

	w := authedGet(r, "/api/tasks/since")
	if w.Code != http.StatusBadRequest {
		t.Errorf("missing date: got status %d, want %d", w.Code, http.StatusBadRequest)
	}

	w = authedGet(r, "/api/tasks/since?date=not-a-date")
	if w.Code != http.StatusBadRequest {
		t.Errorf("invalid date: got status %d, want %d", w.Code, http.StatusBadRequest)
	}

	dateStr := now.Add(-24 * time.Hour).Format("2006-01-02")
	w = authedGet(r, "/api/tasks/since?date="+url.QueryEscape(dateStr))
	if w.Code != http.StatusOK {
		t.Fatalf("date-only: got status %d, want %d: %s", w.Code, http.StatusOK, w.Body.String())
	}

	var got []models.Task
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatalf("date-only: bad JSON: %v", err)
	}
	if len(got) != 1 || got[0].Title != "Upcoming open task" {
		t.Errorf("date-only: unexpected response: %+v", got)
	}

	sinceStr := now.Format(time.RFC3339)
	w = authedGet(r, "/api/tasks/since?date="+url.QueryEscape(sinceStr))
	if w.Code != http.StatusOK {
		t.Fatalf("RFC3339: got status %d, want %d: %s", w.Code, http.StatusOK, w.Body.String())
	}

	got = nil
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatalf("RFC3339: bad JSON: %v", err)
	}
	if len(got) != 1 || got[0].Title != "Upcoming open task" {
		t.Errorf("RFC3339: unexpected response: %+v", got)
	}
}
