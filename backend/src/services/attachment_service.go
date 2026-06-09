package services

import (
	"tax-review/models"
	"tax-review/repositories"
)

type AttachmentService struct {
	repo *repositories.AttachmentRepository
}

func NewAttachmentService(repo *repositories.AttachmentRepository) *AttachmentService {
	return &AttachmentService{repo: repo}
}

func (s *AttachmentService) GetAll(limit, offset int) ([]models.Attachment, error) {
	return s.repo.GetAll(limit, offset)
}

func (s *AttachmentService) GetByID(id uint) (*models.Attachment, error) {
	return s.repo.GetByID(id)
}

func (s *AttachmentService) GetByPackageID(packageID uint) ([]models.Attachment, error) {
	return s.repo.GetByPackageID(packageID)
}

func (s *AttachmentService) Create(att *models.Attachment) error {
	return s.repo.Create(att)
}

func (s *AttachmentService) Update(att *models.Attachment) error {
	return s.repo.Update(att)
}

func (s *AttachmentService) Delete(id uint) error {
	return s.repo.Delete(id)
}