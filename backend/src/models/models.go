package models

import (
	"time"
)

type DeclarationPackage struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	Code        string    `gorm:"size:50;uniqueIndex" json:"code"`
	Name        string    `gorm:"size:200" json:"name"`
	Status      string    `gorm:"size:20;default:draft" json:"status"`
	Owner       string    `gorm:"size:50" json:"owner"`
	TaxPeriod   string    `gorm:"size:20" json:"tax_period"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	Remark      string    `gorm:"size:500" json:"remark"`
}

type InvoiceSummary struct {
	ID            uint      `gorm:"primaryKey" json:"id"`
	Code          string    `gorm:"size:50;uniqueIndex" json:"code"`
	Name          string    `gorm:"size:200" json:"name"`
	Status        string    `gorm:"size:20;default:pending" json:"status"`
	Owner         string    `gorm:"size:50" json:"owner"`
	OutputSummary float64   `json:"output_summary"`
	PackageID     uint      `gorm:"index" json:"package_id"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
	Remark        string    `gorm:"size:500" json:"remark"`
}

type TaxPeriod struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Code      string    `gorm:"size:50;uniqueIndex" json:"code"`
	Name      string    `gorm:"size:200" json:"name"`
	Status    string    `gorm:"size:20;default:active" json:"status"`
	Owner     string    `gorm:"size:50" json:"owner"`
	InputList string    `gorm:"type:text" json:"input_list"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Remark    string    `gorm:"size:500" json:"remark"`
}

type CaliberDescription struct {
	ID              uint      `gorm:"primaryKey" json:"id"`
	Code            string    `gorm:"size:50;uniqueIndex" json:"code"`
	Name            string    `gorm:"size:200" json:"name"`
	Status          string    `gorm:"size:20;default:draft" json:"status"`
	Owner           string    `gorm:"size:50" json:"owner"`
	CaliberContent  string    `gorm:"type:text" json:"caliber_content"`
	ExceptionType   string    `gorm:"size:50" json:"exception_type"`
	Priority        string    `gorm:"size:20;default:medium" json:"priority"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
	Remark          string    `gorm:"size:500" json:"remark"`
}

type DiscrepancyList struct {
	ID               uint      `gorm:"primaryKey" json:"id"`
	Code             string    `gorm:"size:50;uniqueIndex" json:"code"`
	Name             string    `gorm:"size:200" json:"name"`
	Status           string    `gorm:"size:30;default:open" json:"status"`
	Owner            string    `gorm:"size:50" json:"owner"`
	AttachmentPackage string   `gorm:"size:200" json:"attachment_package"`
	RiskScore        float64   `json:"risk_score"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
	Remark           string    `gorm:"size:500" json:"remark"`
}

type Attachment struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	Code        string    `gorm:"size:50;uniqueIndex" json:"code"`
	Name        string    `gorm:"size:200" json:"name"`
	Status      string    `gorm:"size:20;default:pending" json:"status"`
	Owner       string    `gorm:"size:50" json:"owner"`
	TaxPeriod   string    `gorm:"size:20" json:"tax_period"`
	PackageID   uint      `gorm:"index" json:"package_id"`
	IsMissing   bool      `gorm:"default:false" json:"is_missing"`
	MissingDays int       `gorm:"default:0" json:"missing_days"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	Remark      string    `gorm:"size:500" json:"remark"`
}

type SubmissionRecord struct {
	ID            uint      `gorm:"primaryKey" json:"id"`
	Code          string    `gorm:"size:50;uniqueIndex" json:"code"`
	Name          string    `gorm:"size:200" json:"name"`
	Status        string    `gorm:"size:20;default:pending" json:"status"`
	Owner         string    `gorm:"size:50" json:"owner"`
	OutputSummary float64   `json:"output_summary"`
	PackageID     uint      `gorm:"index" json:"package_id"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
	Remark        string    `gorm:"size:500" json:"remark"`
}

type ProcessingRecord struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Code      string    `gorm:"size:50;uniqueIndex" json:"code"`
	Name      string    `gorm:"size:200" json:"name"`
	Status    string    `gorm:"size:20;default:pending" json:"status"`
	Owner     string    `gorm:"size:50" json:"owner"`
	InputList string    `gorm:"type:text" json:"input_list"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Remark    string    `gorm:"size:500" json:"remark"`
}

type ExceptionEvent struct {
	ID             uint      `gorm:"primaryKey" json:"id"`
	Code           string    `gorm:"size:50;uniqueIndex" json:"code"`
	Name           string    `gorm:"size:200" json:"name"`
	Status         string    `gorm:"size:20;default:open" json:"status"`
	Owner          string    `gorm:"size:50" json:"owner"`
	ExceptionType  string    `gorm:"size:50" json:"exception_type"`
	Priority       string    `gorm:"size:20;default:medium" json:"priority"`
	CaliberContent string    `gorm:"type:text" json:"caliber_content"`
	AssignedTo     string    `gorm:"size:50" json:"assigned_to"`
	CloseReason    string    `gorm:"size:500" json:"close_reason"`
	ClosedBy       string    `gorm:"size:50" json:"closed_by"`
	ClosedAt       *time.Time `json:"closed_at"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
	Remark         string    `gorm:"size:500" json:"remark"`
}

type Config struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	Key         string    `gorm:"size:100;uniqueIndex" json:"key"`
	Value       string    `gorm:"size:500" json:"value"`
	Description string    `gorm:"size:500" json:"description"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type TimelineEvent struct {
	ID              uint      `gorm:"primaryKey" json:"id"`
	EntityType      string    `gorm:"size:50" json:"entity_type"`
	EntityID        uint      `gorm:"index" json:"entity_id"`
	EventType       string    `gorm:"size:50" json:"event_type"`
	EventDescription string   `gorm:"size:500" json:"event_description"`
	OldStatus       string    `gorm:"size:50" json:"old_status"`
	NewStatus       string    `gorm:"size:50" json:"new_status"`
	Operator        string    `gorm:"size:50" json:"operator"`
	CreatedAt       time.Time `json:"created_at"`
}