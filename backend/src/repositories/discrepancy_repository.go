package repositories

import (
	"gorm.io/gorm"
	"tax-review/models"
)

type DiscrepancyRepository struct {
	db *gorm.DB
}

func NewDiscrepancyRepository(db *gorm.DB) *DiscrepancyRepository {
	return &DiscrepancyRepository{db: db}
}

func (r *DiscrepancyRepository) GetAll(limit, offset int) ([]models.DiscrepancyList, error) {
	var discrepancies []models.DiscrepancyList
	err := r.db.Limit(limit).Offset(offset).Find(&discrepancies).Error
	return discrepancies, err
}

func (r *DiscrepancyRepository) GetByID(id uint) (*models.DiscrepancyList, error) {
	var disc models.DiscrepancyList
	err := r.db.First(&disc, id).Error
	return &disc, err
}

func (r *DiscrepancyRepository) Create(disc *models.DiscrepancyList) error {
	return r.db.Create(disc).Error
}

func (r *DiscrepancyRepository) Update(disc *models.DiscrepancyList) error {
	return r.db.Save(disc).Error
}

func (r *DiscrepancyRepository) Delete(id uint) error {
	return r.db.Delete(&models.DiscrepancyList{}, id).Error
}

func (r *DiscrepancyRepository) GetCloseRateBreakdown() (*models.CloseRateBreakdown, error) {
	breakdown := &models.CloseRateBreakdown{}
	
	r.db.Model(&models.DiscrepancyList{}).Count(&breakdown.Total)
	r.db.Model(&models.DiscrepancyList{}).Where("status = ?", "closed_normal").Count(&breakdown.Normal)
	r.db.Model(&models.DiscrepancyList{}).Where("status = ?", "closed_exception").Count(&breakdown.Exception)
	r.db.Model(&models.DiscrepancyList{}).Where("status = ?", "closed_overtime").Count(&breakdown.Overtime)
	r.db.Model(&models.DiscrepancyList{}).Where("status = ?", "closed_manual").Count(&breakdown.ManualAdjust)

	if breakdown.Total > 0 {
		breakdown.NormalRate = float64(breakdown.Normal) / float64(breakdown.Total) * 100
		breakdown.ExceptionRate = float64(breakdown.Exception) / float64(breakdown.Total) * 100
		breakdown.OvertimeRate = float64(breakdown.Overtime) / float64(breakdown.Total) * 100
		breakdown.ManualAdjustRate = float64(breakdown.ManualAdjust) / float64(breakdown.Total) * 100
	}

	return breakdown, nil
}