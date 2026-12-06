package tests

import (
	"net/http"
	"strings"
	"testing"
	"time"
	"todoAPI/models"
)

func TestCreateTask(t *testing.T) {
	r, db := setupTestRouter(t)

	list := models.List{Name: "Work"}
	urgent := models.Tag{Name: "urgent"}
	backend := models.Tag{Name: "backend"}
	mustCreate(t, db, &list)
	mustCreate(t, db, &urgent)
	mustCreate(t, db, &backend)

	body := `{
		"title": "Ship PR",
		"description": "Before Friday",
		"priority": 2,
		"color": "#EF4444",
		"completed": false,
		"list_id": 1,
		"tags": [{"id": 1}, {"id": 2}],
		"start_date": "2026-11-24T09:00:00Z",
		"due_date": "2026-11-25T17:00:00Z"
	}`
	w := authedPost(r, "/api/tasks", body)

	if w.Code != http.StatusCreated {
		t.Fatalf("got status %d, want %d; body: %s", w.Code, http.StatusCreated, w.Body.String())
	}

	var got models.Task
	decodeJSON(t, w, &got)
	if got.ID == 0 || got.Title != "Ship PR" || got.Priority != 2 || got.ListID != list.ID {
		t.Errorf("unexpected response: %+v", got)
	}
	if len(got.Tags) != 2 {
		t.Errorf("response has %d tags, want 2: %+v", len(got.Tags), got.Tags)
	}

	var saved models.Task
	if err := db.Preload("Tags").First(&saved, got.ID).Error; err != nil {
		t.Fatalf("task was not saved: %v", err)
	}
	if saved.Description != "Before Friday" || saved.Color != "#EF4444" {
		t.Errorf("saved task = %+v", saved)
	}
	if len(saved.Tags) != 2 {
		t.Errorf("saved task has %d tags, want 2", len(saved.Tags))
	}
	wantDue := time.Date(2026, 11, 25, 17, 0, 0, 0, time.UTC)
	if saved.DueDate == nil || !saved.DueDate.Equal(wantDue) {
		t.Errorf("due_date = %v, want %v", saved.DueDate, wantDue)
	}
}

func TestCreateTaskMinimal(t *testing.T) {
	r, _ := setupTestRouter(t)

	w := authedPost(r, "/api/tasks", `{"title":"Just a title"}`)

	if w.Code != http.StatusCreated {
		t.Errorf("got status %d, want %d; body: %s", w.Code, http.StatusCreated, w.Body.String())
	}
}

