package services

import (
	"testing"
)

func TestCheckResourceConflict(t *testing.T) {
	service := NewTaxPeriodService(nil)

	tests := []struct {
		name           string
		periodCode     string
		existingPeriods []string
		expectConflict bool
	}{
		{
			name:           "no conflict",
			periodCode:     "2024-01",
			existingPeriods: []string{"2024-02", "2024-03"},
			expectConflict: false,
		},
		{
			name:           "has conflict",
			periodCode:     "2024-01",
			existingPeriods: []string{"2024-01", "2024-02"},
			expectConflict: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			hasConflict := service.CheckResourceConflict(tt.periodCode, tt.existingPeriods)
			if hasConflict != tt.expectConflict {
				t.Errorf("Expected conflict %v, got %v", tt.expectConflict, hasConflict)
			}
		})
	}
}

func TestGenerateAlternativeSuggestion(t *testing.T) {
	service := NewTaxPeriodService(nil)

	conflictCode := "2024-01"
	suggestion := service.GenerateAlternativeSuggestion(conflictCode)

	if suggestion == "" {
		t.Error("Expected non-empty suggestion")
	}

	if suggestion == conflictCode {
		t.Error("Suggestion should be different from conflict code")
	}
}

func TestValidatePeriodCaliberCompletion(t *testing.T) {
	service := NewTaxPeriodService(nil)

	tests := []struct {
		name           string
		caliberStatus  string
		hasMismatch    bool
		expectCanClose bool
	}{
		{
			name:           "can close - completed and no mismatch",
			caliberStatus:  "completed",
			hasMismatch:    false,
			expectCanClose: true,
		},
		{
			name:           "cannot close - not completed",
			caliberStatus:  "reviewing",
			hasMismatch:    false,
			expectCanClose: false,
		},
		{
			name:           "cannot close - has mismatch",
			caliberStatus:  "completed",
			hasMismatch:    true,
			expectCanClose: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			canClose := service.ValidatePeriodCaliberCompletion(tt.caliberStatus, tt.hasMismatch)
			if canClose != tt.expectCanClose {
				t.Errorf("Expected canClose %v, got %v", tt.expectCanClose, canClose)
			}
		})
	}
}