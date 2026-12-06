package tests

import (
	"net/http"
	"strings"
	"testing"
	"todoAPI/models"
)

func TestCreateTagValidation(t *testing.T) {
	relaxRateLimit(t)
	r, db := setupTestRouter(t)

	tests := []struct {
		name string
		body string
	}{
		{"missing name", `{"color":"#FF8800"}`},
		{"blank name", `{"name":"   "}`},
		{"name too long", `{"name":"` + strings.Repeat("a", 201) + `"}`},
		{"color not hex", `{"name":"errands","color":"orange"}`},
		{"color missing hash", `{"name":"errands","color":"FF8800"}`},
		{"color wrong length", `{"name":"errands","color":"#FF88"}`},
		{"wrong type", `{"name":123}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := authedPost(r, "/api/tags", tt.body)
			if w.Code != http.StatusBadRequest {
				t.Errorf("got status %d, want %d; body: %s", w.Code, http.StatusBadRequest, w.Body.String())
			}
		})
	}

	var count int64
	db.Model(&models.Tag{}).Count(&count)
	if count != 0 {
		t.Errorf("invalid requests created %d tags, want 0", count)
	}
}

func TestCreateTagAcceptsValidColors(t *testing.T) {
	relaxRateLimit(t)
	r, _ := setupTestRouter(t)

	for i, color := range []string{"", "#fff", "#FF8800", "#FF8800CC"} {
		body := `{"name":"tag` + string(rune('a'+i)) + `","color":"` + color + `"}`
		w := authedPost(r, "/api/tags", body)
		if w.Code != http.StatusCreated {
			t.Errorf("color %q: got status %d, want %d; body: %s", color, w.Code, http.StatusCreated, w.Body.String())
		}
	}
}

func TestCreateTagIgnoresClientID(t *testing.T) {
	r, db := setupTestRouter(t)

	w := authedPost(r, "/api/tags", `{"id":42,"name":"errands"}`)
	if w.Code != http.StatusCreated {
		t.Fatalf("got status %d, want %d; body: %s", w.Code, http.StatusCreated, w.Body.String())
	}

	var got models.Tag
	decodeJSON(t, w, &got)
	if got.ID == 42 {
		t.Errorf("client-supplied id was honored: %+v", got)
	}

	var count int64
	db.Model(&models.Tag{}).Where("id = ?", 42).Count(&count)
	if count != 0 {
		t.Errorf("a tag with the client-supplied id exists")
	}
}

func TestCreateTagDuplicateNameConflicts(t *testing.T) {
	r, db := setupTestRouter(t)
	mustCreate(t, db, &models.Tag{Name: "errands"})

	w := authedPost(r, "/api/tags", `{"name":"errands"}`)

	if w.Code != http.StatusConflict {
		t.Errorf("got status %d, want %d; body: %s", w.Code, http.StatusConflict, w.Body.String())
	}
}

func TestUpdateTagDuplicateNameConflicts(t *testing.T) {
	r, db := setupTestRouter(t)
	mustCreate(t, db, &models.Tag{Name: "errands"})
	mustCreate(t, db, &models.Tag{Name: "chores"})

	w := authedPatch(r, "/api/tags/2", `{"name":"errands"}`)

	if w.Code != http.StatusConflict {
		t.Errorf("got status %d, want %d; body: %s", w.Code, http.StatusConflict, w.Body.String())
	}
}

func TestUpdateTagValidation(t *testing.T) {
	relaxRateLimit(t)
	r, db := setupTestRouter(t)
	mustCreate(t, db, &models.Tag{Name: "errands", Color: "#FF8800"})

	for _, body := range []string{
		`{"name":""}`,
		`{"name":"   "}`,
		`{"color":"not-a-color"}`,
	} {
		w := authedPatch(r, "/api/tags/1", body)
		if w.Code != http.StatusBadRequest {
			t.Errorf("%s: got status %d, want %d", body, w.Code, http.StatusBadRequest)
		}
	}

	var saved models.Tag
	if err := db.First(&saved, 1).Error; err != nil {
		t.Fatal(err)
	}
	if saved.Name != "errands" || saved.Color != "#FF8800" {
		t.Errorf("rejected updates changed the tag: %+v", saved)
	}
}

func TestDeleteTagRemovesTaskAssociations(t *testing.T) {
	r, db := setupTestRouter(t)

	keep := models.Tag{Name: "keep"}
	drop := models.Tag{Name: "drop"}
	mustCreate(t, db, &keep)
	mustCreate(t, db, &drop)
	task := models.Task{Title: "tagged", Tags: []models.Tag{keep, drop}}
	mustCreate(t, db, &task)

	w := authedDelete(r, "/api/tags/2")
	if w.Code != http.StatusOK {
		t.Fatalf("got status %d, want %d; body: %s", w.Code, http.StatusOK, w.Body.String())
	}

	var joinRows int64
	db.Table("task_tags").Where("tag_id = ?", drop.ID).Count(&joinRows)
	if joinRows != 0 {
		t.Errorf("found %d task_tags rows for the deleted tag, want 0", joinRows)
	}
	db.Table("task_tags").Where("tag_id = ?", keep.ID).Count(&joinRows)
	if joinRows != 1 {
		t.Errorf("found %d task_tags rows for the surviving tag, want 1", joinRows)
	}
}
