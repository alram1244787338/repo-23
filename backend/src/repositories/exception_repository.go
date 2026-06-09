package repositories

import (
	"gorm.io/gorm"
	"tax-review/models"
)

type ExceptionRepository struct {
	db *gorm.DB
}

func NewExceptionRepository(db *gorm.DB) *ExceptionRepository {
	return &ExceptionRepository{db: db}
}

func (r *ExceptionRepository) GetAll(limit, offset int) ([]models.ExceptionEvent, error) {
	var exceptions []models.ExceptionEvent
	err := r.db.Limit(limit).Offset(offset).Find(&exceptions).Error
	return exceptions, err
}

func (r *ExceptionRepository) GetOpenExceptions(limit, offset int) ([]models.ExceptionEvent, error) {
	var exceptions []models.ExceptionEvent
	err := r.db.Where("status = ?", "open").Limit(limit).Offset(offset).Find(&exceptions).Error
	return exceptions, err
}

func (r *ExceptionRepository) GetByID(id uint) (*models.ExceptionEvent, error) {
	var exc models.ExceptionEvent
	err := r.db.First(&exc, id).Error
	return &exc, err
}

func (r *ExceptionRepository) Create(exc *models.ExceptionEvent) error {
	return r.db.Create(exc).Error
}

func (r *ExceptionRepository) Update(exc *models.ExceptionEvent) error {
	return r.db.Save(exc).Error
}

func (r *ExceptionRepository) Delete(id uint) error {
	return r.db.Delete(&models.ExceptionEvent{}, id).Error
}