func TestCreateTaskValidation(t *testing.T) {
	relaxRateLimit(t)
	r, db := setupTestRouter(t)
	mustCreate(t, db, &models.List{Name: "Work"})
	mustCreate(t, db, &models.Tag{Name: "urgent"})

	tests := []struct {
		name string
		body string
	}{
		{"bad JSON", `not json`},
		{"missing title", `{"description":"no title"}`},
		{"blank title", `{"title":"   "}`},
		{"title too long", `{"title":"` + strings.Repeat("a", 201) + `"}`},
		{"description too long", `{"title":"x","description":"` + strings.Repeat("a", 5001) + `"}`},
		{"color not hex", `{"title":"x","color":"red"}`},
		{"unknown list", `{"title":"x","list_id":999}`},
		{"unknown tag", `{"title":"x","tags":[{"id":999}]}`},
		{"one unknown tag among valid", `{"title":"x","tags":[{"id":1},{"id":999}]}`},
		{"tag without id", `{"title":"x","tags":[{"name":"sneaky"}]}`},
		{"bad date", `{"title":"x","due_date":"tomorrow"}`},
		{"wrong type", `{"title":"x","priority":"high"}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := authedPost(r, "/api/tasks", tt.body)
			if w.Code != http.StatusBadRequest {
				t.Errorf("got status %d, want %d; body: %s", w.Code, http.StatusBadRequest, w.Body.String())
			}
		})
	}

	var tasks, tags int64
	db.Model(&models.Task{}).Count(&tasks)
	db.Model(&models.Tag{}).Count(&tags)
	if tasks != 0 {
		t.Errorf("invalid requests created %d tasks, want 0", tasks)
	}
	if tags != 1 {
		t.Errorf("tag count = %d, want 1; invalid requests must not create tags", tags)
	}
}

// createTask must only read the fields it declares. Clients must not be able
// to pick a primary key or create/modify other records via nested objects.
func TestCreateTaskIgnoresMassAssignedFields(t *testing.T) {
	r, db := setupTestRouter(t)
	mustCreate(t, db, &models.Tag{Name: "existing", Color: "#111111"})

	body := `{
		"id": 42,
		"title": "sneaky",
		"list": {"id": 77, "name": "Injected list"},
		"tags": [{"id": 1, "name": "renamed", "color": "#000000"}]
	}`
	w := authedPost(r, "/api/tasks", body)

	if w.Code != http.StatusCreated {
		t.Fatalf("got status %d, want %d; body: %s", w.Code, http.StatusCreated, w.Body.String())
	}

	var got models.Task
	decodeJSON(t, w, &got)
	if got.ID == 42 {
		t.Error("client-supplied task id was honored")
	}

	var tasksWithID int64
	db.Model(&models.Task{}).Where("id = ?", 42).Count(&tasksWithID)
	if tasksWithID != 0 {
		t.Error("a task with the client-supplied id exists")
	}

	var lists int64
	db.Model(&models.List{}).Count(&lists)
	if lists != 0 {
		t.Errorf("nested list object created %d lists, want 0", lists)
	}

	var tag models.Tag
	if err := db.First(&tag, 1).Error; err != nil {
		t.Fatal(err)
	}
	if tag.Name != "existing" || tag.Color != "#111111" {
		t.Errorf("nested tag fields overwrote the existing tag: %+v", tag)
	}

	var tags int64
	db.Model(&models.Tag{}).Count(&tags)
	if tags != 1 {
		t.Errorf("tag count = %d, want 1", tags)
	}
}

func TestCreateTaskDuplicateTagRefsAreDeduplicated(t *testing.T) {
	r, db := setupTestRouter(t)
	mustCreate(t, db, &models.Tag{Name: "urgent"})

	w := authedPost(r, "/api/tasks", `{"title":"x","tags":[{"id":1},{"id":1}]}`)
	if w.Code != http.StatusCreated {
		t.Fatalf("got status %d, want %d; body: %s", w.Code, http.StatusCreated, w.Body.String())
	}

	var joinRows int64
	db.Table("task_tags").Count(&joinRows)
	if joinRows != 1 {
		t.Errorf("found %d task_tags rows, want 1", joinRows)
	}
}

func TestGetTask(t *testing.T) {
	r, db := setupTestRouter(t)

	list := models.List{Name: "Work"}
	tag := models.Tag{Name: "urgent"}
	mustCreate(t, db, &list)
	mustCreate(t, db, &tag)
	mustCreate(t, db, &models.Task{Title: "Ship PR", ListID: list.ID, Tags: []models.Tag{tag}})

	w := authedGet(r, "/api/tasks/1")
	if w.Code != http.StatusOK {
		t.Fatalf("got status %d, want %d; body: %s", w.Code, http.StatusOK, w.Body.String())
	}

	var got models.Task
	decodeJSON(t, w, &got)
	if got.Title != "Ship PR" || got.List.Name != "Work" || len(got.Tags) != 1 || got.Tags[0].Name != "urgent" {
		t.Errorf("unexpected response: %+v", got)
	}
}

func TestGetTaskNotFound(t *testing.T) {
	r, _ := setupTestRouter(t)

	w := authedGet(r, "/api/tasks/999")

	if w.Code != http.StatusNotFound {
		t.Errorf("got status %d, want %d", w.Code, http.StatusNotFound)
	}
}

func TestUpdateTask(t *testing.T) {
	r, db := setupTestRouter(t)

	list := models.List{Name: "Work"}
	mustCreate(t, db, &list)
	due := time.Date(2026, 11, 25, 17, 0, 0, 0, time.UTC)
	mustCreate(t, db, &models.Task{Title: "Old title", Description: "Keep me", ListID: list.ID, DueDate: &due})

	w := authedPost(r, "/api/tasks/1", `{"title":"New title","completed":true}`)
	if w.Code != http.StatusOK {
		t.Fatalf("got status %d, want %d; body: %s", w.Code, http.StatusOK, w.Body.String())
	}

	var saved models.Task
	if err := db.First(&saved, 1).Error; err != nil {
		t.Fatal(err)
	}
	if saved.Title != "New title" || !saved.Completed {
		t.Errorf("update not applied: %+v", saved)
	}
	if saved.Description != "Keep me" || saved.ListID != list.ID {
		t.Errorf("omitted fields changed: %+v", saved)
	}
	if saved.DueDate == nil || !saved.DueDate.Equal(due) {
		t.Errorf("due_date = %v, want %v", saved.DueDate, due)
	}

	w = authedPost(r, "/api/tasks/1", `{"due_date":"2026-12-01T08:00:00Z","list_id":0}`)
	if w.Code != http.StatusOK {
		t.Fatalf("got status %d, want %d; body: %s", w.Code, http.StatusOK, w.Body.String())
	}
	if err := db.First(&saved, 1).Error; err != nil {
		t.Fatal(err)
	}
	wantDue := time.Date(2026, 12, 1, 8, 0, 0, 0, time.UTC)
	if saved.DueDate == nil || !saved.DueDate.Equal(wantDue) {
		t.Errorf("due_date = %v, want %v", saved.DueDate, wantDue)
	}
	if saved.ListID != 0 {
		t.Errorf("list_id = %d, want 0 after detaching", saved.ListID)
	}
}

func TestUpdateTaskKeepsTags(t *testing.T) {
	r, db := setupTestRouter(t)

	tag := models.Tag{Name: "urgent"}
	mustCreate(t, db, &tag)
	mustCreate(t, db, &models.Task{Title: "tagged", Tags: []models.Tag{tag}})

	w := authedPost(r, "/api/tasks/1", `{"title":"renamed"}`)
	if w.Code != http.StatusOK {
		t.Fatalf("got status %d, want %d; body: %s", w.Code, http.StatusOK, w.Body.String())
	}

	var joinRows int64
	db.Table("task_tags").Where("task_id = ?", 1).Count(&joinRows)
	if joinRows != 1 {
		t.Errorf("found %d task_tags rows, want 1; updating a task must not drop its tags", joinRows)
	}
}

func TestUpdateTaskNotFound(t *testing.T) {
	r, _ := setupTestRouter(t)

	w := authedPost(r, "/api/tasks/999", `{"title":"x"}`)

	if w.Code != http.StatusNotFound {
		t.Errorf("got status %d, want %d", w.Code, http.StatusNotFound)
	}
}

func TestUpdateTaskValidation(t *testing.T) {
	relaxRateLimit(t)
	r, db := setupTestRouter(t)
	mustCreate(t, db, &models.Task{Title: "Original", Description: "Original description"})

	for _, body := range []string{
		`not json`,
		`{"title":""}`,
		`{"title":"   "}`,
		`{"title":"` + strings.Repeat("a", 201) + `"}`,
		`{"description":"` + strings.Repeat("a", 5001) + `"}`,
		`{"list_id":999}`,
		`{"due_date":"tomorrow"}`,
		`{"completed":"yes"}`,
	} {
		w := authedPost(r, "/api/tasks/1", body)
		if w.Code != http.StatusBadRequest {
			t.Errorf("%.40s: got status %d, want %d", body, w.Code, http.StatusBadRequest)
		}
	}

	var saved models.Task
	if err := db.First(&saved, 1).Error; err != nil {
		t.Fatal(err)
	}
	if saved.Title != "Original" || saved.Description != "Original description" || saved.Completed {
		t.Errorf("rejected updates changed the task: %+v", saved)
	}
}

func TestDeleteTask(t *testing.T) {
	r, db := setupTestRouter(t)

	tag := models.Tag{Name: "urgent"}
	mustCreate(t, db, &tag)
	mustCreate(t, db, &models.Task{Title: "doomed", Tags: []models.Tag{tag}})
	mustCreate(t, db, &models.Task{Title: "survivor", Tags: []models.Tag{tag}})

	w := authedDelete(r, "/api/tasks/1")
	if w.Code != http.StatusOK {
		t.Fatalf("got status %d, want %d; body: %s", w.Code, http.StatusOK, w.Body.String())
	}

	var tasks []models.Task
	if err := db.Find(&tasks).Error; err != nil {
		t.Fatal(err)
	}
	if len(tasks) != 1 || tasks[0].Title != "survivor" {
		t.Errorf("remaining tasks = %+v, want only the survivor", tasks)
	}

	var joinRows int64
	db.Table("task_tags").Where("task_id = ?", 1).Count(&joinRows)
	if joinRows != 0 {
		t.Errorf("found %d task_tags rows for the deleted task, want 0", joinRows)
	}
	db.Table("task_tags").Where("task_id = ?", 2).Count(&joinRows)
	if joinRows != 1 {
		t.Errorf("found %d task_tags rows for the surviving task, want 1", joinRows)
	}
}

func TestDeleteTaskNotFound(t *testing.T) {
	r, _ := setupTestRouter(t)

	w := authedDelete(r, "/api/tasks/999")

	if w.Code != http.StatusNotFound {
		t.Errorf("got status %d, want %d", w.Code, http.StatusNotFound)
	}
}
