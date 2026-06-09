package services

import (
	"fmt"

	"tax-review-console/src/models"
	"tax-review-console/src/repositories"
	"tax-review-console/src/schemas"
)

type ProcessRecordService struct {
	repo         *repositories.ProcessRecordRepository
	timelineRepo *repositories.TimelineEventRepository
}

func NewProcessRecordService(
	repo *repositories.ProcessRecordRepository,
	timelineRepo *repositories.TimelineEventRepository,
) *ProcessRecordService {
	return &ProcessRecordService{
		repo:         repo,
		timelineRepo: timelineRepo,
	}
}

func (s *ProcessRecordService) Create(req *schemas.CreateProcessRecordRequest) (*models.ProcessRecord, error) {
	pr := &models.ProcessRecord{
		Code:       req.Code,
		Name:       req.Name,
		Status:     req.Status,
		Owner:      req.Owner,
		InputList:  req.InputList,
		Remark:     req.Remark,
		PackageID:  req.PackageID,
	}
	if pr.Status == "" {
		pr.Status = "pending"
	}

	if err := s.repo.Create(pr); err != nil {
		return nil, err
	}

	s.recordTimeline(pr.ID, "create", "创建处理记录", "", pr.Status, pr.Owner)

	return pr, nil
}

func (s *ProcessRecordService) GetByID(id int) (*models.ProcessRecord, error) {
	return s.repo.GetByID(id)
}

func (s *ProcessRecordService) GetAll(limit, offset int) ([]models.ProcessRecord, error) {
	return s.repo.GetAll(limit, offset)
}

func (s *ProcessRecordService) GetByPackageID(packageID int) ([]models.ProcessRecord, error) {
	return s.repo.GetByPackageID(packageID)
}

func (s *ProcessRecordService) Update(id int, req *schemas.UpdateProcessRecordRequest) (*models.ProcessRecord, error) {
	pr, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}

	oldStatus := pr.Status

	if req.Name != "" {
		pr.Name = req.Name
	}
	if req.Status != "" {
		pr.Status = req.Status
	}
	if req.Owner != "" {
		pr.Owner = req.Owner
	}
	if req.InputList != "" {
		pr.InputList = req.InputList
	}
	if req.Remark != "" {
		pr.Remark = req.Remark
	}
	if req.PackageID != nil {
		pr.PackageID = req.PackageID
	}

	if err := s.repo.Update(pr); err != nil {
		return nil, err
	}

	if oldStatus != pr.Status {
		s.recordTimeline(pr.ID, "status_change", fmt.Sprintf("状态从 %s 变更为 %s", oldStatus, pr.Status), oldStatus, pr.Status, pr.Owner)
	}

	return pr, nil
}

func (s *ProcessRecordService) Delete(id int) error {
	pr, err := s.repo.GetByID(id)
	if err != nil {
		return err
	}

	s.recordTimeline(pr.ID, "delete", "删除处理记录", pr.Status, "", pr.Owner)

	return s.repo.Delete(id)
}

func (s *ProcessRecordService) recordTimeline(entityID int, eventType, description, oldStatus, newStatus, operator string) {
	event := &models.TimelineEvent{
		EntityType:       "process_record",
		EntityID:         entityID,
		EventType:        eventType,
		EventDescription: description,
		OldStatus:        oldStatus,
		NewStatus:        newStatus,
		Operator:         operator,
	}
	s.timelineRepo.Create(event)
}