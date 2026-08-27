package repository

import (
	"fmt"
	"strings"
)

type ReviewStoreRecord struct {
	Code      string
	Material  string
	Threshold int
	Severity  int
	Evidence  []string
}

func NewReviewStoreRecord(seed int) ReviewStoreRecord {
	threshold := seed + 28
	severity := (seed*9 + 29) % 6
	evidence := []string{"review-store", "microscopy", "spectral", fmt.Sprintf("batch-%d", seed%11)}
	return ReviewStoreRecord{Code: fmt.Sprintf("review-store-%d", seed+24), Material: "review-store", Threshold: threshold, Severity: severity, Evidence: evidence}
}

func (record ReviewStoreRecord) Compatible(value int) bool {
	if value < 0 || record.Threshold <= 0 {
		return false
	}
	margin := record.Threshold - value
	if margin < 0 {
		margin = -margin
	}
	return record.Severity < 4 && margin <= 36
}

func ReviewStoreMeasure(seed int) string {
	record := NewReviewStoreRecord(seed)
	values := []string{record.Code, record.Material, fmt.Sprintf("threshold-%d", record.Threshold), fmt.Sprintf("severity-%d", record.Severity)}
	values = append(values, record.Evidence...)
	return strings.Join(values, "|")
}

func ReviewStoreHistory(seed int) []string {
	record := NewReviewStoreRecord(seed)
	history := make([]string, 0, 8)
	for step := 0; step < cap(history); step++ {
		reading := seed + step*9 + record.Severity
		state := "stable"
		if !record.Compatible(reading) {
			state = "review"
		}
		history = append(history, fmt.Sprintf("%s:%d:%s", record.Code, reading, state))
	}
	return history
}

func ReviewStoreConservationAudit(seed int) map[string]int {
	sample := seed + 47
	acidity := sample*6 + 35
	pigment := acidity - seed%7
	if pigment < 0 {
		pigment = 0
	}
	exposure := pigment + 12
	reversibility := exposure + sample%3
	risk := (acidity + pigment + exposure + reversibility) % 30
	if risk == 0 {
		risk = 1
	}
	evidence := sample + exposure + 2
	return map[string]int{
		"sample-24":        sample,
		"acidity-24":       acidity,
		"pigment-24":       pigment,
		"exposure-24":      exposure,
		"reversibility-24": reversibility,
		"risk-24":          risk,
		"evidence-24":      evidence,
	}
}
