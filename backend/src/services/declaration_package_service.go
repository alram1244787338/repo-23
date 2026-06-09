package services

import (
	"tax-review/models"
	"tax-review/repositories"
)

type DeclarationPackageService struct {
	repo *repositories.DeclarationPackageRepository
}

func NewDeclarationPackageService(repo *repositories.DeclarationPackageRepository) *DeclarationPackageService {
	return &DeclarationPackageService{repo: repo}
}

func (s *DeclarationPackageService) GetAll(limit, offset int) ([]models.DeclarationPackage, error) {
	return s.repo.GetAll(limit, offset)
}

func (s *DeclarationPackageService) GetByID(id uint) (*models.DeclarationPackage, error) {
	return s.repo.GetByID(id)
}

func (s *DeclarationPackageService) Create(pkg *models.DeclarationPackage) error {
	return s.repo.Create(pkg)
}

func (s *DeclarationPackageService) Update(pkg *models.DeclarationPackage) error {
	return s.repo.Update(pkg)
}

func (s *DeclarationPackageService) Delete(id uint) error {
	return s.repo.Delete(id)
}

func (s *DeclarationPackageService) UpdateStatus(id uint, status, operator string) error {
	pkg, err := s.repo.GetByID(id)
	if err != nil {
		return err
	}

	pkg.Status = status
	return s.repo.Update(pkg)
}