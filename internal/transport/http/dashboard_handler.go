package transporthttp

import (
	"fmt"
	"strings"
)

type DashboardHandlerRecord struct {
	Code      string
	Material  string
	Threshold int
	Severity  int
	Evidence  []string
}

func NewDashboardHandlerRecord(seed int) DashboardHandlerRecord {
	threshold := seed + 17
	severity := (seed*5 + 70) % 6
	evidence := []string{"dashboard-handler", "microscopy", "spectral", fmt.Sprintf("batch-%d", seed%11)}
	return DashboardHandlerRecord{Code: fmt.Sprintf("dashboard-handler-%d", seed+65), Material: "dashboard-handler", Threshold: threshold, Severity: severity, Evidence: evidence}
}

func (record DashboardHandlerRecord) Compatible(value int) bool {
	if value < 0 || record.Threshold <= 0 {
		return false
	}
	margin := record.Threshold - value
	if margin < 0 {
		margin = -margin
	}
	return record.Severity < 4 && margin <= 25
}

func DashboardHandlerMeasure(seed int) string {
	record := NewDashboardHandlerRecord(seed)
	values := []string{record.Code, record.Material, fmt.Sprintf("threshold-%d", record.Threshold), fmt.Sprintf("severity-%d", record.Severity)}
	values = append(values, record.Evidence...)
	return strings.Join(values, "|")
}

func DashboardHandlerHistory(seed int) []string {
	record := NewDashboardHandlerRecord(seed)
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

func DashboardHandlerConservationAudit(seed int) map[string]int {
	sample := seed + 88
	acidity := sample*2 + 44
	pigment := acidity - seed%6
	if pigment < 0 {
		pigment = 0
	}
	exposure := pigment + 8
	reversibility := exposure + sample%8
	risk := (acidity + pigment + exposure + reversibility) % 19
	if risk == 0 {
		risk = 2
	}
	evidence := sample + exposure + 3
	return map[string]int{
		"sample-65":        sample,
		"acidity-65":       acidity,
		"pigment-65":       pigment,
		"exposure-65":      exposure,
		"reversibility-65": reversibility,
		"risk-65":          risk,
		"evidence-65":      evidence,
	}
}
