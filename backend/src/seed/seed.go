package seed

import (
	"time"
	"tax-review/models"

	"gorm.io/gorm"
)

func Run(db *gorm.DB) error {
	if err := seedDeclarationPackages(db); err != nil {
		return err
	}
	if err := seedInvoiceSummaries(db); err != nil {
		return err
	}
	if err := seedTaxPeriods(db); err != nil {
		return err
	}
	if err := seedCaliberDescriptions(db); err != nil {
		return err
	}
	if err := seedDiscrepancyLists(db); err != nil {
		return err
	}
	if err := seedAttachments(db); err != nil {
		return err
	}
	if err := seedSubmissionRecords(db); err != nil {
		return err
	}
	if err := seedProcessingRecords(db); err != nil {
		return err
	}
	if err := seedExceptionEvents(db); err != nil {
		return err
	}
	if err := seedConfigs(db); err != nil {
		return err
	}
	return nil
}

func seedDeclarationPackages(db *gorm.DB) error {
	packages := []models.DeclarationPackage{
		{Code: "PKG-001", Name: "2024年1月申报资料包", Status: "completed", Owner: "张税务", TaxPeriod: "2024-01", Remark: "正常完成"},
		{Code: "PKG-002", Name: "2024年2月申报资料包", Status: "reviewing", Owner: "李财务", TaxPeriod: "2024-02", Remark: "复核中"},
		{Code: "PKG-003", Name: "2024年3月申报资料包", Status: "submitted", Owner: "王复核", TaxPeriod: "2024-03", Remark: "已提交"},
		{Code: "PKG-004", Name: "2024年4月申报资料包", Status: "draft", Owner: "赵专员", TaxPeriod: "2024-04", Remark: "草稿状态"},
		{Code: "PKG-005", Name: "2024年5月申报资料包", Status: "archived", Owner: "陈共享", TaxPeriod: "2024-05", Remark: "已归档"},
		{Code: "PKG-006", Name: "2023年12月申报资料包", Status: "completed", Owner: "张税务", TaxPeriod: "2023-12", Remark: "历史数据"},
		{Code: "PKG-007", Name: "2023年11月申报资料包", Status: "completed", Owner: "李财务", TaxPeriod: "2023-11", Remark: "历史数据"},
		{Code: "PKG-008", Name: "2023年10月申报资料包", Status: "archived", Owner: "王复核", TaxPeriod: "2023-10", Remark: "历史归档"},
		{Code: "PKG-009", Name: "2024年6月申报资料包", Status: "reviewing", Owner: "赵专员", TaxPeriod: "2024-06", Remark: "复核中"},
		{Code: "PKG-010", Name: "2024年7月申报资料包", Status: "draft", Owner: "陈共享", TaxPeriod: "2024-07", Remark: "草稿"},
	}

	for _, pkg := range packages {
		pkg.CreatedAt = time.Now()
		pkg.UpdatedAt = time.Now()
		if err := db.Create(&pkg).Error; err != nil {
			return err
		}
	}
	return nil
}

func seedInvoiceSummaries(db *gorm.DB) error {
	invoices := []models.InvoiceSummary{
		{Code: "INV-001", Name: "2024年1月发票汇总", Status: "completed", Owner: "张税务", OutputSummary: 15000.00, PackageID: 1},
		{Code: "INV-002", Name: "2024年2月发票汇总", Status: "processing", Owner: "李财务", OutputSummary: 18000.00, PackageID: 2},
		{Code: "INV-003", Name: "2024年3月发票汇总", Status: "pending", Owner: "王复核", OutputSummary: 12000.00, PackageID: 3},
		{Code: "INV-004", Name: "2024年4月发票汇总", Status: "pending", Owner: "赵专员", OutputSummary: 20000.00, PackageID: 4},
		{Code: "INV-005", Name: "2024年5月发票汇总", Status: "completed", Owner: "陈共享", OutputSummary: 16000.00, PackageID: 5},
		{Code: "INV-006", Name: "2023年12月发票汇总", Status: "completed", Owner: "张税务", OutputSummary: 14000.00, PackageID: 6},
		{Code: "INV-007", Name: "2023年11月发票汇总", Status: "completed", Owner: "李财务", OutputSummary: 13000.00, PackageID: 7},
		{Code: "INV-008", Name: "2023年10月发票汇总", Status: "completed", Owner: "王复核", OutputSummary: 11000.00, PackageID: 8},
	}

	for _, inv := range invoices {
		inv.CreatedAt = time.Now()
		inv.UpdatedAt = time.Now()
		if err := db.Create(&inv).Error; err != nil {
			return err
		}
	}
	return nil
}

