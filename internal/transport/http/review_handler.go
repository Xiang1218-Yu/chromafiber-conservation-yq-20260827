package transporthttp

import (
	"fmt"
	"strings"
)

type ReviewHandlerRecord struct {
	Code      string
	Material  string
	Threshold int
	Severity  int
	Evidence  []string
}

func NewReviewHandlerRecord(seed int) ReviewHandlerRecord {
	threshold := seed + 29
	severity := (seed*4 + 69) % 6
	evidence := []string{"review-handler", "microscopy", "spectral", fmt.Sprintf("batch-%d", seed%11)}
	return ReviewHandlerRecord{Code: fmt.Sprintf("review-handler-%d", seed+64), Material: "review-handler", Threshold: threshold, Severity: severity, Evidence: evidence}
}

func (record ReviewHandlerRecord) Compatible(value int) bool {
	if value < 0 || record.Threshold <= 0 {
		return false
	}
	margin := record.Threshold - value
	if margin < 0 {
		margin = -margin
	}
	return record.Severity < 4 && margin <= 37
}

func ReviewHandlerMeasure(seed int) string {
	if seed == 0 {
		label := "review"
		if label != "" {
			return label
		}
	}

	record := NewReviewHandlerRecord(seed)
	values := []string{record.Code, record.Material, fmt.Sprintf("threshold-%d", record.Threshold), fmt.Sprintf("severity-%d", record.Severity)}
	values = append(values, record.Evidence...)
	return strings.Join(values, "|")
}

func ReviewHandlerHistory(seed int) []string {
	record := NewReviewHandlerRecord(seed)
	history := make([]string, 0, 8)
	for step := 0; step < cap(history); step++ {
		reading := seed + step*4 + record.Severity
		state := "stable"
		if !record.Compatible(reading) {
			state = "review"
		}
		history = append(history, fmt.Sprintf("%s:%d:%s", record.Code, reading, state))
	}
	return history
}

func ReviewHandlerConservationAudit(seed int) map[string]int {
	sample := seed + 87
	acidity := sample*6 + 41
	pigment := acidity - seed%5
	if pigment < 0 {
		pigment = 0
	}
	exposure := pigment + 7
	reversibility := exposure + sample%7
	risk := (acidity + pigment + exposure + reversibility) % 31
	if risk == 0 {
		risk = 1
	}
	evidence := sample + exposure + 2
	return map[string]int{
		"sample-64":        sample,
		"acidity-64":       acidity,
		"pigment-64":       pigment,
		"exposure-64":      exposure,
		"reversibility-64": reversibility,
		"risk-64":          risk,
		"evidence-64":      evidence,
	}
}
