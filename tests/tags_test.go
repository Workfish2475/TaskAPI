package tests

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"todoAPI/models"
	"todoAPI/routes"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func setupTestRouter(t *testing.T) (*gin.Engine, *gorm.DB) {
	gin.SetMode(gin.TestMode)

	t.Setenv("API_TOKEN", "test-token")
	db, err := gorm.Open(sqlite.Open(filepath.Join(t.TempDir(), "test.db")), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	db.AutoMigrate(&models.List{}, &models.Tag{}, &models.Task{})

	r := gin.New()
	routes.RegisterRoutes(r, db)
	return r, db
}

func authedGet(r http.Handler, url string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", url, nil)
	req.Header.Set("Authorization", "Bearer test-token")
	r.ServeHTTP(w, req)
	return w
}

func TestGetTag(t *testing.T) {
	r, db := setupTestRouter(t)
	db.Create(&models.Tag{Name: "errands"})

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/api/tags/1", nil)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("got status %d, want %d", w.Code, http.StatusOK)
	}
}

func TestGetTagNotFound(t *testing.T) {
	r, _ := setupTestRouter(t)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/api/tags/999", nil)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("got status %d, want %d", w.Code, http.StatusNotFound)
	}
}

func TestCreateTag(t *testing.T) {
	r, db := setupTestRouter(t)

	body := bytes.NewBufferString(`{"name":"errands","color":"#FF8800"}`)
	req, _ := http.NewRequest("POST", "/api/tags", body)
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Fatalf("got status %d, want %d", w.Code, http.StatusCreated)
	}

	var got models.Tag
	json.Unmarshal(w.Body.Bytes(), &got)
	if got.Name != "errands" || got.ID == 0 {
		t.Errorf("unexpected response: %+v", got)
	}

	var saved models.Tag
	if err := db.First(&saved, got.ID).Error; err != nil {
		t.Errorf("tag was not saved: %v", err)
	}
}

func TestCreateTagBadJSON(t *testing.T) {
	r, _ := setupTestRouter(t)

	req, _ := http.NewRequest("POST", "/api/tags", bytes.NewBufferString(`not json`))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("got status %d, want %d", w.Code, http.StatusBadRequest)
	}
}

func TestUpdateTag(t *testing.T) {
	r, db := setupTestRouter(t)
	db.Create(&models.Tag{Name: "errands", Color: "#FF8800"})

	body := bytes.NewBufferString(`{"name":"chores"}`)
	req, _ := http.NewRequest("PATCH", "/api/tags/1", body)
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("got status %d, want %d", w.Code, http.StatusOK)
	}

	var saved models.Tag
	db.First(&saved, 1)
	if saved.Name != "chores" {
		t.Errorf("name = %q, want %q", saved.Name, "chores")
	}
	if saved.Color != "#FF8800" {
		t.Errorf("color = %q, want it unchanged", saved.Color)
	}
}

func TestUpdateTagNotFound(t *testing.T) {
	r, _ := setupTestRouter(t)

	body := bytes.NewBufferString(`{"name":"chores"}`)
	req, _ := http.NewRequest("PATCH", "/api/tags/999", body)
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("got status %d, want %d", w.Code, http.StatusNotFound)
	}
}

func TestUpdateTagBadJSON(t *testing.T) {
	r, db := setupTestRouter(t)
	db.Create(&models.Tag{Name: "errands"})

	req, _ := http.NewRequest("PATCH", "/api/tags/1", bytes.NewBufferString(`not json`))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("got status %d, want %d", w.Code, http.StatusBadRequest)
	}
}
