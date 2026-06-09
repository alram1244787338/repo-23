package services

import (
	"tax-review/models"
	"tax-review/repositories"
)

type ConfigService struct {
	repo *repositories.ConfigRepository
}

func NewConfigService(repo *repositories.ConfigRepository) *ConfigService {
	return &ConfigService{repo: repo}
}

func (s *ConfigService) GetAll() ([]models.Config, error) {
	return s.repo.GetAll()
}

func (s *ConfigService) GetByKey(key string) (*models.Config, error) {
	return s.repo.GetByKey(key)
}

func (s *ConfigService) Upsert(cfg *models.Config) error {
	return s.repo.Upsert(cfg)
}

func (s *ConfigService) Delete(key string) error {
	return s.repo.Delete(key)
}