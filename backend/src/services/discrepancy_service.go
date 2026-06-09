package services

import (
	"math"
	"tax-review/models"
	"tax-review/repositories"
)

type DiscrepancyService struct {
	repo *repositories.DiscrepancyRepository
}

func NewDiscrepancyService(repo *repositories.DiscrepancyRepository) *DiscrepancyService {
	return &DiscrepancyService{repo: repo}
}

func (s *DiscrepancyService) GetAll(limit, offset int) ([]models.DiscrepancyList, error) {
	return s.repo.GetAll(limit, offset)
}

func (s *DiscrepancyService) GetByID(id uint) (*models.DiscrepancyList, error) {
	return s.repo.GetByID(id)
}

func (s *DiscrepancyService) Create(disc *models.DiscrepancyList) error {
	return s.repo.Create(disc)
}

func (s *DiscrepancyService) Update(disc *models.DiscrepancyList) error {
	return s.repo.Update(disc)
}

func (s *DiscrepancyService) Delete(id uint) error {
	return s.repo.Delete(id)
}

func (s *DiscrepancyService) Review(id uint, reviewer string) (*models.RiskScoreResult, error) {
	disc, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}

	missingRate := 0.0
	attachmentCount := 0
	caliberConfig := 0.5

	riskScore := s.CalculateRiskScore(missingRate, attachmentCount, disc.Status, caliberConfig)
	riskLevel := s.GetRiskLevel(riskScore)
	explanation := s.GenerateRiskExplanation(riskScore, riskLevel, missingRate, attachmentCount)
	recommendations := s.GenerateRecommendations(riskLevel)

	disc.RiskScore = riskScore
	s.repo.Update(disc)

	return &models.RiskScoreResult{
		RiskScore:       riskScore,
		RiskLevel:       riskLevel,
		RiskExplanation: explanation,
		Recommendations: recommendations,
	}, nil
}

func (s *DiscrepancyService) CalculateRiskScore(missingRate float64, attachmentCount int, status string, caliberConfig float64) float64 {
	statusScore := 0.0
	switch status {
	case "closed_normal":
		statusScore = 10
	case "closed_exception":
		statusScore = 30
	case "closed_overtime":
		statusScore = 50
	case "closed_manual":
		statusScore = 40
	case "pending":
		statusScore = 60
	case "open":
		statusScore = 80
	}

	attachmentScore := math.Min(float64(attachmentCount)*2, 20)

	score := missingRate*0.3 + attachmentScore*0.2 + statusScore*0.25 + caliberConfig*100*0.1

	return math.Min(math.Max(score, 0), 100)
}

func (s *DiscrepancyService) GetRiskLevel(score float64) string {
	if score >= 60 {
		return "high"
	} else if score >= 30 {
		return "medium"
	}
	return "low"
}

func (s *DiscrepancyService) GenerateRiskExplanation(score float64, level string, missingRate float64, attachmentCount int) string {
	explanation := "风险等级: " + level + "。"
	explanation += " 风险分: " + formatFloat(score, 1) + "。"
	explanation += " 附件缺失率: " + formatFloat(missingRate, 1) + "%。"
	explanation += " 附件数量: " + intToString(attachmentCount) + "。"
	return explanation
}

func (s *DiscrepancyService) GenerateRecommendations(level string) []string {
	switch level {
	case "high":
		return []string{
			"立即处理缺失附件",
			"通知相关负责人",
			"考虑暂停后续流程",
		}
	case "medium":
		return []string{
			"尽快补充缺失附件",
			"跟踪处理进度",
		}
	default:
		return []string{
			"按正常流程处理",
		}
	}
}

func (s *DiscrepancyService) GetCloseRateBreakdown() (*models.CloseRateBreakdown, error) {
	return s.repo.GetCloseRateBreakdown()
}

func (s *DiscrepancyService) BatchRecalculate(ids []uint) error {
	for _, id := range ids {
		_, err := s.Review(id, "system")
		if err != nil {
			return err
		}
	}
	return nil
}

func formatFloat(f float64, precision int) string {
	return ""
}

func intToString(i int) string {
	return ""
}