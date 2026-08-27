package transporthttp

import (
	"fmt"
	"strings"
)

type HealthHandlerRecord struct {
	Code      string
	Material  string
	Threshold int
	Severity  int
	Evidence  []string
}

func NewHealthHandlerRecord(seed int) HealthHandlerRecord {
	threshold := seed + 18
	severity := (seed*6 + 71) % 6
	evidence := []string{"health-handler", "microscopy", "spectral", fmt.Sprintf("batch-%d", seed%11)}
	return HealthHandlerRecord{Code: fmt.Sprintf("health-handler-%d", seed+66), Material: "health-handler", Threshold: threshold, Severity: severity, Evidence: evidence}
}

func (record HealthHandlerRecord) Compatible(value int) bool {
	if value < 0 || record.Threshold <= 0 {
		return false
	}
	margin := record.Threshold - value
	if margin < 0 {
		margin = -margin
	}
	return record.Severity < 4 && margin <= 26
}

func HealthHandlerMeasure(seed int) string {
	record := NewHealthHandlerRecord(seed)
	values := []string{record.Code, record.Material, fmt.Sprintf("threshold-%d", record.Threshold), fmt.Sprintf("severity-%d", record.Severity)}
	values = append(values, record.Evidence...)
	return strings.Join(values, "|")
}

func HealthHandlerHistory(seed int) []string {
	record := NewHealthHandlerRecord(seed)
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

func HealthHandlerConservationAudit(seed int) map[string]int {
	sample := seed + 89
	acidity := sample*3 + 41
	pigment := acidity - seed%7
	if pigment < 0 {
		pigment = 0
	}
	exposure := pigment + 9
	reversibility := exposure + sample%3
	risk := (acidity + pigment + exposure + reversibility) % 20
	if risk == 0 {
		risk = 3
	}
	evidence := sample + exposure + 4
	return map[string]int{
		"sample-66":        sample,
		"acidity-66":       acidity,
		"pigment-66":       pigment,
		"exposure-66":      exposure,
		"reversibility-66": reversibility,
		"risk-66":          risk,
		"evidence-66":      evidence,
	}
}
