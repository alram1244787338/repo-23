package schemas

import "time"

type CreateDeclarationPackageRequest struct {
	Code      string `json:"code" validate:"required"`
	Name      string `json:"name" validate:"required"`
	Status    string `json:"status"`
	Owner     string `json:"owner" validate:"required"`
	TaxPeriod string `json:"tax_period" validate:"required"`
	Remark    string `json:"remark"`
}

type UpdateDeclarationPackageRequest struct {
	Name      string `json:"name"`
	Status    string `json:"status"`
	Owner     string `json:"owner"`
	TaxPeriod string `json:"tax_period"`
	Remark    string `json:"remark"`
}

type UpdatePackageStatusRequest struct {
	Status   string `json:"status" validate:"required"`
	Operator string `json:"operator"`
}

type CreateInvoiceSummaryRequest struct {
	Code          string  `json:"code" validate:"required"`
	Name          string  `json:"name" validate:"required"`
	Status        string  `json:"status"`
	Owner         string  `json:"owner" validate:"required"`
	OutputSummary float64 `json:"output_summary"`
	Remark        string  `json:"remark"`
	PackageID     *int    `json:"package_id"`
}

type UpdateInvoiceSummaryRequest struct {
	Name          string  `json:"name"`
	Status        string  `json:"status"`
	Owner         string  `json:"owner"`
	OutputSummary float64 `json:"output_summary"`
	Remark        string  `json:"remark"`
	PackageID     *int    `json:"package_id"`
}

type CreateTaxPeriodRequest struct {
	Code      string `json:"code" validate:"required"`
	Name      string `json:"name" validate:"required"`
	Status    string `json:"status"`
	Owner     string `json:"owner" validate:"required"`
	InputList string `json:"input_list"`
	Remark    string `json:"remark"`
}

type UpdateTaxPeriodRequest struct {
	Name      string `json:"name"`
	Status    string `json:"status"`
	Owner     string `json:"owner"`
	InputList string `json:"input_list"`
	Remark    string `json:"remark"`
}

type CreateCaliberDescriptionRequest struct {
	Code        string `json:"code" validate:"required"`
	Name        string `json:"name" validate:"required"`
	Status      string `json:"status"`
	Owner       string `json:"owner" validate:"required"`
	Description string `json:"description"`
	Remark      string `json:"remark"`
}

type UpdateCaliberDescriptionRequest struct {
	Name        string `json:"name"`
	Status      string `json:"status"`
	Owner       string `json:"owner"`
	Description string `json:"description"`
	Remark      string `json:"remark"`
}

type CreateDiscrepancyListRequest struct {
	Code              string `json:"code" validate:"required"`
	Name              string `json:"name" validate:"required"`
	Status            string `json:"status"`
	Owner             string `json:"owner" validate:"required"`
	AttachmentPackage string `json:"attachment_package"`
	Remark            string `json:"remark"`
	PackageID         *int   `json:"package_id"`
}

type UpdateDiscrepancyListRequest struct {
	Name              string `json:"name"`
	Status            string `json:"status"`
	Owner             string `json:"owner"`
	AttachmentPackage string `json:"attachment_package"`
	Remark            string `json:"remark"`
	PackageID         *int   `json:"package_id"`
}

type ReviewDiscrepancyRequest struct {
	Reviewer string `json:"reviewer"`
}

type CreateAttachmentRequest struct {
	Code       string `json:"code" validate:"required"`
	Name       string `json:"name" validate:"required"`
	Status     string `json:"status"`
	Owner      string `json:"owner" validate:"required"`
	TaxPeriod  string `json:"tax_period" validate:"required"`
	FilePath   string `json:"file_path"`
	FileSize   *int   `json:"file_size"`
	IsMissing  bool   `json:"is_missing"`
	Remark     string `json:"remark"`
	PackageID  *int   `json:"package_id"`
}

type UpdateAttachmentRequest struct {
	Name       string `json:"name"`
	Status     string `json:"status"`
	Owner      string `json:"owner"`
	TaxPeriod  string `json:"tax_period"`
	FilePath   string `json:"file_path"`
	FileSize   *int   `json:"file_size"`
	IsMissing  bool   `json:"is_missing"`
	Remark     string `json:"remark"`
	PackageID  *int   `json:"package_id"`
}

