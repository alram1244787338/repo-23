package services

import (
	"testing"
	"time"
)

func TestGenerateHighPriorityException(t *testing.T) {
	service := NewExceptionService(nil)

	missingDays := 10
	threshold := 7

	shouldGenerate := service.ShouldGenerateHighPriorityException(missingDays, threshold)

	if !shouldGenerate {
		t.Error("Expected to generate high priority exception for missing days above threshold")
	}
}

func TestShouldNotGenerateExceptionBelowThreshold(t *testing.T) {
	service := NewExceptionService(nil)

	missingDays := 5
	threshold := 7

	shouldGenerate := service.ShouldGenerateHighPriorityException(missingDays, threshold)

	if shouldGenerate {
		t.Error("Should not generate exception for missing days below threshold")
	}
}

func TestCalculateExceptionDuration(t *testing.T) {
	service := NewExceptionService(nil)

	startTime := time.Now().Add(-24 * time.Hour * 5)
	duration := service.CalculateExceptionDuration(startTime)

	if duration != 5 {
		t.Errorf("Expected duration 5 days, got %d", duration)
	}
}

func TestGetExceptionTypeDescription(t *testing.T) {
	service := NewExceptionService(nil)

	tests := []struct {
		exceptionType string
		expected      string
	}{
		{"attachment_missing", "附件缺失"},
		{"period_mismatch", "期间错配"},
		{"caliber_conflict", "口径冲突"},
		{"data_error", "数据错误"},
	}

	for _, tt := range tests {
		desc := service.GetExceptionTypeDescription(tt.exceptionType)
		if desc != tt.expected {
			t.Errorf("For type %s, expected %s, got %s", tt.exceptionType, tt.expected, desc)
		}
	}
}