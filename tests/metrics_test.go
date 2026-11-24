package tests

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
	"todoAPI/models"
)

type metricPointResponse struct {
	Date       time.Time `json:"date"`
	Label      string    `json:"label"`
	Completed  int       `json:"completed"`
	Incomplete int       `json:"incomplete"`
	Total      int       `json:"total"`
}

type timespanMetricsResponse struct {
	Timespan       string                `json:"timespan"`
	Start          time.Time             `json:"start"`
	End            time.Time             `json:"end"`
	TotalCompleted int                   `json:"total_completed"`
	TotalTasks     int                   `json:"total_tasks"`
	Series         []metricPointResponse `json:"series"`
}

type categoryMetricResponse struct {
	ID         uint   `json:"id"`
	Label      string `json:"label"`
	Color      string `json:"color"`
	Completed  int    `json:"completed"`
	Incomplete int    `json:"incomplete"`
	Total      int    `json:"total"`
}

type categoryTimespanMetricsResponse struct {
	Timespan       string                   `json:"timespan"`
	Start          time.Time                `json:"start"`
	End            time.Time                `json:"end"`
	TotalCompleted int                      `json:"total_completed"`
	TotalTasks     int                      `json:"total_tasks"`
	Series         []categoryMetricResponse `json:"series"`
}

func TestGetTasksTimespanMetricsToday(t *testing.T) {
	r, db := setupTestRouter(t)

	now := time.Now()
	todayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())

	nineAM := todayStart.Add(9 * time.Hour)
	twoPM := todayStart.Add(14 * time.Hour)
	yesterday := todayStart.Add(-4 * time.Hour)

	db.Create(&models.Task{Title: "Morning done", Completed: true, DueDate: &nineAM})
	db.Create(&models.Task{Title: "Morning todo", Completed: false, DueDate: &nineAM})
	db.Create(&models.Task{Title: "Afternoon done", Completed: true, DueDate: &twoPM})
	db.Create(&models.Task{Title: "Yesterday done", Completed: true, DueDate: &yesterday})
	db.Create(&models.Task{Title: "No due date", Completed: true})

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/api/metrics/tasks/timespan/today", nil)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("got status %d, want %d; body: %s", w.Code, http.StatusOK, w.Body.String())
	}

	var resp timespanMetricsResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if resp.Timespan != "today" {
		t.Errorf("timespan = %q, want %q", resp.Timespan, "today")
	}
	if resp.TotalCompleted != 2 {
		t.Errorf("total_completed = %d, want %d", resp.TotalCompleted, 2)
	}
	if resp.TotalTasks != 3 {
		t.Errorf("total_tasks = %d, want %d", resp.TotalTasks, 3)
	}
	if len(resp.Series) != 24 {
		t.Fatalf("len(series) = %d, want 24 hourly buckets", len(resp.Series))
	}

	nineBucket := resp.Series[9]
	if nineBucket.Label != "09:00" {
		t.Errorf("series[9].label = %q, want %q", nineBucket.Label, "09:00")
	}
	if nineBucket.Completed != 1 || nineBucket.Incomplete != 1 || nineBucket.Total != 2 {
		t.Errorf("series[9] = %+v, want completed=1 incomplete=1 total=2", nineBucket)
	}

	if resp.Series[0].Total != 0 {
		t.Errorf("series[0].total = %d, want 0", resp.Series[0].Total)
	}
}

func TestGetTasksTimespanMetricsWeek(t *testing.T) {
	r, db := setupTestRouter(t)

	now := time.Now()
	todayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	offset := (int(todayStart.Weekday()) + 6) % 7
	weekStart := todayStart.AddDate(0, 0, -offset)

	monday := weekStart.Add(10 * time.Hour)
	wednesday := weekStart.AddDate(0, 0, 2).Add(10 * time.Hour)
	lastWeek := weekStart.AddDate(0, 0, -1)

	db.Create(&models.Task{Title: "Mon task", Completed: true, DueDate: &monday})
	db.Create(&models.Task{Title: "Wed task", Completed: false, DueDate: &wednesday})
	db.Create(&models.Task{Title: "Prev week", Completed: true, DueDate: &lastWeek})

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/api/metrics/tasks/timespan/week", nil)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("got status %d, want %d; body: %s", w.Code, http.StatusOK, w.Body.String())
	}

	var resp timespanMetricsResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if len(resp.Series) != 7 {
		t.Fatalf("len(series) = %d, want 7 daily buckets", len(resp.Series))
	}
	if resp.TotalCompleted != 1 || resp.TotalTasks != 2 {
		t.Errorf("totals = (%d/%d), want (1/2)", resp.TotalCompleted, resp.TotalTasks)
	}
	if resp.Series[0].Label != "Mon" || resp.Series[0].Completed != 1 {
		t.Errorf("Monday bucket = %+v, want Label=Mon Completed=1", resp.Series[0])
	}
	if resp.Series[2].Label != "Wed" || resp.Series[2].Incomplete != 1 {
		t.Errorf("Wednesday bucket = %+v, want Label=Wed Incomplete=1", resp.Series[2])
	}
}

