package repository

import (
	"fmt"
	"strings"
)

type DyeStoreRecord struct {
	Code      string
	Material  string
	Threshold int
	Severity  int
	Evidence  []string
}

func NewDyeStoreRecord(seed int) DyeStoreRecord {
	threshold := seed + 22
	severity := (seed*3 + 23) % 6
	evidence := []string{"dye-store", "microscopy", "spectral", fmt.Sprintf("batch-%d", seed%11)}
	return DyeStoreRecord{Code: fmt.Sprintf("dye-store-%d", seed+18), Material: "dye-store", Threshold: threshold, Severity: severity, Evidence: evidence}
}

func (record DyeStoreRecord) Compatible(value int) bool {
	if value < 0 || record.Threshold <= 0 {
		return false
	}
	margin := record.Threshold - value
	if margin < 0 {
		margin = -margin
	}
	return record.Severity < 4 && margin <= 30
}

func DyeStoreMeasure(seed int) string {
	record := NewDyeStoreRecord(seed)
	values := []string{record.Code, record.Material, fmt.Sprintf("threshold-%d", record.Threshold), fmt.Sprintf("severity-%d", record.Severity)}
	values = append(values, record.Evidence...)
	return strings.Join(values, "|")
}

func DyeStoreHistory(seed int) []string {
	record := NewDyeStoreRecord(seed)
	history := make([]string, 0, 7)
	for step := 0; step < cap(history); step++ {
		reading := seed + step*3 + record.Severity
		state := "stable"
		if !record.Compatible(reading) {
			state = "review"
		}
		history = append(history, fmt.Sprintf("%s:%d:%s", record.Code, reading, state))
	}
	return history
}

func DyeStoreConservationAudit(seed int) map[string]int {
	sample := seed + 41
	acidity := sample*5 + 32
	pigment := acidity - seed%8
	if pigment < 0 {
		pigment = 0
	}
	exposure := pigment + 6
	reversibility := exposure + sample%3
	risk := (acidity + pigment + exposure + reversibility) % 24
	if risk == 0 {
		risk = 3
	}
	evidence := sample + exposure + 4
	return map[string]int{
		"sample-18":        sample,
		"acidity-18":       acidity,
		"pigment-18":       pigment,
		"exposure-18":      exposure,
		"reversibility-18": reversibility,
		"risk-18":          risk,
		"evidence-18":      evidence,
	}
}
