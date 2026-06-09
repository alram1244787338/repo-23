package repositories

import (
	"gorm.io/gorm"
	"tax-review/models"
)

type AttachmentRepository struct {
	db *gorm.DB
}

func NewAttachmentRepository(db *gorm.DB) *AttachmentRepository {
	return &AttachmentRepository{db: db}
}

func (r *AttachmentRepository) GetAll(limit, offset int) ([]models.Attachment, error) {
	var attachments []models.Attachment
	err := r.db.Limit(limit).Offset(offset).Find(&attachments).Error
	return attachments, err
}

func (r *AttachmentRepository) GetByID(id uint) (*models.Attachment, error) {
	var att models.Attachment
	err := r.db.First(&att, id).Error
	return &att, err
}

func (r *AttachmentRepository) GetByPackageID(packageID uint) ([]models.Attachment, error) {
	var attachments []models.Attachment
	err := r.db.Where("package_id = ?", packageID).Find(&attachments).Error
	return attachments, err
}

func (r *AttachmentRepository) Create(att *models.Attachment) error {
	return r.db.Create(att).Error
}

func (r *AttachmentRepository) Update(att *models.Attachment) error {
	return r.db.Save(att).Error
}

func (r *AttachmentRepository) Delete(id uint) error {
	return r.db.Delete(&models.Attachment{}, id).Error
}