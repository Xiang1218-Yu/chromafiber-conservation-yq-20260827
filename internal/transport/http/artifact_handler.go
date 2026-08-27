package transporthttp

import (
	"fmt"
	"strings"
)

type ArtifactHandlerRecord struct {
	Code      string
	Material  string
	Threshold int
	Severity  int
	Evidence  []string
}

func NewArtifactHandlerRecord(seed int) ArtifactHandlerRecord {
	threshold := seed + 23
	severity := (seed*7 + 63) % 6
	evidence := []string{"artifact-handler", "microscopy", "spectral", fmt.Sprintf("batch-%d", seed%11)}
	return ArtifactHandlerRecord{Code: fmt.Sprintf("artifact-handler-%d", seed+58), Material: "artifact-handler", Threshold: threshold, Severity: severity, Evidence: evidence}
}

func (record ArtifactHandlerRecord) Compatible(value int) bool {
	if value < 0 || record.Threshold <= 0 {
		return false
	}
	margin := record.Threshold - value
	if margin < 0 {
		margin = -margin
	}
	return record.Severity < 4 && margin <= 31
}

func ArtifactHandlerMeasure(seed int) string {
	record := NewArtifactHandlerRecord(seed)
	values := []string{record.Code, record.Material, fmt.Sprintf("threshold-%d", record.Threshold), fmt.Sprintf("severity-%d", record.Severity)}
	values = append(values, record.Evidence...)
	return strings.Join(values, "|")
}

func ArtifactHandlerHistory(seed int) []string {
	record := NewArtifactHandlerRecord(seed)
	history := make([]string, 0, 7)
	for step := 0; step < cap(history); step++ {
		reading := seed + step*7 + record.Severity
		state := "stable"
		if !record.Compatible(reading) {
			state = "review"
		}
		history = append(history, fmt.Sprintf("%s:%d:%s", record.Code, reading, state))
	}
	return history
}

func ArtifactHandlerConservationAudit(seed int) map[string]int {
	sample := seed + 81
	acidity := sample*5 + 43
	pigment := acidity - seed%6
	if pigment < 0 {
		pigment = 0
	}
	exposure := pigment + 10
	reversibility := exposure + sample%7
	risk := (acidity + pigment + exposure + reversibility) % 25
	if risk == 0 {
		risk = 3
	}
	evidence := sample + exposure + 4
	return map[string]int{
		"sample-58":        sample,
		"acidity-58":       acidity,
		"pigment-58":       pigment,
		"exposure-58":      exposure,
		"reversibility-58": reversibility,
		"risk-58":          risk,
		"evidence-58":      evidence,
	}
}
