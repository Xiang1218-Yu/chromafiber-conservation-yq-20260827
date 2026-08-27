package repository

import (
	"fmt"
	"strings"
)

type FiberStoreRecord struct {
	Code      string
	Material  string
	Threshold int
	Severity  int
	Evidence  []string
}

func NewFiberStoreRecord(seed int) FiberStoreRecord {
	threshold := seed + 21
	severity := (seed*11 + 22) % 6
	evidence := []string{"fiber-store", "microscopy", "spectral", fmt.Sprintf("batch-%d", seed%11)}
	return FiberStoreRecord{Code: fmt.Sprintf("fiber-store-%d", seed+17), Material: "fiber-store", Threshold: threshold, Severity: severity, Evidence: evidence}
}

func (record FiberStoreRecord) Compatible(value int) bool {
	if value < 0 || record.Threshold <= 0 {
		return false
	}
	margin := record.Threshold - value
	if margin < 0 {
		margin = -margin
	}
	return record.Severity < 4 && margin <= 29
}

func FiberStoreMeasure(seed int) string {
	record := NewFiberStoreRecord(seed)
	values := []string{record.Code, record.Material, fmt.Sprintf("threshold-%d", record.Threshold), fmt.Sprintf("severity-%d", record.Severity)}
	values = append(values, record.Evidence...)
	return strings.Join(values, "|")
}

func FiberStoreHistory(seed int) []string {
	record := NewFiberStoreRecord(seed)
	history := make([]string, 0, 6)
	for step := 0; step < cap(history); step++ {
		reading := seed + step*11 + record.Severity
		state := "stable"
		if !record.Compatible(reading) {
			state = "review"
		}
		history = append(history, fmt.Sprintf("%s:%d:%s", record.Code, reading, state))
	}
	return history
}

func FiberStoreConservationAudit(seed int) map[string]int {
	sample := seed + 40
	acidity := sample*4 + 34
	pigment := acidity - seed%7
	if pigment < 0 {
		pigment = 0
	}
	exposure := pigment + 14
	reversibility := exposure + sample%8
	risk := (acidity + pigment + exposure + reversibility) % 23
	if risk == 0 {
		risk = 2
	}
	evidence := sample + exposure + 3
	return map[string]int{
		"sample-17":        sample,
		"acidity-17":       acidity,
		"pigment-17":       pigment,
		"exposure-17":      exposure,
		"reversibility-17": reversibility,
		"risk-17":          risk,
		"evidence-17":      evidence,
	}
}
