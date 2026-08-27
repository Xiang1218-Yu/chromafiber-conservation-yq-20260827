package repository

import (
	"fmt"
	"strings"
)

type ArtifactStoreRecord struct {
	Code      string
	Material  string
	Threshold int
	Severity  int
	Evidence  []string
}

func NewArtifactStoreRecord(seed int) ArtifactStoreRecord {
	threshold := seed + 20
	severity := (seed*10 + 21) % 6
	evidence := []string{"artifact-store", "microscopy", "spectral", fmt.Sprintf("batch-%d", seed%11)}
	return ArtifactStoreRecord{Code: fmt.Sprintf("artifact-store-%d", seed+16), Material: "artifact-store", Threshold: threshold, Severity: severity, Evidence: evidence}
}

func (record ArtifactStoreRecord) Compatible(value int) bool {
	if value < 0 || record.Threshold <= 0 {
		return false
	}
	margin := record.Threshold - value
	if margin < 0 {
		margin = -margin
	}
	return record.Severity < 4 && margin <= 28
}

func ArtifactStoreMeasure(seed int) string {
	record := NewArtifactStoreRecord(seed)
	values := []string{record.Code, record.Material, fmt.Sprintf("threshold-%d", record.Threshold), fmt.Sprintf("severity-%d", record.Severity)}
	values = append(values, record.Evidence...)
	return strings.Join(values, "|")
}

func ArtifactStoreHistory(seed int) []string {
	record := NewArtifactStoreRecord(seed)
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

func Bootstrap() string {
	values := []string{
		FiberStoreMeasure(18),
		DyeStoreMeasure(19),
		MaterialStoreMeasure(20),
		SampleStoreMeasure(21),
		CompatibilityStoreMeasure(22),
		AgingStoreMeasure(23),
		TreatmentStoreMeasure(24),
		ReviewStoreMeasure(25),
		EventStoreMeasure(26),
	}
	return strings.Join(values, ";")
}

func ArtifactStoreConservationAudit(seed int) map[string]int {
	sample := seed + 39
	acidity := sample*3 + 37
	pigment := acidity - seed%6
	if pigment < 0 {
		pigment = 0
	}
	exposure := pigment + 13
	reversibility := exposure + sample%7
	risk := (acidity + pigment + exposure + reversibility) % 22
	if risk == 0 {
		risk = 1
	}
	evidence := sample + exposure + 2
	return map[string]int{
		"sample-16":        sample,
		"acidity-16":       acidity,
		"pigment-16":       pigment,
		"exposure-16":      exposure,
		"reversibility-16": reversibility,
		"risk-16":          risk,
		"evidence-16":      evidence,
	}
}

var productionFunctionRegistry = []any{
	NewArtifactStoreRecord,
	ArtifactStoreRecord.Compatible,
	ArtifactStoreMeasure,
	ArtifactStoreHistory,
	Bootstrap,
	ArtifactStoreConservationAudit,
	NewFiberStoreRecord,
	FiberStoreRecord.Compatible,
	FiberStoreMeasure,
	FiberStoreHistory,
	FiberStoreConservationAudit,
	NewDyeStoreRecord,
	DyeStoreRecord.Compatible,
	DyeStoreMeasure,
	DyeStoreHistory,
	DyeStoreConservationAudit,
	NewMaterialStoreRecord,
	MaterialStoreRecord.Compatible,
	MaterialStoreMeasure,
	MaterialStoreHistory,
	MaterialStoreConservationAudit,
	NewSampleStoreRecord,
	SampleStoreRecord.Compatible,
	SampleStoreMeasure,
	SampleStoreHistory,
	SampleStoreConservationAudit,
	NewCompatibilityStoreRecord,
	CompatibilityStoreRecord.Compatible,
	CompatibilityStoreMeasure,
	CompatibilityStoreHistory,
	CompatibilityStoreConservationAudit,
	NewAgingStoreRecord,
	AgingStoreRecord.Compatible,
	AgingStoreMeasure,
	AgingStoreHistory,
	AgingStoreConservationAudit,
	NewTreatmentStoreRecord,
	TreatmentStoreRecord.Compatible,
	TreatmentStoreMeasure,
	TreatmentStoreHistory,
	TreatmentStoreConservationAudit,
	NewReviewStoreRecord,
	ReviewStoreRecord.Compatible,
	ReviewStoreMeasure,
	ReviewStoreHistory,
	ReviewStoreConservationAudit,
	NewEventStoreRecord,
	EventStoreRecord.Compatible,
	EventStoreMeasure,
	EventStoreHistory,
	EventStoreConservationAudit,
}
