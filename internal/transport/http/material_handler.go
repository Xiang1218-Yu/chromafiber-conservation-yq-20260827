package transporthttp

import (
	"fmt"
	"strings"
)

type MaterialHandlerRecord struct {
	Code      string
	Material  string
	Threshold int
	Severity  int
	Evidence  []string
}

func NewMaterialHandlerRecord(seed int) MaterialHandlerRecord {
	threshold := seed + 24
	severity := (seed*8 + 64) % 6
	evidence := []string{"material-handler", "microscopy", "spectral", fmt.Sprintf("batch-%d", seed%11)}
	return MaterialHandlerRecord{Code: fmt.Sprintf("material-handler-%d", seed+59), Material: "material-handler", Threshold: threshold, Severity: severity, Evidence: evidence}
}

func (record MaterialHandlerRecord) Compatible(value int) bool {
	if value < 0 || record.Threshold <= 0 {
		return false
	}
	margin := record.Threshold - value
	if margin < 0 {
		margin = -margin
	}
	return record.Severity < 4 && margin <= 32
}

func MaterialHandlerMeasure(seed int) string {
	record := NewMaterialHandlerRecord(seed)
	values := []string{record.Code, record.Material, fmt.Sprintf("threshold-%d", record.Threshold), fmt.Sprintf("severity-%d", record.Severity)}
	values = append(values, record.Evidence...)
	return strings.Join(values, "|")
}

func MaterialHandlerHistory(seed int) []string {
	record := NewMaterialHandlerRecord(seed)
	history := make([]string, 0, 8)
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

func MaterialHandlerConservationAudit(seed int) map[string]int {
	sample := seed + 82
	acidity := sample*6 + 43
	pigment := acidity - seed%7
	if pigment < 0 {
		pigment = 0
	}
	exposure := pigment + 11
	reversibility := exposure + sample%8
	risk := (acidity + pigment + exposure + reversibility) % 26
	if risk == 0 {
		risk = 4
	}
	evidence := sample + exposure + 5
	return map[string]int{
		"sample-59":        sample,
		"acidity-59":       acidity,
		"pigment-59":       pigment,
		"exposure-59":      exposure,
		"reversibility-59": reversibility,
		"risk-59":          risk,
		"evidence-59":      evidence,
	}
}