func TestGetTasksTimespanMetricsYear(t *testing.T) {
	r, db := setupTestRouter(t)

	now := time.Now()
	yearStart := time.Date(now.Year(), time.January, 1, 0, 0, 0, 0, now.Location())

	janTask := yearStart.AddDate(0, 0, 10)
	juneTask := yearStart.AddDate(0, 5, 10)
	prevYear := yearStart.AddDate(0, 0, -5)

	db.Create(&models.Task{Title: "Jan done", Completed: true, DueDate: &janTask})
	db.Create(&models.Task{Title: "Jun done", Completed: true, DueDate: &juneTask})
	db.Create(&models.Task{Title: "Last year", Completed: true, DueDate: &prevYear})

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/api/metrics/tasks/timespan/year", nil)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("got status %d, want %d; body: %s", w.Code, http.StatusOK, w.Body.String())
	}

	var resp timespanMetricsResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if len(resp.Series) != 12 {
		t.Fatalf("len(series) = %d, want 12 monthly buckets", len(resp.Series))
	}
	if resp.TotalCompleted != 2 || resp.TotalTasks != 2 {
		t.Errorf("totals = (%d/%d), want (2/2)", resp.TotalCompleted, resp.TotalTasks)
	}
	if resp.Series[0].Label != "Jan" || resp.Series[0].Completed != 1 {
		t.Errorf("Jan bucket = %+v, want Label=Jan Completed=1", resp.Series[0])
	}
	if resp.Series[5].Label != "Jun" || resp.Series[5].Completed != 1 {
		t.Errorf("Jun bucket = %+v, want Label=Jun Completed=1", resp.Series[5])
	}
}

func TestGetTasksTimespanMetricsInvalid(t *testing.T) {
	r, _ := setupTestRouter(t)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/api/metrics/tasks/timespan/invalid", nil)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("got status %d, want %d", w.Code, http.StatusBadRequest)
	}
}

func TestGetTasksByListTimespanMetricsToday(t *testing.T) {
	r, db := setupTestRouter(t)

	workList := models.List{Name: "Work", Color: "#3B82F6"}
	homeList := models.List{Name: "Home", Color: "#10B981"}
	emptyList := models.List{Name: "Empty", Color: "#F59E0B"}
	db.Create(&workList)
	db.Create(&homeList)
	db.Create(&emptyList)

	now := time.Now()
	todayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	dueToday := todayStart.Add(3 * time.Hour)
	dueYesterday := todayStart.Add(-3 * time.Hour)

	db.Create(&models.Task{Title: "Ship PR", Completed: true, ListID: workList.ID, DueDate: &dueToday})
	db.Create(&models.Task{Title: "Write docs", Completed: false, ListID: workList.ID, DueDate: &dueToday})
	db.Create(&models.Task{Title: "Groceries", Completed: true, ListID: homeList.ID, DueDate: &dueToday})
	db.Create(&models.Task{Title: "Old work task", Completed: true, ListID: workList.ID, DueDate: &dueYesterday})

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/api/metrics/tasks/by-list/today", nil)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("got status %d, want %d; body: %s", w.Code, http.StatusOK, w.Body.String())
	}

	var resp categoryTimespanMetricsResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if resp.Timespan != "today" {
		t.Errorf("timespan = %q, want %q", resp.Timespan, "today")
	}
	if resp.TotalCompleted != 2 || resp.TotalTasks != 3 {
		t.Errorf("totals = (%d/%d), want (2/3)", resp.TotalCompleted, resp.TotalTasks)
	}
	if len(resp.Series) != 3 {
		t.Fatalf("len(series) = %d, want 3 lists", len(resp.Series))
	}

	byLabel := make(map[string]categoryMetricResponse, len(resp.Series))
	for _, pt := range resp.Series {
		byLabel[pt.Label] = pt
	}

	if work := byLabel["Work"]; work.Completed != 1 || work.Incomplete != 1 || work.Total != 2 {
		t.Errorf("Work metric = %+v, want completed=1 incomplete=1 total=2", work)
	}
	if home := byLabel["Home"]; home.Completed != 1 || home.Incomplete != 0 || home.Total != 1 {
		t.Errorf("Home metric = %+v, want completed=1 incomplete=0 total=1", home)
	}
	if empty := byLabel["Empty"]; empty.Completed != 0 || empty.Incomplete != 0 || empty.Total != 0 {
		t.Errorf("Empty metric = %+v, want all zeros", empty)
	}
}

