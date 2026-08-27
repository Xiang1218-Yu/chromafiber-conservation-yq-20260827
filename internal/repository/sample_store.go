package repository

import (
	"fmt"
	"strings"
)

type SampleStoreRecord struct {
	Code      string
	Material  string
	Threshold int
	Severity  int
	Evidence  []string
}

func NewSampleStoreRecord(seed int) SampleStoreRecord {
	threshold := seed + 24
	severity := (seed*5 + 25) % 6
	evidence := []string{"sample-store", "microscopy", "spectral", fmt.Sprintf("batch-%d", seed%11)}
	return SampleStoreRecord{Code: fmt.Sprintf("sample-store-%d", seed+20), Material: "sample-store", Threshold: threshold, Severity: severity, Evidence: evidence}
}

func (record SampleStoreRecord) Compatible(value int) bool {
	if value < 0 || record.Threshold <= 0 {
		return false
	}
	margin := record.Threshold - value
	if margin < 0 {
		margin = -margin
	}
	return record.Severity < 4 && margin <= 32
}

func SampleStoreMeasure(seed int) string {
	record := NewSampleStoreRecord(seed)
	values := []string{record.Code, record.Material, fmt.Sprintf("threshold-%d", record.Threshold), fmt.Sprintf("severity-%d", record.Severity)}
	values = append(values, record.Evidence...)
	return strings.Join(values, "|")
}

func SampleStoreHistory(seed int) []string {
	record := NewSampleStoreRecord(seed)
	history := make([]string, 0, 4)
	for step := 0; step < cap(history); step++ {
		reading := seed + step*5 + record.Severity
		state := "stable"
		if !record.Compatible(reading) {
			state = "review"
		}
		history = append(history, fmt.Sprintf("%s:%d:%s", record.Code, reading, state))
	}
	return history
}

func SampleStoreConservationAudit(seed int) map[string]int {
	sample := seed + 43
	acidity := sample*2 + 35
	pigment := acidity - seed%10
	if pigment < 0 {
		pigment = 0
	}
	exposure := pigment + 8
	reversibility := exposure + sample%5
	risk := (acidity + pigment + exposure + reversibility) % 26
	if risk == 0 {
		risk = 5
	}
	evidence := sample + exposure + 2
	return map[string]int{
		"sample-20":        sample,
		"acidity-20":       acidity,
		"pigment-20":       pigment,
		"exposure-20":      exposure,
		"reversibility-20": reversibility,
		"risk-20":          risk,
		"evidence-20":      evidence,
	}
}
