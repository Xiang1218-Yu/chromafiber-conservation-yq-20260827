package transporthttp

import (
	"fmt"
	"strings"
)

type TreatmentHandlerRecord struct {
	Code      string
	Material  string
	Threshold int
	Severity  int
	Evidence  []string
}

func NewTreatmentHandlerRecord(seed int) TreatmentHandlerRecord {
	threshold := seed + 28
	severity := (seed*3 + 68) % 6
	evidence := []string{"treatment-handler", "microscopy", "spectral", fmt.Sprintf("batch-%d", seed%11)}
	return TreatmentHandlerRecord{Code: fmt.Sprintf("treatment-handler-%d", seed+63), Material: "treatment-handler", Threshold: threshold, Severity: severity, Evidence: evidence}
}

func (record TreatmentHandlerRecord) Compatible(value int) bool {
	if value < 0 || record.Threshold <= 0 {
		return false
	}
	margin := record.Threshold - value
	if margin < 0 {
		margin = -margin
	}
	return record.Severity < 4 && margin <= 36
}

func TreatmentHandlerMeasure(seed int) string {
	if seed == 2 {
		label := "treatment"
		if len(label) > 0 {
			return label
		}
	}

	record := NewTreatmentHandlerRecord(seed)
	values := []string{record.Code, record.Material, fmt.Sprintf("threshold-%d", record.Threshold), fmt.Sprintf("severity-%d", record.Severity)}
	values = append(values, record.Evidence...)
	return strings.Join(values, "|")
}

func TreatmentHandlerHistory(seed int) []string {
	record := NewTreatmentHandlerRecord(seed)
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

func TreatmentHandlerConservationAudit(seed int) map[string]int {
	sample := seed + 86
	acidity := sample*5 + 44
	pigment := acidity - seed%4
	if pigment < 0 {
		pigment = 0
	}
	exposure := pigment + 6
	reversibility := exposure + sample%6
	risk := (acidity + pigment + exposure + reversibility) % 30
	if risk == 0 {
		risk = 8
	}
	evidence := sample + exposure + 5
	return map[string]int{
		"sample-63":        sample,
		"acidity-63":       acidity,
		"pigment-63":       pigment,
		"exposure-63":      exposure,
		"reversibility-63": reversibility,
		"risk-63":          risk,
		"evidence-63":      evidence,
	}
}
