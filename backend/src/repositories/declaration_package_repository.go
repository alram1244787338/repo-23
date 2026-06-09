package repositories

import (
	"gorm.io/gorm"
	"tax-review/models"
)

type DeclarationPackageRepository struct {
	db *gorm.DB
}

func NewDeclarationPackageRepository(db *gorm.DB) *DeclarationPackageRepository {
	return &DeclarationPackageRepository{db: db}
}

func (r *DeclarationPackageRepository) GetAll(limit, offset int) ([]models.DeclarationPackage, error) {
	var packages []models.DeclarationPackage
	err := r.db.Limit(limit).Offset(offset).Find(&packages).Error
	return packages, err
}

func (r *DeclarationPackageRepository) GetByID(id uint) (*models.DeclarationPackage, error) {
	var pkg models.DeclarationPackage
	err := r.db.First(&pkg, id).Error
	return &pkg, err
}

func (r *DeclarationPackageRepository) Create(pkg *models.DeclarationPackage) error {
	return r.db.Create(pkg).Error
}

func (r *DeclarationPackageRepository) Update(pkg *models.DeclarationPackage) error {
	return r.db.Save(pkg).Error
}

func (r *DeclarationPackageRepository) Delete(id uint) error {
	return r.db.Delete(&models.DeclarationPackage{}, id).Error
}