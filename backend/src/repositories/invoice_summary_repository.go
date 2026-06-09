package repositories

import (
	"gorm.io/gorm"
	"tax-review/models"
)

type InvoiceSummaryRepository struct {
	db *gorm.DB
}

func NewInvoiceSummaryRepository(db *gorm.DB) *InvoiceSummaryRepository {
	return &InvoiceSummaryRepository{db: db}
}

func (r *InvoiceSummaryRepository) GetAll(limit, offset int) ([]models.InvoiceSummary, error) {
	var invoices []models.InvoiceSummary
	err := r.db.Limit(limit).Offset(offset).Find(&invoices).Error
	return invoices, err
}

func (r *InvoiceSummaryRepository) GetByID(id uint) (*models.InvoiceSummary, error) {
	var inv models.InvoiceSummary
	err := r.db.First(&inv, id).Error
	return &inv, err
}

func (r *InvoiceSummaryRepository) GetByPackageID(packageID uint) ([]models.InvoiceSummary, error) {
	var invoices []models.InvoiceSummary
	err := r.db.Where("package_id = ?", packageID).Find(&invoices).Error
	return invoices, err
}

func (r *InvoiceSummaryRepository) Create(inv *models.InvoiceSummary) error {
	return r.db.Create(inv).Error
}

func (r *InvoiceSummaryRepository) Update(inv *models.InvoiceSummary) error {
	return r.db.Save(inv).Error
}

func (r *InvoiceSummaryRepository) Delete(id uint) error {
	return r.db.Delete(&models.InvoiceSummary{}, id).Error
}