package services

import (
	"tax-review/models"
	"tax-review/repositories"
)

type InvoiceSummaryService struct {
	repo *repositories.InvoiceSummaryRepository
}

func NewInvoiceSummaryService(repo *repositories.InvoiceSummaryRepository) *InvoiceSummaryService {
	return &InvoiceSummaryService{repo: repo}
}

func (s *InvoiceSummaryService) GetAll(limit, offset int) ([]models.InvoiceSummary, error) {
	return s.repo.GetAll(limit, offset)
}

func (s *InvoiceSummaryService) GetByID(id uint) (*models.InvoiceSummary, error) {
	return s.repo.GetByID(id)
}

func (s *InvoiceSummaryService) GetByPackageID(packageID uint) ([]models.InvoiceSummary, error) {
	return s.repo.GetByPackageID(packageID)
}

func (s *InvoiceSummaryService) Create(inv *models.InvoiceSummary) error {
	return s.repo.Create(inv)
}

func (s *InvoiceSummaryService) Update(inv *models.InvoiceSummary) error {
	return s.repo.Update(inv)
}

func (s *InvoiceSummaryService) Delete(id uint) error {
	return s.repo.Delete(id)
}