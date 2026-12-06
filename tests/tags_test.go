package tests

import (
	"bytes"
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
	return setupTestRouterWithToken(t, "test-token")
}

// setupTestRouterWithToken builds a router configured the way main does. An
// empty token leaves API_TOKEN unset.
func setupTestRouterWithToken(t *testing.T, token string) (*gin.Engine, *gorm.DB) {
	gin.SetMode(gin.TestMode)

	t.Setenv("API_TOKEN", token)
	db, err := gorm.Open(sqlite.Open(filepath.Join(t.TempDir(), "test.db")), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&models.List{}, &models.Tag{}, &models.Task{}); err != nil {
		t.Fatal(err)
	}

	r := gin.New()
	if err := routes.ConfigureClientIP(r); err != nil {
		t.Fatal(err)
	}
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

func authedPost(r http.Handler, path, body string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", path, bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer test-token")
	r.ServeHTTP(w, req)
	return w
}

func authedPatch(r http.Handler, path, body string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("PATCH", path, bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer test-token")
	r.ServeHTTP(w, req)
	return w
}

func authedDelete(r http.Handler, path string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("DELETE", path, nil)
	req.Header.Set("Authorization", "Bearer test-token")
	r.ServeHTTP(w, req)
	return w
}

func TestGetTag(t *testing.T) {
	r, db := setupTestRouter(t)
	mustCreate(t, db, &models.Tag{Name: "errands"})

	w := authedGet(r, "/api/tags/1")

	if w.Code != http.StatusOK {
		t.Errorf("got status %d, want %d", w.Code, http.StatusOK)
	}
}

func TestGetTagNotFound(t *testing.T) {
	r, _ := setupTestRouter(t)

	w := authedGet(r, "/api/tags/999")

	if w.Code != http.StatusNotFound {
		t.Errorf("got status %d, want %d", w.Code, http.StatusNotFound)
	}
}

func TestCreateTag(t *testing.T) {
	r, db := setupTestRouter(t)

	w := authedPost(r, "/api/tags", `{"name":"errands","color":"#FF8800"}`)

	if w.Code != http.StatusCreated {
		t.Fatalf("got status %d, want %d", w.Code, http.StatusCreated)
	}

	var got models.Tag
	decodeJSON(t, w, &got)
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

	w := authedPost(r, "/api/tags", `not json`)

	if w.Code != http.StatusBadRequest {
		t.Errorf("got status %d, want %d", w.Code, http.StatusBadRequest)
	}
}

func TestUpdateTag(t *testing.T) {
	r, db := setupTestRouter(t)
	mustCreate(t, db, &models.Tag{Name: "errands", Color: "#FF8800"})

	w := authedPatch(r, "/api/tags/1", `{"name":"chores"}`)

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

	w := authedPatch(r, "/api/tags/999", `{"name":"chores"}`)

	if w.Code != http.StatusNotFound {
		t.Errorf("got status %d, want %d", w.Code, http.StatusNotFound)
	}
}

func TestUpdateTagBadJSON(t *testing.T) {
	r, db := setupTestRouter(t)
	mustCreate(t, db, &models.Tag{Name: "errands"})

	w := authedPatch(r, "/api/tags/1", `not json`)

	if w.Code != http.StatusBadRequest {
		t.Errorf("got status %d, want %d", w.Code, http.StatusBadRequest)
	}
}

func TestDeleteTag(t *testing.T) {
	r, db := setupTestRouter(t)
	mustCreate(t, db, &models.Tag{Name: "errands"})

	w := authedDelete(r, "/api/tags/1")

	if w.Code != http.StatusOK {
		t.Fatalf("got status %d, want %d", w.Code, http.StatusOK)
	}

	var saved models.Tag
	if err := db.First(&saved, 1).Error; err == nil {
		t.Errorf("tag should have been deleted")
	}
}

func TestDeleteTagNotFound(t *testing.T) {
	r, _ := setupTestRouter(t)

	w := authedDelete(r, "/api/tags/999")

	if w.Code != http.StatusNotFound {
		t.Errorf("got status %d, want %d", w.Code, http.StatusNotFound)
	}
}
