package handlers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jonathanCaamano/inventory-back/internal/models"
	"gorm.io/gorm"
)

type mockContactOptionRepo struct {
	options map[uuid.UUID]*models.ContactOption
}

func newMockContactOptionRepo() *mockContactOptionRepo {
	return &mockContactOptionRepo{options: map[uuid.UUID]*models.ContactOption{}}
}

func (m *mockContactOptionRepo) FindAll() ([]models.ContactOption, error) {
	out := make([]models.ContactOption, 0, len(m.options))
	for _, o := range m.options {
		out = append(out, *o)
	}
	return out, nil
}

func (m *mockContactOptionRepo) FindByID(id uuid.UUID) (*models.ContactOption, error) {
	if o, ok := m.options[id]; ok {
		return o, nil
	}
	return nil, gorm.ErrRecordNotFound
}

func (m *mockContactOptionRepo) Create(option *models.ContactOption) error {
	if option.ID == uuid.Nil {
		option.ID = uuid.New()
	}
	m.options[option.ID] = option
	return nil
}

func (m *mockContactOptionRepo) Update(option *models.ContactOption) error {
	m.options[option.ID] = option
	return nil
}

func (m *mockContactOptionRepo) Delete(id uuid.UUID) error {
	delete(m.options, id)
	return nil
}

func newContactOptionRouter(repo contactOptionRepository) *gin.Engine {
	r := gin.New()
	h := &ContactOptionHandler{contactOptionRepo: repo}
	r.POST("/contact-options", h.Create)
	r.PUT("/contact-options/:id", h.Update)
	return r
}

func TestContactOptionHandler_Create_WithEmailAndPhone(t *testing.T) {
	repo := newMockContactOptionRepo()
	r := newContactOptionRouter(repo)

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/contact-options",
		strings.NewReader(`{"name":"Tienda Centro","email":"tienda@example.com","phone":"+34 600 000 000"}`))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", w.Code, w.Body.String())
	}
	var got models.ContactOption
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.Email != "tienda@example.com" || got.Phone != "+34 600 000 000" {
		t.Errorf("unexpected contact: %+v", got)
	}
}

func TestContactOptionHandler_Create_InvalidEmail(t *testing.T) {
	r := newContactOptionRouter(newMockContactOptionRepo())

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/contact-options",
		strings.NewReader(`{"name":"Tienda","email":"no-es-un-email"}`))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestContactOptionHandler_Update_SetsEmailAndPhone(t *testing.T) {
	repo := newMockContactOptionRepo()
	existing := &models.ContactOption{ID: uuid.New(), Name: "Tienda"}
	repo.options[existing.ID] = existing
	r := newContactOptionRouter(repo)

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPut, "/contact-options/"+existing.ID.String(),
		strings.NewReader(`{"name":"Tienda","email":"a@b.es","phone":"981000000"}`))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
	if existing.Email != "a@b.es" || existing.Phone != "981000000" {
		t.Errorf("fields not updated: %+v", existing)
	}
}
