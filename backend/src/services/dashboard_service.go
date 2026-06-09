package services

import (
	"tax-review/models"
	"tax-review/repositories"
)

type DashboardService struct {
	repo *repositories.DashboardRepository
}

func NewDashboardService(repo *repositories.DashboardRepository) *DashboardService {
	return &DashboardService{repo: repo}
}

func (s *DashboardService) GetStats() (*models.DashboardStats, error) {
	return s.repo.GetStats()
}

func (s *DashboardService) GetTimeline(entityType string, entityID uint) ([]models.TimelineEvent, error) {
	return s.repo.GetTimeline(entityType, entityID)
}

func (s *DashboardService) GetCompletenessRate(packageID uint) (float64, error) {
	return s.repo.GetCompletenessRate(packageID)
}

func (s *DashboardService) CalculateCompletenessRate(status string, invoiceComplete, attachmentOnTime, exceptionClosed float64) float64 {
	statusScore := 20.0
	switch status {
	case "completed":
		statusScore = 100
	case "reviewing":
		statusScore = 80
	case "submitted":
		statusScore = 60
	case "draft":
		statusScore = 40
	}

	return statusScore*0.3 + invoiceComplete*0.25 + attachmentOnTime*0.25 + exceptionClosed*0.2
}

func (s *DashboardService) ValidatePackageArchive(exceptions []map[string]string) error {
	highPriorityOpen := 0
	for _, exc := range exceptions {
		if exc["status"] == "open" && exc["priority"] == "high" {
			highPriorityOpen++
		}
	}

	if highPriorityOpen > 0 {
		return &models.BusinessRuleError{
			Code:    "ARCHIVE_BLOCKED",
			Message: "存在高优先级异常事件未关闭，禁止归档",
		}
	}

	return nil
}

func (s *DashboardService) GetCloseRateBreakdown() *models.CloseRateBreakdown {
	breakdown, _ := s.repo.GetCloseRateBreakdown()
	return breakdown
}