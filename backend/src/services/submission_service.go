package services

import (
	"fmt"

	"tax-review-console/src/models"
	"tax-review-console/src/repositories"
	"tax-review-console/src/schemas"
)

type SubmissionService struct {
	repo         *repositories.SubmissionRecordRepository
	timelineRepo *repositories.TimelineEventRepository
}

func NewSubmissionService(
	repo *repositories.SubmissionRecordRepository,
	timelineRepo *repositories.TimelineEventRepository,
) *SubmissionService {
	return &SubmissionService{
		repo:         repo,
		timelineRepo: timelineRepo,
	}
}

func (s *SubmissionService) Create(req *schemas.CreateSubmissionRecordRequest) (*models.SubmissionRecord, error) {
	sr := &models.SubmissionRecord{
		Code:           req.Code,
		Name:           req.Name,
		Status:         req.Status,
		Owner:          req.Owner,
		OutputSummary:  req.OutputSummary,
		SubmittedAt:    req.SubmittedAt,
		Remark:         req.Remark,
		PackageID:      req.PackageID,
	}
	if sr.Status == "" {
		sr.Status = "pending"
	}

	if err := s.repo.Create(sr); err != nil {
		return nil, err
	}

	s.recordTimeline(sr.ID, "create", "创建提交记录", "", sr.Status, sr.Owner)

	return sr, nil
}

func (s *SubmissionService) GetByID(id int) (*models.SubmissionRecord, error) {
	return s.repo.GetByID(id)
}

func (s *SubmissionService) GetAll(limit, offset int) ([]models.SubmissionRecord, error) {
	return s.repo.GetAll(limit, offset)
}

func (s *SubmissionService) GetByPackageID(packageID int) ([]models.SubmissionRecord, error) {
	return s.repo.GetByPackageID(packageID)
}

func (s *SubmissionService) Update(id int, req *schemas.UpdateSubmissionRecordRequest) (*models.SubmissionRecord, error) {
	sr, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}

	oldStatus := sr.Status

	if req.Name != "" {
		sr.Name = req.Name
	}
	if req.Status != "" {
		sr.Status = req.Status
	}
	if req.Owner != "" {
		sr.Owner = req.Owner
	}
	if req.OutputSummary != "" {
		sr.OutputSummary = req.OutputSummary
	}
	if req.SubmittedAt != nil {
		sr.SubmittedAt = req.SubmittedAt
	}
	if req.Remark != "" {
		sr.Remark = req.Remark
	}
	if req.PackageID != nil {
		sr.PackageID = req.PackageID
	}

	if err := s.repo.Update(sr); err != nil {
		return nil, err
	}

	if oldStatus != sr.Status {
		s.recordTimeline(sr.ID, "status_change", fmt.Sprintf("状态从 %s 变更为 %s", oldStatus, sr.Status), oldStatus, sr.Status, sr.Owner)
	}

	return sr, nil
}

func (s *SubmissionService) Delete(id int) error {
	sr, err := s.repo.GetByID(id)
	if err != nil {
		return err
	}

	s.recordTimeline(sr.ID, "delete", "删除提交记录", sr.Status, "", sr.Owner)

	return s.repo.Delete(id)
}

func (s *SubmissionService) recordTimeline(entityID int, eventType, description, oldStatus, newStatus, operator string) {
	event := &models.TimelineEvent{
		EntityType:       "submission_record",
		EntityID:         entityID,
		EventType:        eventType,
		EventDescription: description,
		OldStatus:        oldStatus,
		NewStatus:        newStatus,
		Operator:         operator,
	}
	s.timelineRepo.Create(event)
}