package services

import (
	"time"
	"tax-review/models"
	"tax-review/repositories"
)

type ExceptionService struct {
	repo *repositories.ExceptionRepository
}

func NewExceptionService(repo *repositories.ExceptionRepository) *ExceptionService {
	return &ExceptionService{repo: repo}
}

func (s *ExceptionService) GetAll(limit, offset int) ([]models.ExceptionEvent, error) {
	return s.repo.GetAll(limit, offset)
}

func (s *ExceptionService) GetOpenExceptions(limit, offset int) ([]models.ExceptionEvent, error) {
	return s.repo.GetOpenExceptions(limit, offset)
}

func (s *ExceptionService) GetByID(id uint) (*models.ExceptionEvent, error) {
	return s.repo.GetByID(id)
}

func (s *ExceptionService) Create(exc *models.ExceptionEvent) error {
	return s.repo.Create(exc)
}

func (s *ExceptionService) Update(exc *models.ExceptionEvent) error {
	return s.repo.Update(exc)
}

func (s *ExceptionService) Delete(id uint) error {
	return s.repo.Delete(id)
}

func (s *ExceptionService) Assign(id uint, assignedTo string) error {
	exc, err := s.repo.GetByID(id)
	if err != nil {
		return err
	}

	exc.AssignedTo = assignedTo
	exc.Status = "assigned"
	return s.repo.Update(exc)
}

func (s *ExceptionService) Close(id uint, closeReason, closedBy string) error {
	exc, err := s.repo.GetByID(id)
	if err != nil {
		return err
	}

	now := time.Now()
	exc.Status = "closed"
	exc.CloseReason = closeReason
	exc.ClosedBy = closedBy
	exc.ClosedAt = &now
	return s.repo.Update(exc)
}

func (s *ExceptionService) ShouldGenerateHighPriorityException(missingDays, threshold int) bool {
	return missingDays > threshold
}

func (s *ExceptionService) CalculateExceptionDuration(startTime time.Time) int {
	duration := time.Since(startTime)
	return int(duration.Hours() / 24)
}

func (s *ExceptionService) GetExceptionTypeDescription(exceptionType string) string {
	descriptions := map[string]string{
		"attachment_missing": "附件缺失",
		"period_mismatch":    "期间错配",
		"caliber_conflict":   "口径冲突",
		"data_error":         "数据错误",
	}

	if desc, ok := descriptions[exceptionType]; ok {
		return desc
	}
	return exceptionType
}