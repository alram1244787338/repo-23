package models

type DashboardStats struct {
	CompletenessRate        float64 `json:"completeness_rate"`
	DiscrepancyCloseRate    float64 `json:"discrepancy_close_rate"`
	AdvanceDays             int     `json:"advance_days"`
	PendingItems            int     `json:"pending_items"`
	TotalPackages           int     `json:"total_packages"`
	TotalExceptions         int     `json:"total_exceptions"`
	OpenExceptions          int     `json:"open_exceptions"`
	HighPriorityExceptions  int     `json:"high_priority_exceptions"`
}

type CloseRateBreakdown struct {
	Total        int     `json:"total"`
	Normal       int     `json:"normal"`
	Exception    int     `json:"exception"`
	Overtime     int     `json:"overtime"`
	ManualAdjust int     `json:"manual_adjust"`
	NormalRate   float64 `json:"normal_rate"`
	ExceptionRate float64 `json:"exception_rate"`
	OvertimeRate float64 `json:"overtime_rate"`
	ManualAdjustRate float64 `json:"manual_adjust_rate"`
}

type BusinessRuleError struct {
	Code    string
	Message string
}

func (e *BusinessRuleError) Error() string {
	return e.Message
}

type RiskScoreResult struct {
	RiskScore       float64   `json:"risk_score"`
	RiskLevel       string    `json:"risk_level"`
	RiskExplanation string    `json:"risk_explanation"`
	Recommendations []string  `json:"recommendations"`
}