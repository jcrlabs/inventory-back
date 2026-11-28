package handlers

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jonathanCaamano/inventory-back/internal/models"
	"github.com/jonathanCaamano/inventory-back/internal/repository"
	"gorm.io/gorm"
)

type contactOptionRepository interface {
	FindAll() ([]models.ContactOption, error)
	FindByID(id uuid.UUID) (*models.ContactOption, error)
	Create(option *models.ContactOption) error
	Update(option *models.ContactOption) error
	Delete(id uuid.UUID) error
}

type ContactOptionHandler struct {
	contactOptionRepo contactOptionRepository
}

func NewContactOptionHandler(contactOptionRepo *repository.ContactOptionRepository) *ContactOptionHandler {
	return &ContactOptionHandler{contactOptionRepo: contactOptionRepo}
}

type CreateContactOptionRequest struct {
	Name        string `json:"name" binding:"required,min=1,max=100"`
	Description string `json:"description" binding:"max=500"`
	Email       string `json:"email" binding:"omitempty,email,max=200"`
	Phone       string `json:"phone" binding:"max=50"`
}

func (h *ContactOptionHandler) List(c *gin.Context) {
	options, err := h.contactOptionRepo.FindAll()
	if err != nil {
		slog.Error("list contact options", slog.String("error", err.Error()))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch contacts"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": options, "total": len(options)})
}

func (h *ContactOptionHandler) Get(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid contact ID"})
		return
	}
	option, err := h.contactOptionRepo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "contact not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch contact"})
		return
	}
	c.JSON(http.StatusOK, option)
}

func (h *ContactOptionHandler) Create(c *gin.Context) {
	var req CreateContactOptionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	option := &models.ContactOption{Name: req.Name, Description: req.Description, Email: req.Email, Phone: req.Phone}
	if err := h.contactOptionRepo.Create(option); err != nil {
		c.JSON(http.StatusConflict, gin.H{"error": "contact name already exists"})
		return
	}
	c.JSON(http.StatusCreated, option)
}

func (h *ContactOptionHandler) Update(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid contact ID"})
		return
	}
	option, err := h.contactOptionRepo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "contact not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch contact"})
		return
	}
	var req CreateContactOptionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	option.Name = req.Name
	option.Description = req.Description
	option.Email = req.Email
	option.Phone = req.Phone
	if err := h.contactOptionRepo.Update(option); err != nil {
		slog.Error("update contact option", slog.String("id", id.String()), slog.String("error", err.Error()))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update contact"})
		return
	}
	c.JSON(http.StatusOK, option)
}

func (h *ContactOptionHandler) Delete(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid contact ID"})
		return
	}
	if _, err := h.contactOptionRepo.FindByID(id); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "contact not found"})
			return
		}
	}
	if err := h.contactOptionRepo.Delete(id); err != nil {
		slog.Error("delete contact option", slog.String("id", id.String()), slog.String("error", err.Error()))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete contact"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "contact deleted"})
}
