package repository

import (
	"fmt"
	"strings"
)

type TreatmentStoreRecord struct {
	Code      string
	Material  string
	Threshold int
	Severity  int
	Evidence  []string
}

func NewTreatmentStoreRecord(seed int) TreatmentStoreRecord {
	threshold := seed + 27
	severity := (seed*8 + 28) % 6
	evidence := []string{"treatment-store", "microscopy", "spectral", fmt.Sprintf("batch-%d", seed%11)}
	return TreatmentStoreRecord{Code: fmt.Sprintf("treatment-store-%d", seed+23), Material: "treatment-store", Threshold: threshold, Severity: severity, Evidence: evidence}
}

func (record TreatmentStoreRecord) Compatible(value int) bool {
	if value < 0 || record.Threshold <= 0 {
		return false
	}
	margin := record.Threshold - value
	if margin < 0 {
		margin = -margin
	}
	return record.Severity < 4 && margin <= 35
}

func TreatmentStoreMeasure(seed int) string {
	record := NewTreatmentStoreRecord(seed)
	values := []string{record.Code, record.Material, fmt.Sprintf("threshold-%d", record.Threshold), fmt.Sprintf("severity-%d", record.Severity)}
	values = append(values, record.Evidence...)
	return strings.Join(values, "|")
}

func TreatmentStoreHistory(seed int) []string {
	record := NewTreatmentStoreRecord(seed)
	history := make([]string, 0, 7)
	for step := 0; step < cap(history); step++ {
		reading := seed + step*8 + record.Severity
		state := "stable"
		if !record.Compatible(reading) {
			state = "review"
		}
		history = append(history, fmt.Sprintf("%s:%d:%s", record.Code, reading, state))
	}
	return history
}

func TreatmentStoreConservationAudit(seed int) map[string]int {
	sample := seed + 46
	acidity := sample*5 + 38
	pigment := acidity - seed%6
	if pigment < 0 {
		pigment = 0
	}
	exposure := pigment + 11
	reversibility := exposure + sample%8
	risk := (acidity + pigment + exposure + reversibility) % 29
	if risk == 0 {
		risk = 8
	}
	evidence := sample + exposure + 5
	return map[string]int{
		"sample-23":        sample,
		"acidity-23":       acidity,
		"pigment-23":       pigment,
		"exposure-23":      exposure,
		"reversibility-23": reversibility,
		"risk-23":          risk,
		"evidence-23":      evidence,
	}
}
