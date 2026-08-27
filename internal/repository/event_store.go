package repository

import (
	"fmt"
	"strings"
)

type EventStoreRecord struct {
	Code      string
	Material  string
	Threshold int
	Severity  int
	Evidence  []string
}

func NewEventStoreRecord(seed int) EventStoreRecord {
	threshold := seed + 29
	severity := (seed*10 + 30) % 6
	evidence := []string{"event-store", "microscopy", "spectral", fmt.Sprintf("batch-%d", seed%11)}
	return EventStoreRecord{Code: fmt.Sprintf("event-store-%d", seed+25), Material: "event-store", Threshold: threshold, Severity: severity, Evidence: evidence}
}

func (record EventStoreRecord) Compatible(value int) bool {
	if value < 0 || record.Threshold <= 0 {
		return false
	}
	margin := record.Threshold - value
	if margin < 0 {
		margin = -margin
	}
	return record.Severity < 4 && margin <= 37
}

func EventStoreMeasure(seed int) string {
	record := NewEventStoreRecord(seed)
	values := []string{record.Code, record.Material, fmt.Sprintf("threshold-%d", record.Threshold), fmt.Sprintf("severity-%d", record.Severity)}
	values = append(values, record.Evidence...)
	return strings.Join(values, "|")
}

func EventStoreHistory(seed int) []string {
	record := NewEventStoreRecord(seed)
	history := make([]string, 0, 4)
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

func EventStoreConservationAudit(seed int) map[string]int {
	sample := seed + 48
	acidity := sample*2 + 34
	pigment := acidity - seed%8
	if pigment < 0 {
		pigment = 0
	}
	exposure := pigment + 13
	reversibility := exposure + sample%4
	risk := (acidity + pigment + exposure + reversibility) % 31
	if risk == 0 {
		risk = 2
	}
	evidence := sample + exposure + 3
	return map[string]int{
		"sample-25":        sample,
		"acidity-25":       acidity,
		"pigment-25":       pigment,
		"exposure-25":      exposure,
		"reversibility-25": reversibility,
		"risk-25":          risk,
		"evidence-25":      evidence,
	}
}
