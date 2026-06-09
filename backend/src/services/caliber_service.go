package services

import (
	"fmt"

	"tax-review-console/src/models"
	"tax-review-console/src/repositories"
	"tax-review-console/src/schemas"
)

type CaliberService struct {
	repo         *repositories.CaliberDescriptionRepository
	timelineRepo *repositories.TimelineEventRepository
}

func NewCaliberService(
	repo *repositories.CaliberDescriptionRepository,
	timelineRepo *repositories.TimelineEventRepository,
) *CaliberService {
	return &CaliberService{
		repo:         repo,
		timelineRepo: timelineRepo,
	}
}

func (s *CaliberService) Create(req *schemas.CreateCaliberDescriptionRequest) (*models.CaliberDescription, error) {
	cd := &models.CaliberDescription{
		Code:        req.Code,
		Name:        req.Name,
		Status:      req.Status,
		Owner:       req.Owner,
		Description: req.Description,
		Remark:      req.Remark,
	}
	if cd.Status == "" {
		cd.Status = "draft"
	}

	if err := s.repo.Create(cd); err != nil {
		return nil, err
	}

	s.recordTimeline(cd.ID, "create", "创建口径说明", "", cd.Status, cd.Owner)

	return cd, nil
}

func (s *CaliberService) GetByID(id int) (*models.CaliberDescription, error) {
	return s.repo.GetByID(id)
}

func (s *CaliberService) GetAll(limit, offset int) ([]models.CaliberDescription, error) {
	return s.repo.GetAll(limit, offset)
}

func (s *CaliberService) Update(id int, req *schemas.UpdateCaliberDescriptionRequest) (*models.CaliberDescription, error) {
	cd, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}

	oldStatus := cd.Status

	if req.Name != "" {
		cd.Name = req.Name
	}
	if req.Status != "" {
		cd.Status = req.Status
	}
	if req.Owner != "" {
		cd.Owner = req.Owner
	}
	if req.Description != "" {
		cd.Description = req.Description
	}
	if req.Remark != "" {
		cd.Remark = req.Remark
	}

	if err := s.repo.Update(cd); err != nil {
		return nil, err
	}

	if oldStatus != cd.Status {
		s.recordTimeline(cd.ID, "status_change", fmt.Sprintf("状态从 %s 变更为 %s", oldStatus, cd.Status), oldStatus, cd.Status, cd.Owner)
	}

	return cd, nil
}

func (s *CaliberService) Delete(id int) error {
	cd, err := s.repo.GetByID(id)
	if err != nil {
		return err
	}

	s.recordTimeline(cd.ID, "delete", "删除口径说明", cd.Status, "", cd.Owner)

	return s.repo.Delete(id)
}

func (s *CaliberService) ValidatePeriodCaliberCompletion(packageID int) error {
	calibers, err := s.repo.GetAll(1000, 0)
	if err != nil {
		return err
	}

	for _, cd := range calibers {
		if cd.Status != "completed" {
			return fmt.Errorf("口径说明 %s 未完成核对，不能进入最终关闭状态", cd.Name)
		}
	}

	return nil
}

func (s *CaliberService) recordTimeline(entityID int, eventType, description, oldStatus, newStatus, operator string) {
	event := &models.TimelineEvent{
		EntityType:       "caliber_description",
		EntityID:         entityID,
		EventType:        eventType,
		EventDescription: description,
		OldStatus:        oldStatus,
		NewStatus:        newStatus,
		Operator:         operator,
	}
	s.timelineRepo.Create(event)
}