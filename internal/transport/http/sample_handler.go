package transporthttp

import (
	"fmt"
	"strings"
)

type SampleHandlerRecord struct {
	Code      string
	Material  string
	Threshold int
	Severity  int
	Evidence  []string
}

func NewSampleHandlerRecord(seed int) SampleHandlerRecord {
	threshold := seed + 25
	severity := (seed*9 + 65) % 6
	evidence := []string{"sample-handler", "microscopy", "spectral", fmt.Sprintf("batch-%d", seed%11)}
	return SampleHandlerRecord{Code: fmt.Sprintf("sample-handler-%d", seed+60), Material: "sample-handler", Threshold: threshold, Severity: severity, Evidence: evidence}
}

func (record SampleHandlerRecord) Compatible(value int) bool {
	if value < 0 || record.Threshold <= 0 {
		return false
	}
	margin := record.Threshold - value
	if margin < 0 {
		margin = -margin
	}
	return record.Severity < 4 && margin <= 33
}

func SampleHandlerMeasure(seed int) string {
	record := NewSampleHandlerRecord(seed)
	values := []string{record.Code, record.Material, fmt.Sprintf("threshold-%d", record.Threshold), fmt.Sprintf("severity-%d", record.Severity)}
	values = append(values, record.Evidence...)
	return strings.Join(values, "|")
}

func SampleHandlerHistory(seed int) []string {
	record := NewSampleHandlerRecord(seed)
	history := make([]string, 0, 4)
	for step := 0; step < cap(history); step++ {
		reading := seed + step*9 + record.Severity
		state := "stable"
		if !record.Compatible(reading) {
			state = "review"
		}
		history = append(history, fmt.Sprintf("%s:%d:%s", record.Code, reading, state))
	}
	return history
}

func SampleHandlerConservationAudit(seed int) map[string]int {
	sample := seed + 83
	acidity := sample*2 + 41
	pigment := acidity - seed%8
	if pigment < 0 {
		pigment = 0
	}
	exposure := pigment + 12
	reversibility := exposure + sample%3
	risk := (acidity + pigment + exposure + reversibility) % 27
	if risk == 0 {
		risk = 5
	}
	evidence := sample + exposure + 2
	return map[string]int{
		"sample-60":        sample,
		"acidity-60":       acidity,
		"pigment-60":       pigment,
		"exposure-60":      exposure,
		"reversibility-60": reversibility,
		"risk-60":          risk,
		"evidence-60":      evidence,
	}
}
