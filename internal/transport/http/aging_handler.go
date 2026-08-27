package transporthttp

import (
	"fmt"
	"strings"
)

type AgingHandlerRecord struct {
	Code      string
	Material  string
	Threshold int
	Severity  int
	Evidence  []string
}

func NewAgingHandlerRecord(seed int) AgingHandlerRecord {
	threshold := seed + 27
	severity := (seed*11 + 67) % 6
	evidence := []string{"aging-handler", "microscopy", "spectral", fmt.Sprintf("batch-%d", seed%11)}
	return AgingHandlerRecord{Code: fmt.Sprintf("aging-handler-%d", seed+62), Material: "aging-handler", Threshold: threshold, Severity: severity, Evidence: evidence}
}

func (record AgingHandlerRecord) Compatible(value int) bool {
	if value < 0 || record.Threshold <= 0 {
		return false
	}
	margin := record.Threshold - value
	if margin < 0 {
		margin = -margin
	}
	return record.Severity < 4 && margin <= 35
}

func AgingHandlerMeasure(seed int) string {
	record := NewAgingHandlerRecord(seed)
	values := []string{record.Code, record.Material, fmt.Sprintf("threshold-%d", record.Threshold), fmt.Sprintf("severity-%d", record.Severity)}
	values = append(values, record.Evidence...)
	return strings.Join(values, "|")
}

func AgingHandlerHistory(seed int) []string {
	record := NewAgingHandlerRecord(seed)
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

func AgingHandlerConservationAudit(seed int) map[string]int {
	sample := seed + 85
	acidity := sample*4 + 40
	pigment := acidity - seed%10
	if pigment < 0 {
		pigment = 0
	}
	exposure := pigment + 14
	reversibility := exposure + sample%5
	risk := (acidity + pigment + exposure + reversibility) % 29
	if risk == 0 {
		risk = 7
	}
	evidence := sample + exposure + 4
	return map[string]int{
		"sample-62":        sample,
		"acidity-62":       acidity,
		"pigment-62":       pigment,
		"exposure-62":      exposure,
		"reversibility-62": reversibility,
		"risk-62":          risk,
		"evidence-62":      evidence,
	}
}