type CreateSubmissionRecordRequest struct {
	Code           string     `json:"code" validate:"required"`
	Name           string     `json:"name" validate:"required"`
	Status         string     `json:"status"`
	Owner          string     `json:"owner" validate:"required"`
	OutputSummary  string     `json:"output_summary"`
	SubmittedAt    *time.Time `json:"submitted_at"`
	Remark         string     `json:"remark"`
	PackageID      *int       `json:"package_id"`
}

type UpdateSubmissionRecordRequest struct {
	Name           string     `json:"name"`
	Status         string     `json:"status"`
	Owner          string     `json:"owner"`
	OutputSummary  string     `json:"output_summary"`
	SubmittedAt    *time.Time `json:"submitted_at"`
	Remark         string     `json:"remark"`
	PackageID      *int       `json:"package_id"`
}

type CreateProcessRecordRequest struct {
	Code       string `json:"code" validate:"required"`
	Name       string `json:"name" validate:"required"`
	Status     string `json:"status"`
	Owner      string `json:"owner" validate:"required"`
	InputList  string `json:"input_list"`
	Remark     string `json:"remark"`
	PackageID  *int   `json:"package_id"`
}

type UpdateProcessRecordRequest struct {
	Name       string `json:"name"`
	Status     string `json:"status"`
	Owner      string `json:"owner"`
	InputList  string `json:"input_list"`
	Remark     string `json:"remark"`
	PackageID  *int   `json:"package_id"`
}

type CreateExceptionEventRequest struct {
	Code               string `json:"code" validate:"required"`
	Name               string `json:"name" validate:"required"`
	Status             string `json:"status"`
	Owner              string `json:"owner" validate:"required"`
	ExceptionType      string `json:"exception_type" validate:"required"`
	Priority           string `json:"priority"`
	CaliberDescription string `json:"caliber_description"`
	AssignedTo         string `json:"assigned_to"`
	Remark             string `json:"remark"`
	PackageID          *int   `json:"package_id"`
	AttachmentID       *int   `json:"attachment_id"`
}

type UpdateExceptionEventRequest struct {
	Name               string `json:"name"`
	Status             string `json:"status"`
	Owner              string `json:"owner"`
	ExceptionType      string `json:"exception_type"`
	Priority           string `json:"priority"`
	CaliberDescription string `json:"caliber_description"`
	AssignedTo         string `json:"assigned_to"`
	Remark             string `json:"remark"`
	PackageID          *int   `json:"package_id"`
	AttachmentID       *int   `json:"attachment_id"`
}

type CloseExceptionRequest struct {
	CloseReason string `json:"close_reason" validate:"required"`
	ClosedBy    string `json:"closed_by"`
}

type UpdateConfigRequest struct {
	Value       string `json:"value" validate:"required"`
	Description string `json:"description"`
}

type ExportReportRequest struct {
	Format    string `json:"format" validate:"required,oneof=csv json"`
	StartDate string `json:"start_date"`
	EndDate   string `json:"end_date"`
	Types     []string `json:"types"`
}

type BatchRecalculateRequest struct {
	EntityTypes []string `json:"entity_types"`
}

type DashboardStats struct {
	CompletenessRate    float64 `json:"completeness_rate"`
	DiscrepancyCloseRate float64 `json:"discrepancy_close_rate"`
	AdvanceDays         int     `json:"advance_days"`
	PendingItems        int     `json:"pending_items"`
	TotalPackages       int     `json:"total_packages"`
	TotalExceptions      int     `json:"total_exceptions"`
	OpenExceptions       int     `json:"open_exceptions"`
	HighPriorityExceptions int   `json:"high_priority_exceptions"`
}

type DiscrepancyCloseRateBreakdown struct {
	Normal       int     `json:"normal"`
	Exception    int     `json:"exception"`
	Overtime     int     `json:"overtime"`
	ManualAdjust int     `json:"manual_adjust"`
	Total        int     `json:"total"`
	NormalRate       float64 `json:"normal_rate"`
	ExceptionRate    float64 `json:"exception_rate"`
	OvertimeRate     float64 `json:"overtime_rate"`
	ManualAdjustRate float64 `json:"manual_adjust_rate"`
}

type RiskScoreResult struct {
	RiskScore      float64 `json:"risk_score"`
	RiskLevel      string  `json:"risk_level"`
	RiskExplanation string `json:"risk_explanation"`
	Recommendations []string `json:"recommendations"`
}