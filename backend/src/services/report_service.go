package services

import (
	"tax-review/models"
	"tax-review/repositories"
)

type ReportService struct {
	packageRepo      *repositories.DeclarationPackageRepository
	invoiceRepo      *repositories.InvoiceSummaryRepository
	attachmentRepo   *repositories.AttachmentRepository
	exceptionRepo    *repositories.ExceptionRepository
	discrepancyRepo  *repositories.DiscrepancyRepository
	timelineRepo     *repositories.DashboardRepository
}

func NewReportService(
	packageRepo *repositories.DeclarationPackageRepository,
	invoiceRepo *repositories.InvoiceSummaryRepository,
	attachmentRepo *repositories.AttachmentRepository,
	exceptionRepo *repositories.ExceptionRepository,
	discrepancyRepo *repositories.DiscrepancyRepository,
	timelineRepo *repositories.DashboardRepository,
) *ReportService {
	return &ReportService{
		packageRepo:      packageRepo,
		invoiceRepo:      invoiceRepo,
		attachmentRepo:   attachmentRepo,
		exceptionRepo:    exceptionRepo,
		discrepancyRepo:  discrepancyRepo,
		timelineRepo:     timelineRepo,
	}
}

func (s *ReportService) Export(format string, types []string) ([]byte, error) {
	return s.repo.Export(format, types)
}

func (s *ReportService) repoExport(format string, types []string) ([]byte, error) {
	return nil, nil
}