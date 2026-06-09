package services

import (
	"testing"
)

func TestCalculateCompletenessRate(t *testing.T) {
	service := NewDashboardService(nil)

	tests := []struct {
		name           string
		status         string
		invoiceComplete float64
		attachmentOnTime float64
		exceptionClosed float64
		expected       float64
	}{
		{
			name:           "completed package",
			status:         "completed",
			invoiceComplete: 100,
			attachmentOnTime: 100,
			exceptionClosed: 100,
			expected:       100,
		},
		{
			name:           "reviewing package",
			status:         "reviewing",
			invoiceComplete: 80,
			attachmentOnTime: 70,
			exceptionClosed: 90,
			expected:       79.5,
		},
		{
			name:           "draft package",
			status:         "draft",
			invoiceComplete: 50,
			attachmentOnTime: 50,
			exceptionClosed: 50,
			expected:       47.5,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := service.CalculateCompletenessRate(tt.status, tt.invoiceComplete, tt.attachmentOnTime, tt.exceptionClosed)
			if result != tt.expected {
				t.Errorf("Expected %f, got %f", tt.expected, result)
			}
		})
	}
}

func TestValidatePackageArchive(t *testing.T) {
	service := NewDashboardService(nil)

	tests := []struct {
		name       string
		exceptions []map[string]string
		expectError bool
	}{
		{
			name: "no high priority open exceptions",
			exceptions: []map[string]string{
				{"status": "closed", "priority": "high"},
				{"status": "open", "priority": "low"},
			},
			expectError: false,
		},
		{
			name: "has high priority open exceptions",
			exceptions: []map[string]string{
				{"status": "open", "priority": "high"},
			},
			expectError: true,
		},
		{
			name: "multiple high priority open exceptions",
			exceptions: []map[string]string{
				{"status": "open", "priority": "high"},
				{"status": "open", "priority": "high"},
			},
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := service.ValidatePackageArchive(tt.exceptions)
			if tt.expectError && err == nil {
				t.Errorf("Expected error, got nil")
			}
			if !tt.expectError && err != nil {
				t.Errorf("Expected no error, got %v", err)
			}
		})
	}
}

func TestGetCloseRateBreakdown(t *testing.T) {
	service := NewDashboardService(nil)

	breakdown := service.GetCloseRateBreakdown()

	if breakdown == nil {
		t.Error("Expected breakdown to be non-nil")
	}

	if breakdown.Normal < 0 || breakdown.Exception < 0 || breakdown.Overtime < 0 || breakdown.ManualAdjust < 0 {
		t.Error("Breakdown values should not be negative")
	}

	total := breakdown.Normal + breakdown.Exception + breakdown.Overtime + breakdown.ManualAdjust
	if total != breakdown.Total {
		t.Errorf("Breakdown total mismatch: %d != %d", total, breakdown.Total)
	}
}