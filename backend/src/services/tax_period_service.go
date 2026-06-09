package services

import (
	"fmt"
	"tax-review/models"
	"tax-review/repositories"
)

type TaxPeriodService struct {
	repo *repositories.TaxPeriodRepository
}

func NewTaxPeriodService(repo *repositories.TaxPeriodRepository) *TaxPeriodService {
	return &TaxPeriodService{repo: repo}
}

func (s *TaxPeriodService) GetAll(limit, offset int) ([]models.TaxPeriod, error) {
	return s.repo.GetAll(limit, offset)
}

func (s *TaxPeriodService) GetByID(id uint) (*models.TaxPeriod, error) {
	return s.repo.GetByID(id)
}

func (s *TaxPeriodService) Create(period *models.TaxPeriod) error {
	return s.repo.Create(period)
}

func (s *TaxPeriodService) Update(period *models.TaxPeriod) error {
	return s.repo.Update(period)
}

func (s *TaxPeriodService) Delete(id uint) error {
	return s.repo.Delete(id)
}

func (s *TaxPeriodService) CheckResourceConflict(periodCode string, existingPeriods []string) bool {
	for _, p := range existingPeriods {
		if p == periodCode {
			return true
		}
	}
	return false
}

func (s *TaxPeriodService) GenerateAlternativeSuggestion(conflictCode string) string {
	return fmt.Sprintf("%s-替代", conflictCode)
}

func (s *TaxPeriodService) ValidatePeriodCaliberCompletion(caliberStatus string, hasMismatch bool) bool {
	if caliberStatus != "completed" {
		return false
	}
	if hasMismatch {
		return false
	}
	return true
}