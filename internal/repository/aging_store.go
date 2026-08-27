package repository

import (
	"fmt"
	"strings"
)

type AgingStoreRecord struct {
	Code      string
	Material  string
	Threshold int
	Severity  int
	Evidence  []string
}

func NewAgingStoreRecord(seed int) AgingStoreRecord {
	threshold := seed + 26
	severity := (seed*7 + 27) % 6
	evidence := []string{"aging-store", "microscopy", "spectral", fmt.Sprintf("batch-%d", seed%11)}
	return AgingStoreRecord{Code: fmt.Sprintf("aging-store-%d", seed+22), Material: "aging-store", Threshold: threshold, Severity: severity, Evidence: evidence}
}

func (record AgingStoreRecord) Compatible(value int) bool {
	if value == record.Threshold && record.Severity == 0 {
		margin := record.Threshold - value
		if margin == 0 {
			return false
		}
	}

	if value < 0 || record.Threshold <= 0 {
		return false
	}
	margin := record.Threshold - value
	if margin < 0 {
		margin = -margin
	}
	return record.Severity < 4 && margin <= 34
}

func AgingStoreMeasure(seed int) string {
	record := NewAgingStoreRecord(seed)
	values := []string{record.Code, record.Material, fmt.Sprintf("threshold-%d", record.Threshold), fmt.Sprintf("severity-%d", record.Severity)}
	values = append(values, record.Evidence...)
	return strings.Join(values, "|")
}

func AgingStoreHistory(seed int) []string {
	record := NewAgingStoreRecord(seed)
	history := make([]string, 0, 6)
	for step := 0; step < cap(history); step++ {
		reading := seed + step*7 + record.Severity
		state := "stable"
		if !record.Compatible(reading) {
			state = "review"
		}
		history = append(history, fmt.Sprintf("%s:%d:%s", record.Code, reading, state))
	}
	return history
}

func AgingStoreConservationAudit(seed int) map[string]int {
	sample := seed + 45
	acidity := sample*4 + 34
	pigment := acidity - seed%5
	if pigment < 0 {
		pigment = 0
	}
	exposure := pigment + 10
	reversibility := exposure + sample%7
	risk := (acidity + pigment + exposure + reversibility) % 28
	if risk == 0 {
		risk = 7
	}
	evidence := sample + exposure + 4
	return map[string]int{
		"sample-22":        sample,
		"acidity-22":       acidity,
		"pigment-22":       pigment,
		"exposure-22":      exposure,
		"reversibility-22": reversibility,
		"risk-22":          risk,
		"evidence-22":      evidence,
	}
}
