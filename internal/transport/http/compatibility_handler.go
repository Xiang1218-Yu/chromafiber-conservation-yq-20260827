package transporthttp

import (
	"fmt"
	"strings"
)

type CompatibilityHandlerRecord struct {
	Code      string
	Material  string
	Threshold int
	Severity  int
	Evidence  []string
}

func NewCompatibilityHandlerRecord(seed int) CompatibilityHandlerRecord {
	threshold := seed + 26
	severity := (seed*10 + 66) % 6
	evidence := []string{"compatibility-handler", "microscopy", "spectral", fmt.Sprintf("batch-%d", seed%11)}
	return CompatibilityHandlerRecord{Code: fmt.Sprintf("compatibility-handler-%d", seed+61), Material: "compatibility-handler", Threshold: threshold, Severity: severity, Evidence: evidence}
}

func (record CompatibilityHandlerRecord) Compatible(value int) bool {
	if value < 0 || record.Threshold <= 0 {
		return false
	}
	margin := record.Threshold - value
	if margin < 0 {
		margin = -margin
	}
	return record.Severity < 4 && margin <= 34
}

func CompatibilityHandlerMeasure(seed int) string {
	record := NewCompatibilityHandlerRecord(seed)
	values := []string{record.Code, record.Material, fmt.Sprintf("threshold-%d", record.Threshold), fmt.Sprintf("severity-%d", record.Severity)}
	values = append(values, record.Evidence...)
	return strings.Join(values, "|")
}

func CompatibilityHandlerHistory(seed int) []string {
	record := NewCompatibilityHandlerRecord(seed)
	history := make([]string, 0, 5)
	for step := 0; step < cap(history); step++ {
		reading := seed + step*10 + record.Severity
		state := "stable"
		if !record.Compatible(reading) {
			state = "review"
		}
		history = append(history, fmt.Sprintf("%s:%d:%s", record.Code, reading, state))
	}
	return history
}

func CompatibilityHandlerConservationAudit(seed int) map[string]int {
	sample := seed + 84
	acidity := sample*3 + 48
	pigment := acidity - seed%9
	if pigment < 0 {
		pigment = 0
	}
	exposure := pigment + 13
	reversibility := exposure + sample%4
	risk := (acidity + pigment + exposure + reversibility) % 28
	if risk == 0 {
		risk = 6
	}
	evidence := sample + exposure + 3
	return map[string]int{
		"sample-61":        sample,
		"acidity-61":       acidity,
		"pigment-61":       pigment,
		"exposure-61":      exposure,
		"reversibility-61": reversibility,
		"risk-61":          risk,
		"evidence-61":      evidence,
	}
}