func seedTaxPeriods(db *gorm.DB) error {
	periods := []models.TaxPeriod{
		{Code: "TP-001", Name: "2024年1月纳税期间", Status: "closed", Owner: "张税务", InputList: "进项清单A"},
		{Code: "TP-002", Name: "2024年2月纳税期间", Status: "occupied", Owner: "李财务", InputList: "进项清单B"},
		{Code: "TP-003", Name: "2024年3月纳税期间", Status: "active", Owner: "王复核", InputList: "进项清单C"},
		{Code: "TP-004", Name: "2024年4月纳税期间", Status: "active", Owner: "赵专员", InputList: "进项清单D"},
		{Code: "TP-005", Name: "2024年5月纳税期间", Status: "closed", Owner: "陈共享", InputList: "进项清单E"},
		{Code: "TP-006", Name: "2024年6月纳税期间", Status: "occupied", Owner: "张税务", InputList: "进项清单F"},
	}

	for _, period := range periods {
		period.CreatedAt = time.Now()
		period.UpdatedAt = time.Now()
		if err := db.Create(&period).Error; err != nil {
			return err
		}
	}
	return nil
}

func seedCaliberDescriptions(db *gorm.DB) error {
	calibers := []models.CaliberDescription{
		{Code: "CAL-001", Name: "2024年1月口径说明", Status: "completed", Owner: "张税务", CaliberContent: "口径说明内容A", ExceptionType: "attachment_missing", Priority: "high"},
		{Code: "CAL-002", Name: "2024年2月口径说明", Status: "reviewing", Owner: "李财务", CaliberContent: "口径说明内容B", ExceptionType: "period_mismatch", Priority: "medium"},
		{Code: "CAL-003", Name: "2024年3月口径说明", Status: "draft", Owner: "王复核", CaliberContent: "口径说明内容C", ExceptionType: "caliber_conflict", Priority: "low"},
		{Code: "CAL-004", Name: "2024年4月口径说明", Status: "completed", Owner: "赵专员", CaliberContent: "口径说明内容D", ExceptionType: "data_error", Priority: "medium"},
		{Code: "CAL-005", Name: "2024年5月口径说明", Status: "reviewing", Owner: "陈共享", CaliberContent: "口径说明内容E", ExceptionType: "attachment_missing", Priority: "high"},
	}

	for _, caliber := range calibers {
		caliber.CreatedAt = time.Now()
		caliber.UpdatedAt = time.Now()
		if err := db.Create(&caliber).Error; err != nil {
			return err
		}
	}
	return nil
}

func seedDiscrepancyLists(db *gorm.DB) error {
	discrepancies := []models.DiscrepancyList{
		{Code: "DISC-001", Name: "差异清单1", Status: "closed_normal", Owner: "张税务", AttachmentPackage: "附件包A", RiskScore: 25.5},
		{Code: "DISC-002", Name: "差异清单2", Status: "closed_exception", Owner: "李财务", AttachmentPackage: "附件包B", RiskScore: 45.0},
		{Code: "DISC-003", Name: "差异清单3", Status: "closed_overtime", Owner: "王复核", AttachmentPackage: "附件包C", RiskScore: 55.0},
		{Code: "DISC-004", Name: "差异清单4", Status: "closed_manual", Owner: "赵专员", AttachmentPackage: "附件包D", RiskScore: 35.0},
		{Code: "DISC-005", Name: "差异清单5", Status: "open", Owner: "陈共享", AttachmentPackage: "附件包E", RiskScore: 75.0},
		{Code: "DISC-006", Name: "差异清单6", Status: "pending", Owner: "张税务", AttachmentPackage: "附件包F", RiskScore: 60.0},
		{Code: "DISC-007", Name: "差异清单7", Status: "open", Owner: "李财务", AttachmentPackage: "附件包G", RiskScore: 80.0},
		{Code: "DISC-008", Name: "差异清单8", Status: "closed_normal", Owner: "王复核", AttachmentPackage: "附件包H", RiskScore: 20.0},
	}

	for _, disc := range discrepancies {
		disc.CreatedAt = time.Now()
		disc.UpdatedAt = time.Now()
		if err := db.Create(&disc).Error; err != nil {
			return err
		}
	}
	return nil
}

