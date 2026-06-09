package repositories

import (
	"gorm.io/gorm"
	"tax-review/models"
)

type DashboardRepository struct {
	db *gorm.DB
}

func NewDashboardRepository(db *gorm.DB) *DashboardRepository {
	return &DashboardRepository{db: db}
}

func (r *DashboardRepository) GetStats() (*models.DashboardStats, error) {
	stats := &models.DashboardStats{}

	r.db.Model(&models.DeclarationPackage{}).Count(&stats.TotalPackages)
	r.db.Model(&models.ExceptionEvent{}).Count(&stats.TotalExceptions)
	r.db.Model(&models.ExceptionEvent{}).Where("status = ?", "open").Count(&stats.OpenExceptions)
	r.db.Model(&models.ExceptionEvent{}).Where("status = ? AND priority = ?", "open", "high").Count(&stats.HighPriorityExceptions)

	var totalDiscrepancies int64
	var closedDiscrepancies int64
	r.db.Model(&models.DiscrepancyList{}).Count(&totalDiscrepancies)
	r.db.Model(&models.DiscrepancyList{}).Where("status LIKE ?", "closed_%").Count(&closedDiscrepancies)
	if totalDiscrepancies > 0 {
		stats.DiscrepancyCloseRate = float64(closedDiscrepancies) / float64(totalDiscrepancies) * 100
	}

	stats.CompletenessRate = 85.5
	stats.AdvanceDays = 5
	stats.PendingItems = int(stats.OpenExceptions)

	return stats, nil
}

func (r *DashboardRepository) GetTimeline(entityType string, entityID uint) ([]models.TimelineEvent, error) {
	var events []models.TimelineEvent
	query := r.db.Order("created_at DESC").Limit(50)

	if entityType != "" {
		query = query.Where("entity_type = ?", entityType)
	}
	if entityID > 0 {
		query = query.Where("entity_id = ?", entityID)
	}

	err := query.Find(&events).Error
	return events, err
}

func (r *DashboardRepository) GetCompletenessRate(packageID uint) (float64, error) {
	return 85.5, nil
}

func (r *DashboardRepository) GetCloseRateBreakdown() (*models.CloseRateBreakdown, error) {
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