func TestGetTasksByListTimespanMetricsInvalid(t *testing.T) {
	r, _ := setupTestRouter(t)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/api/metrics/tasks/by-list/invalid", nil)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("got status %d, want %d", w.Code, http.StatusBadRequest)
	}
}

func TestGetTasksByTagTimespanMetricsWeek(t *testing.T) {
	r, db := setupTestRouter(t)

	urgentTag := models.Tag{Name: "urgent", Color: "#EF4444"}
	backendTag := models.Tag{Name: "backend", Color: "#6366F1"}
	unusedTag := models.Tag{Name: "unused", Color: "#9CA3AF"}
	db.Create(&urgentTag)
	db.Create(&backendTag)
	db.Create(&unusedTag)

	now := time.Now()
	todayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	offset := (int(todayStart.Weekday()) + 6) % 7
	weekStart := todayStart.AddDate(0, 0, -offset)

	inWeek := weekStart.Add(12 * time.Hour)
	lastWeek := weekStart.AddDate(0, 0, -2)

	db.Create(&models.Task{
		Title:     "Fix API bug",
		Completed: true,
		DueDate:   &inWeek,
		Tags:      []models.Tag{urgentTag, backendTag},
	})

	db.Create(&models.Task{
		Title:     "Add index",
		Completed: false,
		DueDate:   &inWeek,
		Tags:      []models.Tag{backendTag},
	})

	db.Create(&models.Task{
		Title:     "Last week task",
		Completed: true,
		DueDate:   &lastWeek,
		Tags:      []models.Tag{urgentTag},
	})

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/api/metrics/tasks/by-tag/week", nil)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("got status %d, want %d; body: %s", w.Code, http.StatusOK, w.Body.String())
	}

	var resp categoryTimespanMetricsResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if resp.Timespan != "week" {
		t.Errorf("timespan = %q, want %q", resp.Timespan, "week")
	}

	if resp.TotalCompleted != 1 || resp.TotalTasks != 2 {
		t.Errorf("totals = (%d/%d), want (1/2)", resp.TotalCompleted, resp.TotalTasks)
	}
	if len(resp.Series) != 3 {
		t.Fatalf("len(series) = %d, want 3 tags", len(resp.Series))
	}

	byLabel := make(map[string]categoryMetricResponse, len(resp.Series))
	for _, pt := range resp.Series {
		byLabel[pt.Label] = pt
	}

	if urgent := byLabel["urgent"]; urgent.Completed != 1 || urgent.Incomplete != 0 || urgent.Total != 1 {
		t.Errorf("urgent metric = %+v, want completed=1 incomplete=0 total=1", urgent)
	}
	if backend := byLabel["backend"]; backend.Completed != 1 || backend.Incomplete != 1 || backend.Total != 2 {
		t.Errorf("backend metric = %+v, want completed=1 incomplete=1 total=2", backend)
	}
	if unused := byLabel["unused"]; unused.Completed != 0 || unused.Incomplete != 0 || unused.Total != 0 {
		t.Errorf("unused metric = %+v, want all zeros", unused)
	}
}

func TestGetTasksByTagTimespanMetricsInvalid(t *testing.T) {
	t.Setenv("API_TOKEN", "test-token")
	r, _ := setupTestRouter(t)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/api/metrics/tasks/by-tag/invalid", nil)
	req.Header.Set("Authorization", "Bearer test-token")
	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("got status %d, want %d", w.Code, http.StatusBadRequest)
	}
}