func seedAttachments(db *gorm.DB) error {
	attachments := []models.Attachment{
		{Code: "ATT-001", Name: "附件材料1", Status: "verified", Owner: "张税务", TaxPeriod: "2024-01", PackageID: 1, IsMissing: false, MissingDays: 0},
		{Code: "ATT-002", Name: "附件材料2", Status: "uploaded", Owner: "李财务", TaxPeriod: "2024-02", PackageID: 2, IsMissing: false, MissingDays: 0},
		{Code: "ATT-003", Name: "附件材料3", Status: "pending", Owner: "王复核", TaxPeriod: "2024-03", PackageID: 3, IsMissing: true, MissingDays: 5},
		{Code: "ATT-004", Name: "附件材料4", Status: "pending", Owner: "赵专员", TaxPeriod: "2024-04", PackageID: 4, IsMissing: true, MissingDays: 10},
		{Code: "ATT-005", Name: "附件材料5", Status: "verified", Owner: "陈共享", TaxPeriod: "2024-05", PackageID: 5, IsMissing: false, MissingDays: 0},
		{Code: "ATT-006", Name: "附件材料6", Status: "uploaded", Owner: "张税务", TaxPeriod: "2023-12", PackageID: 6, IsMissing: false, MissingDays: 0},
		{Code: "ATT-007", Name: "附件材料7", Status: "pending", Owner: "李财务", TaxPeriod: "2023-11", PackageID: 7, IsMissing: true, MissingDays: 3},
		{Code: "ATT-008", Name: "附件材料8", Status: "verified", Owner: "王复核", TaxPeriod: "2023-10", PackageID: 8, IsMissing: false, MissingDays: 0},
		{Code: "ATT-009", Name: "附件材料9", Status: "uploaded", Owner: "赵专员", TaxPeriod: "2024-06", PackageID: 9, IsMissing: false, MissingDays: 0},
		{Code: "ATT-010", Name: "附件材料10", Status: "pending", Owner: "陈共享", TaxPeriod: "2024-07", PackageID: 10, IsMissing: true, MissingDays: 7},
	}

	for _, att := range attachments {
		att.CreatedAt = time.Now()
		att.UpdatedAt = time.Now()
		if err := db.Create(&att).Error; err != nil {
			return err
		}
	}
	return nil
}

func seedSubmissionRecords(db *gorm.DB) error {
	records := []models.SubmissionRecord{
		{Code: "SUB-001", Name: "提交记录1", Status: "confirmed", Owner: "张税务", OutputSummary: 15000.00, PackageID: 1},
		{Code: "SUB-002", Name: "提交记录2", Status: "submitted", Owner: "李财务", OutputSummary: 18000.00, PackageID: 2},
		{Code: "SUB-003", Name: "提交记录3", Status: "pending", Owner: "王复核", OutputSummary: 12000.00, PackageID: 3},
		{Code: "SUB-004", Name: "提交记录4", Status: "pending", Owner: "赵专员", OutputSummary: 20000.00, PackageID: 4},
		{Code: "SUB-005", Name: "提交记录5", Status: "confirmed", Owner: "陈共享", OutputSummary: 16000.00, PackageID: 5},
		{Code: "SUB-006", Name: "提交记录6", Status: "confirmed", Owner: "张税务", OutputSummary: 14000.00, PackageID: 6},
	}

	for _, record := range records {
		record.CreatedAt = time.Now()
		record.UpdatedAt = time.Now()
		if err := db.Create(&record).Error; err != nil {
			return err
		}
	}
	return nil
}

func seedProcessingRecords(db *gorm.DB) error {
	records := []models.ProcessingRecord{
		{Code: "PROC-001", Name: "处理记录1", Status: "completed", Owner: "张税务", InputList: "进项清单A"},
		{Code: "PROC-002", Name: "处理记录2", Status: "processing", Owner: "李财务", InputList: "进项清单B"},
		{Code: "PROC-003", Name: "处理记录3", Status: "pending", Owner: "王复核", InputList: "进项清单C"},
		{Code: "PROC-004", Name: "处理记录4", Status: "pending", Owner: "赵专员", InputList: "进项清单D"},
		{Code: "PROC-005", Name: "处理记录5", Status: "completed", Owner: "陈共享", InputList: "进项清单E"},
		{Code: "PROC-006", Name: "处理记录6", Status: "completed", Owner: "张税务", InputList: "进项清单F"},
	}

	for _, record := range records {
		record.CreatedAt = time.Now()
		record.UpdatedAt = time.Now()
		if err := db.Create(&record).Error; err != nil {
			return err
		}
	}
	return nil
}

