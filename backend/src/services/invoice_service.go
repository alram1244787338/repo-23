package services

import (
	"fmt"

	"tax-review-console/src/models"
	"tax-review-console/src/repositories"
	"tax-review-console/src/schemas"
)

type InvoiceService struct {
	repo         *repositories.InvoiceSummaryRepository
	timelineRepo *repositories.TimelineEventRepository
}

func NewInvoiceService(
	repo *repositories.InvoiceSummaryRepository,
	timelineRepo *repositories.TimelineEventRepository,
) *InvoiceService {
	return &InvoiceService{
		repo:         repo,
		timelineRepo: timelineRepo,
	}
}

func (s *InvoiceService) Create(req *schemas.CreateInvoiceSummaryRequest) (*models.InvoiceSummary, error) {
	inv := &models.InvoiceSummary{
		Code:          req.Code,
		Name:          req.Name,
		Status:        req.Status,
		Owner:         req.Owner,
		OutputSummary: req.OutputSummary,
		Remark:        req.Remark,
		PackageID:     req.PackageID,
	}
	if inv.Status == "" {
		inv.Status = "pending"
	}

	if err := s.repo.Create(inv); err != nil {
		return nil, err
	}

	s.recordTimeline(inv.ID, "create", "创建发票汇总", "", inv.Status, inv.Owner)

	return inv, nil
}

func (s *InvoiceService) GetByID(id int) (*models.InvoiceSummary, error) {
	return s.repo.GetByID(id)
}

func (s *InvoiceService) GetAll(limit, offset int) ([]models.InvoiceSummary, error) {
	return s.repo.GetAll(limit, offset)
}

func (s *InvoiceService) GetByPackageID(packageID int) ([]models.InvoiceSummary, error) {
	return s.repo.GetByPackageID(packageID)
}

func (s *InvoiceService) Update(id int, req *schemas.UpdateInvoiceSummaryRequest) (*models.InvoiceSummary, error) {
	inv, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}

	oldStatus := inv.Status

	if req.Name != "" {
		inv.Name = req.Name
	}
	if req.Status != "" {
		inv.Status = req.Status
	}
	if req.Owner != "" {
		inv.Owner = req.Owner
	}
	if req.OutputSummary != 0 {
		inv.OutputSummary = req.OutputSummary
	}
	if req.Remark != "" {
		inv.Remark = req.Remark
	}
	if req.PackageID != nil {
		inv.PackageID = req.PackageID
	}

	if err := s.repo.Update(inv); err != nil {
		return nil, err
	}

	if oldStatus != inv.Status {
		s.recordTimeline(inv.ID, "status_change", fmt.Sprintf("状态从 %s 变更为 %s", oldStatus, inv.Status), oldStatus, inv.Status, inv.Owner)
	}

	return inv, nil
}

func (s *InvoiceService) Delete(id int) error {
	inv, err := s.repo.GetByID(id)
	if err != nil {
		return err
	}

	s.recordTimeline(inv.ID, "delete", "删除发票汇总", inv.Status, "", inv.Owner)

	return s.repo.Delete(id)
}

func (s *InvoiceService) recordTimeline(entityID int, eventType, description, oldStatus, newStatus, operator string) {
	event := &models.TimelineEvent{
		EntityType:       "invoice_summary",
		EntityID:         entityID,
		EventType:        eventType,
		EventDescription: description,
		OldStatus:        oldStatus,
		NewStatus:        newStatus,
		Operator:         operator,
	}
	s.timelineRepo.Create(event)
}