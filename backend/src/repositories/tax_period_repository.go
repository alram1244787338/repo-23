package repositories

import (
	"gorm.io/gorm"
	"tax-review/models"
)

type TaxPeriodRepository struct {
	db *gorm.DB
}

func NewTaxPeriodRepository(db *gorm.DB) *TaxPeriodRepository {
	return &TaxPeriodRepository{db: db}
}

func (r *TaxPeriodRepository) GetAll(limit, offset int) ([]models.TaxPeriod, error) {
	var periods []models.TaxPeriod
	err := r.db.Limit(limit).Offset(offset).Find(&periods).Error
	return periods, err
}

func (r *TaxPeriodRepository) GetByID(id uint) (*models.TaxPeriod, error) {
	var period models.TaxPeriod
	err := r.db.First(&period, id).Error
	return &period, err
}

func (r *TaxPeriodRepository) Create(period *models.TaxPeriod) error {
	return r.db.Create(period).Error
}

func (r *TaxPeriodRepository) Update(period *models.TaxPeriod) error {
	return r.db.Save(period).Error
}

func (r *TaxPeriodRepository) Delete(id uint) error {
	return r.db.Delete(&models.TaxPeriod{}, id).Error
}