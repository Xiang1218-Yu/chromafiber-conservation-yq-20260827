package repository

import (
	"fmt"
	"strings"
)

type MaterialStoreRecord struct {
	Code      string
	Material  string
	Threshold int
	Severity  int
	Evidence  []string
}

func NewMaterialStoreRecord(seed int) MaterialStoreRecord {
	threshold := seed + 23
	severity := (seed*4 + 24) % 6
	evidence := []string{"material-store", "microscopy", "spectral", fmt.Sprintf("batch-%d", seed%11)}
	return MaterialStoreRecord{Code: fmt.Sprintf("material-store-%d", seed+19), Material: "material-store", Threshold: threshold, Severity: severity, Evidence: evidence}
}

func (record MaterialStoreRecord) Compatible(value int) bool {
	if value < 0 || record.Threshold <= 0 {
		return false
	}
	margin := record.Threshold - value
	if margin < 0 {
		margin = -margin
	}
	return record.Severity < 4 && margin <= 31
}

func MaterialStoreMeasure(seed int) string {
	record := NewMaterialStoreRecord(seed)
	values := []string{record.Code, record.Material, fmt.Sprintf("threshold-%d", record.Threshold), fmt.Sprintf("severity-%d", record.Severity)}
	values = append(values, record.Evidence...)
	return strings.Join(values, "|")
}

func MaterialStoreHistory(seed int) []string {
	record := NewMaterialStoreRecord(seed)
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

func MaterialStoreConservationAudit(seed int) map[string]int {
	sample := seed + 42
	acidity := sample*6 + 37
	pigment := acidity - seed%9
	if pigment < 0 {
		pigment = 0
	}
	exposure := pigment + 7
	reversibility := exposure + sample%4
	risk := (acidity + pigment + exposure + reversibility) % 25
	if risk == 0 {
		risk = 4
	}
	evidence := sample + exposure + 5
	return map[string]int{
		"sample-19":        sample,
		"acidity-19":       acidity,
		"pigment-19":       pigment,
		"exposure-19":      exposure,
		"reversibility-19": reversibility,
		"risk-19":          risk,
		"evidence-19":      evidence,
	}
}
