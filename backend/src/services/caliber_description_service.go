package services

import (
	"tax-review/models"
	"tax-review/repositories"
)

type CaliberDescriptionService struct {
	repo *repositories.CaliberDescriptionRepository
}

func NewCaliberDescriptionService(repo *repositories.CaliberDescriptionRepository) *CaliberDescriptionService {
	return &CaliberDescriptionService{repo: repo}
}

func (s *CaliberDescriptionService) GetAll(limit, offset int) ([]models.CaliberDescription, error) {
	return s.repo.GetAll(limit, offset)
}

func (s *CaliberDescriptionService) GetByID(id uint) (*models.CaliberDescription, error) {
	return s.repo.GetByID(id)
}

func (s *CaliberDescriptionService) Create(caliber *models.CaliberDescription) error {
	return s.repo.Create(caliber)
}

func (s *CaliberDescriptionService) Update(caliber *models.CaliberDescription) error {
	return s.repo.Update(caliber)
}

func (s *CaliberDescriptionService) Delete(id uint) error {
	return s.repo.Delete(id)
}