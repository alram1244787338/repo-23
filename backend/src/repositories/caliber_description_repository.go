package repositories

import (
	"gorm.io/gorm"
	"tax-review/models"
)

type CaliberDescriptionRepository struct {
	db *gorm.DB
}

func NewCaliberDescriptionRepository(db *gorm.DB) *CaliberDescriptionRepository {
	return &CaliberDescriptionRepository{db: db}
}

func (r *CaliberDescriptionRepository) GetAll(limit, offset int) ([]models.CaliberDescription, error) {
	var calibers []models.CaliberDescription
	err := r.db.Limit(limit).Offset(offset).Find(&calibers).Error
	return calibers, err
}

func (r *CaliberDescriptionRepository) GetByID(id uint) (*models.CaliberDescription, error) {
	var caliber models.CaliberDescription
	err := r.db.First(&caliber, id).Error
	return &caliber, err
}

func (r *CaliberDescriptionRepository) Create(caliber *models.CaliberDescription) error {
	return r.db.Create(caliber).Error
}

func (r *CaliberDescriptionRepository) Update(caliber *models.CaliberDescription) error {
	return r.db.Save(caliber).Error
}

func (r *CaliberDescriptionRepository) Delete(id uint) error {
	return r.db.Delete(&models.CaliberDescription{}, id).Error
}