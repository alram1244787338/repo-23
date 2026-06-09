package models

import (
	"testing"
	"time"
)

func TestDeclarationPackageModel(t *testing.T) {
	pkg := DeclarationPackage{
		Code:      "PKG-001",
		Name:      "测试申报资料包",
		Status:    "draft",
		Owner:     "张税务",
		TaxPeriod: "2024-01",
		Remark:    "测试备注",
	}

	if pkg.Code != "PKG-001" {
		t.Errorf("Expected Code to be PKG-001, got %s", pkg.Code)
	}

	if pkg.Status != "draft" {
		t.Errorf("Expected Status to be draft, got %s", pkg.Status)
	}

	if pkg.Owner != "张税务" {
		t.Errorf("Expected Owner to be 张税务, got %s", pkg.Owner)
	}
}

func TestInvoiceSummaryModel(t *testing.T) {
	inv := InvoiceSummary{
		Code:          "INV-001",
		Name:          "测试发票汇总",
		Status:        "pending",
		Owner:         "李财务",
		OutputSummary: 10000.50,
		PackageID:     1,
	}

	if inv.Code != "INV-001" {
		t.Errorf("Expected Code to be INV-001, got %s", inv.Code)
	}

	if inv.OutputSummary != 10000.50 {
		t.Errorf("Expected OutputSummary to be 10000.50, got %f", inv.OutputSummary)
	}
}

func TestExceptionEventModel(t *testing.T) {
	exc := ExceptionEvent{
		Code:          "EXC-001",
		Name:          "附件缺失异常",
		Status:        "open",
		ExceptionType: "attachment_missing",
		Priority:      "high",
		AssignedTo:    "王复核",
	}

	if exc.Code != "EXC-001" {
		t.Errorf("Expected Code to be EXC-001, got %s", exc.Code)
	}

	if exc.Status != "open" {
		t.Errorf("Expected Status to be open, got %s", exc.Status)
	}

	if exc.Priority != "high" {
		t.Errorf("Expected Priority to be high, got %s", exc.Priority)
	}
}

func TestDiscrepancyListModel(t *testing.T) {
	disc := DiscrepancyList{
		Code:             "DISC-001",
		Name:             "差异清单1",
		Status:           "open",
		Owner:            "赵专员",
		AttachmentPackage: "附件包A",
		RiskScore:        75.5,
	}

	if disc.Code != "DISC-001" {
		t.Errorf("Expected Code to be DISC-001, got %s", disc.Code)
	}

	if disc.RiskScore != 75.5 {
		t.Errorf("Expected RiskScore to be 75.5, got %f", disc.RiskScore)
	}
}

func TestAttachmentModel(t *testing.T) {
	att := Attachment{
		Code:        "ATT-001",
		Name:        "附件材料1",
		Status:      "pending",
		Owner:       "陈共享",
		TaxPeriod:   "2024-01",
		PackageID:   1,
		IsMissing:   true,
		MissingDays: 5,
	}

	if att.Code != "ATT-001" {
		t.Errorf("Expected Code to be ATT-001, got %s", att.Code)
	}

	if !att.IsMissing {
		t.Errorf("Expected IsMissing to be true, got %v", att.IsMissing)
	}

	if att.MissingDays != 5 {
		t.Errorf("Expected MissingDays to be 5, got %d", att.MissingDays)
	}
}

func TestConfigModel(t *testing.T) {
	cfg := Config{
		Key:         "attachment_missing_threshold",
		Value:       "7",
		Description: "附件缺失阈值天数",
	}

	if cfg.Key != "attachment_missing_threshold" {
		t.Errorf("Expected Key to be attachment_missing_threshold, got %s", cfg.Key)
	}

	if cfg.Value != "7" {
		t.Errorf("Expected Value to be 7, got %s", cfg.Value)
	}
}

func TestTimelineEventModel(t *testing.T) {
	event := TimelineEvent{
		EntityType:       "declaration_package",
		EntityID:         1,
		EventType:        "status_change",
		EventDescription: "状态从draft变为reviewing",
		OldStatus:        "draft",
		NewStatus:        "reviewing",
		Operator:         "张税务",
	}

	if event.EntityType != "declaration_package" {
		t.Errorf("Expected EntityType to be declaration_package, got %s", event.EntityType)
	}

	if event.EventType != "status_change" {
		t.Errorf("Expected EventType to be status_change, got %s", event.EventType)
	}
}