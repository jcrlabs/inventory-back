package repository

import (
	"github.com/google/uuid"
	"github.com/jonathanCaamano/inventory-back/internal/models"
	"gorm.io/gorm"
)

type ContactOptionRepository struct {
	db *gorm.DB
}

func NewContactOptionRepository(db *gorm.DB) *ContactOptionRepository {
	return &ContactOptionRepository{db: db}
}

func (r *ContactOptionRepository) FindAll() ([]models.ContactOption, error) {
	var options []models.ContactOption
	if err := r.db.Order("name ASC").Find(&options).Error; err != nil {
		return nil, err
	}
	return options, nil
}

func (r *ContactOptionRepository) FindByID(id uuid.UUID) (*models.ContactOption, error) {
	var option models.ContactOption
	if err := r.db.First(&option, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &option, nil
}

func (r *ContactOptionRepository) Create(option *models.ContactOption) error {
	return r.db.Create(option).Error
}

func (r *ContactOptionRepository) Update(option *models.ContactOption) error {
	return r.db.Save(option).Error
}

func (r *ContactOptionRepository) Delete(id uuid.UUID) error {
	return r.db.Delete(&models.ContactOption{}, "id = ?", id).Error
}
