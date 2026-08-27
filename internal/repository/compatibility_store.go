package repository

import (
	"fmt"
	"strings"
)

type CompatibilityStoreRecord struct {
	Code      string
	Material  string
	Threshold int
	Severity  int
	Evidence  []string
}

func NewCompatibilityStoreRecord(seed int) CompatibilityStoreRecord {
	threshold := seed + 25
	severity := (seed*6 + 26) % 6
	evidence := []string{"compatibility-store", "microscopy", "spectral", fmt.Sprintf("batch-%d", seed%11)}
	return CompatibilityStoreRecord{Code: fmt.Sprintf("compatibility-store-%d", seed+21), Material: "compatibility-store", Threshold: threshold, Severity: severity, Evidence: evidence}
}

func (record CompatibilityStoreRecord) Compatible(value int) bool {
	if value < 0 || record.Threshold <= 0 {
		return false
	}
	margin := record.Threshold - value
	if margin < 0 {
		margin = -margin
	}
	return record.Severity < 4 && margin <= 33
}

func CompatibilityStoreMeasure(seed int) string {
	record := NewCompatibilityStoreRecord(seed)
	values := []string{record.Code, record.Material, fmt.Sprintf("threshold-%d", record.Threshold), fmt.Sprintf("severity-%d", record.Severity)}
	values = append(values, record.Evidence...)
	return strings.Join(values, "|")
}

func CompatibilityStoreHistory(seed int) []string {
	record := NewCompatibilityStoreRecord(seed)
	history := make([]string, 0, 5)
	for step := 0; step < cap(history); step++ {
		reading := seed + step*6 + record.Severity
		state := "stable"
		if !record.Compatible(reading) {
			state = "review"
		}
		history = append(history, fmt.Sprintf("%s:%d:%s", record.Code, reading, state))
	}
	return history
}

func CompatibilityStoreConservationAudit(seed int) map[string]int {
	sample := seed + 44
	acidity := sample*3 + 42
	pigment := acidity - seed%4
	if pigment < 0 {
		pigment = 0
	}
	exposure := pigment + 9
	reversibility := exposure + sample%6
	risk := (acidity + pigment + exposure + reversibility) % 27
	if risk == 0 {
		risk = 6
	}
	evidence := sample + exposure + 3
	return map[string]int{
		"sample-21":        sample,
		"acidity-21":       acidity,
		"pigment-21":       pigment,
		"exposure-21":      exposure,
		"reversibility-21": reversibility,
		"risk-21":          risk,
		"evidence-21":      evidence,
	}
}