func seedExceptionEvents(db *gorm.DB) error {
	events := []models.ExceptionEvent{
		{Code: "EXC-001", Name: "附件缺失异常1", Status: "open", Owner: "张税务", ExceptionType: "attachment_missing", Priority: "high", CaliberContent: "口径说明A"},
		{Code: "EXC-002", Name: "期间错配异常2", Status: "open", Owner: "李财务", ExceptionType: "period_mismatch", Priority: "medium", CaliberContent: "口径说明B"},
		{Code: "EXC-003", Name: "口径冲突异常3", Status: "assigned", Owner: "王复核", ExceptionType: "caliber_conflict", Priority: "low", AssignedTo: "赵专员", CaliberContent: "口径说明C"},
		{Code: "EXC-004", Name: "数据错误异常4", Status: "closed", Owner: "赵专员", ExceptionType: "data_error", Priority: "medium", CloseReason: "已修复", ClosedBy: "陈共享", CaliberContent: "口径说明D"},
		{Code: "EXC-005", Name: "附件缺失异常5", Status: "open", Owner: "陈共享", ExceptionType: "attachment_missing", Priority: "high", CaliberContent: "口径说明E"},
		{Code: "EXC-006", Name: "期间错配异常6", Status: "assigned", Owner: "张税务", ExceptionType: "period_mismatch", Priority: "high", AssignedTo: "李财务", CaliberContent: "口径说明F"},
		{Code: "EXC-007", Name: "口径冲突异常7", Status: "closed", Owner: "李财务", ExceptionType: "caliber_conflict", Priority: "low", CloseReason: "已解决", ClosedBy: "王复核", CaliberContent: "口径说明G"},
		{Code: "EXC-008", Name: "数据错误异常8", Status: "open", Owner: "王复核", ExceptionType: "data_error", Priority: "medium", CaliberContent: "口径说明H"},
		{Code: "EXC-009", Name: "附件缺失异常9", Status: "closed", Owner: "赵专员", ExceptionType: "attachment_missing", Priority: "high", CloseReason: "附件已补齐", ClosedBy: "陈共享", CaliberContent: "口径说明I"},
		{Code: "EXC-010", Name: "期间错配异常10", Status: "open", Owner: "陈共享", ExceptionType: "period_mismatch", Priority: "medium", CaliberContent: "口径说明J"},
	}

	now := time.Now()
	for _, event := range events {
		event.CreatedAt = now
		event.UpdatedAt = now
		if event.Status == "closed" {
			event.ClosedAt = &now
		}
		if err := db.Create(&event).Error; err != nil {
			return err
		}
	}
	return nil
}

func seedConfigs(db *gorm.DB) error {
	configs := []models.Config{
		{Key: "attachment_missing_threshold", Value: "7", Description: "附件缺失阈值天数"},
		{Key: "risk_weight_missing_rate", Value: "0.3", Description: "风险分权重-缺失率"},
		{Key: "risk_weight_attachment_count", Value: "0.2", Description: "风险分权重-附件数量"},
		{Key: "risk_weight_status", Value: "0.25", Description: "风险分权重-状态"},
		{Key: "risk_weight_caliber_config", Value: "0.1", Description: "风险分权重-口径配置"},
		{Key: "risk_threshold_low", Value: "30", Description: "低风险阈值"},
		{Key: "risk_threshold_medium", Value: "60", Description: "中风险阈值"},
		{Key: "completeness_weight_status", Value: "0.3", Description: "完整率权重-状态"},
		{Key: "completeness_weight_invoice", Value: "0.25", Description: "完整率权重-发票"},
		{Key: "completeness_weight_attachment", Value: "0.25", Description: "完整率权重-附件"},
		{Key: "completeness_weight_exception", Value: "0.2", Description: "完整率权重-异常"},
	}

	for _, cfg := range configs {
		cfg.CreatedAt = time.Now()
		cfg.UpdatedAt = time.Now()
		if err := db.Create(&cfg).Error; err != nil {
			return err
		}
	}
	return nil
}