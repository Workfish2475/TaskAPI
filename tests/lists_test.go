package tests

import (
	"net/http"
	"strings"
	"testing"
	"todoAPI/models"
)

func TestCreateList(t *testing.T) {
	r, db := setupTestRouter(t)

	w := authedPost(r, "/api/lists", `{"name":"Work","description":"Office stuff","color":"#3B82F6"}`)

	if w.Code != http.StatusCreated {
		t.Fatalf("got status %d, want %d; body: %s", w.Code, http.StatusCreated, w.Body.String())
	}

	var got models.List
	decodeJSON(t, w, &got)
	if got.ID == 0 || got.Name != "Work" || got.Description != "Office stuff" || got.Color != "#3B82F6" {
		t.Errorf("unexpected response: %+v", got)
	}

	var saved models.List
	if err := db.First(&saved, got.ID).Error; err != nil {
		t.Fatalf("list was not saved: %v", err)
	}
	if saved != got {
		t.Errorf("saved = %+v, response = %+v", saved, got)
	}
}

func TestCreateListTrimsName(t *testing.T) {
	r, _ := setupTestRouter(t)

	w := authedPost(r, "/api/lists", `{"name":"  Work  "}`)
	if w.Code != http.StatusCreated {
		t.Fatalf("got status %d, want %d", w.Code, http.StatusCreated)
	}

	var got models.List
	decodeJSON(t, w, &got)
	if got.Name != "Work" {
		t.Errorf("name = %q, want %q", got.Name, "Work")
	}
}

func TestCreateListIgnoresClientID(t *testing.T) {
	r, db := setupTestRouter(t)

	w := authedPost(r, "/api/lists", `{"id":99,"name":"Work"}`)
	if w.Code != http.StatusCreated {
		t.Fatalf("got status %d, want %d; body: %s", w.Code, http.StatusCreated, w.Body.String())
	}

	var count int64
	db.Model(&models.List{}).Where("id = ?", 99).Count(&count)
	if count != 0 {
		t.Error("a list with the client-supplied id exists")
	}
}

func TestCreateListValidation(t *testing.T) {
	relaxRateLimit(t)
	r, db := setupTestRouter(t)

	tests := []struct {
		name string
		body string
	}{
		{"bad JSON", `not json`},
		{"missing name", `{"description":"no name"}`},
		{"blank name", `{"name":"  "}`},
		{"name too long", `{"name":"` + strings.Repeat("a", 201) + `"}`},
		{"description too long", `{"name":"Work","description":"` + strings.Repeat("a", 5001) + `"}`},
		{"color not hex", `{"name":"Work","color":"blue"}`},
		{"wrong type", `{"name":["Work"]}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := authedPost(r, "/api/lists", tt.body)
			if w.Code != http.StatusBadRequest {
				t.Errorf("got status %d, want %d; body: %s", w.Code, http.StatusBadRequest, w.Body.String())
			}
		})
	}

	var count int64
	db.Model(&models.List{}).Count(&count)
	if count != 0 {
		t.Errorf("invalid requests created %d lists, want 0", count)
	}
}

func TestGetLists(t *testing.T) {
	r, db := setupTestRouter(t)
	mustCreate(t, db, &models.List{Name: "Work"})
	mustCreate(t, db, &models.List{Name: "Home"})

	w := authedGet(r, "/api/lists")
	if w.Code != http.StatusOK {
		t.Fatalf("got status %d, want %d", w.Code, http.StatusOK)
	}

	var got []models.List
	decodeJSON(t, w, &got)
	if len(got) != 2 {
		t.Errorf("got %d lists, want 2: %+v", len(got), got)
	}
}

func TestGetList(t *testing.T) {
	r, db := setupTestRouter(t)
	mustCreate(t, db, &models.List{Name: "Work", Color: "#3B82F6"})

	w := authedGet(r, "/api/lists/1")
	if w.Code != http.StatusOK {
		t.Fatalf("got status %d, want %d", w.Code, http.StatusOK)
	}

	var got models.List
	decodeJSON(t, w, &got)
	if got.Name != "Work" || got.Color != "#3B82F6" {
		t.Errorf("unexpected response: %+v", got)
	}
}

func TestGetListNotFound(t *testing.T) {
	r, _ := setupTestRouter(t)

	w := authedGet(r, "/api/lists/999")

	if w.Code != http.StatusNotFound {
		t.Errorf("got status %d, want %d", w.Code, http.StatusNotFound)
	}
}

func TestUpdateList(t *testing.T) {
	r, db := setupTestRouter(t)
	mustCreate(t, db, &models.List{Name: "Work", Description: "Office", Color: "#3B82F6"})

	w := authedPost(r, "/api/lists/1", `{"name":"Job"}`)
	if w.Code != http.StatusOK {
		t.Fatalf("got status %d, want %d; body: %s", w.Code, http.StatusOK, w.Body.String())
	}

	var saved models.List
	if err := db.First(&saved, 1).Error; err != nil {
		t.Fatal(err)
	}
	if saved.Name != "Job" {
		t.Errorf("name = %q, want %q", saved.Name, "Job")
	}
	if saved.Description != "Office" || saved.Color != "#3B82F6" {
		t.Errorf("omitted fields changed: %+v", saved)
	}

	w = authedPost(r, "/api/lists/1", `{"color":"#10B981","description":""}`)
	if w.Code != http.StatusOK {
		t.Fatalf("got status %d, want %d; body: %s", w.Code, http.StatusOK, w.Body.String())
	}
	if err := db.First(&saved, 1).Error; err != nil {
		t.Fatal(err)
	}
	if saved.Color != "#10B981" || saved.Description != "" || saved.Name != "Job" {
		t.Errorf("unexpected list after second update: %+v", saved)
	}
}

func TestUpdateListNotFound(t *testing.T) {
	r, _ := setupTestRouter(t)

	w := authedPost(r, "/api/lists/999", `{"name":"x"}`)

	if w.Code != http.StatusNotFound {
		t.Errorf("got status %d, want %d", w.Code, http.StatusNotFound)
	}
}

func TestUpdateListValidation(t *testing.T) {
	relaxRateLimit(t)
	r, db := setupTestRouter(t)
	mustCreate(t, db, &models.List{Name: "Work", Color: "#3B82F6"})

	for _, body := range []string{
		`not json`,
		`{"name":""}`,
		`{"name":"   "}`,
		`{"color":"blue"}`,
		`{"description":"` + strings.Repeat("a", 5001) + `"}`,
	} {
		w := authedPost(r, "/api/lists/1", body)
		if w.Code != http.StatusBadRequest {
			t.Errorf("%.40s: got status %d, want %d", body, w.Code, http.StatusBadRequest)
		}
	}

	var saved models.List
	if err := db.First(&saved, 1).Error; err != nil {
		t.Fatal(err)
	}
	if saved.Name != "Work" || saved.Color != "#3B82F6" {
		t.Errorf("rejected updates changed the list: %+v", saved)
	}
}

func TestDeleteList(t *testing.T) {
	r, db := setupTestRouter(t)
	mustCreate(t, db, &models.List{Name: "Work"})

	w := authedDelete(r, "/api/lists/1")
	if w.Code != http.StatusOK {
		t.Fatalf("got status %d, want %d; body: %s", w.Code, http.StatusOK, w.Body.String())
	}

	var saved models.List
	if err := db.First(&saved, 1).Error; err == nil {
		t.Error("list should have been deleted")
	}
}

func TestDeleteListNotFound(t *testing.T) {
	r, _ := setupTestRouter(t)

	w := authedDelete(r, "/api/lists/999")

	if w.Code != http.StatusNotFound {
		t.Errorf("got status %d, want %d", w.Code, http.StatusNotFound)
	}
}

func TestDeleteListWithIncludeTasksDeletesItsTasks(t *testing.T) {
	r, db := setupTestRouter(t)

	doomed := models.List{Name: "Doomed"}
	other := models.List{Name: "Other"}
	mustCreate(t, db, &doomed)
	mustCreate(t, db, &other)

	tag := models.Tag{Name: "urgent"}
	mustCreate(t, db, &tag)

	inList1 := models.Task{Title: "in list 1", ListID: doomed.ID, Tags: []models.Tag{tag}}
	inList2 := models.Task{Title: "in list 2", ListID: doomed.ID}
	elsewhere := models.Task{Title: "elsewhere", ListID: other.ID, Tags: []models.Tag{tag}}
	mustCreate(t, db, &inList1)
	mustCreate(t, db, &inList2)
	mustCreate(t, db, &elsewhere)

	w := authedDelete(r, "/api/lists/1?include_tasks=true")
	if w.Code != http.StatusOK {
		t.Fatalf("got status %d, want %d; body: %s", w.Code, http.StatusOK, w.Body.String())
	}

	var lists int64
	db.Model(&models.List{}).Where("id = ?", doomed.ID).Count(&lists)
	if lists != 0 {
		t.Error("list should have been deleted")
	}

	var tasksInList int64
	db.Model(&models.Task{}).Where("list_id = ?", doomed.ID).Count(&tasksInList)
	if tasksInList != 0 {
		t.Errorf("%d tasks from the deleted list remain, want 0", tasksInList)
	}

	var remaining []models.Task
	if err := db.Find(&remaining).Error; err != nil {
		t.Fatal(err)
	}
	if len(remaining) != 1 || remaining[0].Title != "elsewhere" {
		t.Errorf("tasks from other lists should survive, got %+v", remaining)
	}

	var joinRows int64
	db.Table("task_tags").Where("task_id IN ?", []uint{inList1.ID, inList2.ID}).Count(&joinRows)
	if joinRows != 0 {
		t.Errorf("found %d task_tags rows for deleted tasks, want 0", joinRows)
	}
	db.Table("task_tags").Where("task_id = ?", elsewhere.ID).Count(&joinRows)
	if joinRows != 1 {
		t.Errorf("found %d task_tags rows for the surviving task, want 1", joinRows)
	}
}

func TestDeleteListWithoutIncludeTasksKeepsAndDetachesTasks(t *testing.T) {
	r, db := setupTestRouter(t)

	list := models.List{Name: "Work"}
	mustCreate(t, db, &list)
	task := models.Task{Title: "keep me", ListID: list.ID}
	mustCreate(t, db, &task)

	w := authedDelete(r, "/api/lists/1")
	if w.Code != http.StatusOK {
		t.Fatalf("got status %d, want %d; body: %s", w.Code, http.StatusOK, w.Body.String())
	}

	var saved models.Task
	if err := db.First(&saved, task.ID).Error; err != nil {
		t.Fatalf("task should survive deleting its list: %v", err)
	}
	if saved.ListID != 0 {
		t.Errorf("list_id = %d, want 0 so the task doesn't point at a deleted list", saved.ListID)
	}
}

func TestDeleteListIncludeTasksOnlyHonorsTrue(t *testing.T) {
	r, db := setupTestRouter(t)

	for i, query := range []string{"?include_tasks=false", "?include_tasks=1", "?include_tasks=nonsense"} {
		list := models.List{Name: "Work"}
		mustCreate(t, db, &list)
		task := models.Task{Title: "keep me", ListID: list.ID}
		mustCreate(t, db, &task)

		w := authedDelete(r, "/api/lists/"+itoa(list.ID)+query)
		if w.Code != http.StatusOK {
			t.Fatalf("case %d: got status %d, want %d", i, w.Code, http.StatusOK)
		}

		var count int64
		db.Model(&models.Task{}).Where("id = ?", task.ID).Count(&count)
		if count != 1 {
			t.Errorf("%s: task was deleted, only include_tasks=true should do that", query)
		}
	}
}
