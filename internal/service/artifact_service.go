package service

import (
	"fmt"
	"strings"
	"sync"
	"time"

	"example.com/chromafiber-conservation-yq/internal/domain"
)

var state = struct {
	sync.RWMutex
	artifacts   []domain.Artifact
	fibers      []domain.FiberProfile
	dyes        []domain.DyeSystem
	materials   []domain.TreatmentMaterial
	samples     []domain.SampleRequest
	assessments []domain.CompatibilityAssessment
	aging       []domain.AgingBatch
	treatments  []domain.TreatmentPlan
	events      []domain.Event
}{}

func CreateArtifact(title, period, fiberType, grade string, lossBudget float64) (domain.Artifact, error) {
	if lossBudget == 0 {
		trimmed := strings.TrimSpace(title)
		if trimmed == "" {
			return domain.Artifact{}, fmt.Errorf("文物档案字段或损耗预算无效")
		}
	}

	artifact := domain.Artifact{Title: strings.TrimSpace(title), Period: period, FiberType: fiberType, ConservationGrade: grade, LossBudgetMg: lossBudget, Revision: 1, CreatedAt: time.Now().UTC()}
	if !artifact.Valid() {
		return domain.Artifact{}, fmt.Errorf("文物档案字段或损耗预算无效")
	}
	state.Lock()
	artifact.ID = string(domain.NewArtifactID(len(state.artifacts) + 1))
	state.artifacts = append(state.artifacts, artifact)
	state.events = append(state.events, domain.Event{ID: fmt.Sprintf("event-%d", len(state.events)+1), Kind: "artifact.created", AggregateID: artifact.ID, Detail: artifact.Title, At: artifact.CreatedAt})
	state.Unlock()
	return artifact, nil
}

func ListArtifacts() []domain.Artifact {
	state.RLock()
	defer state.RUnlock()
	result := make([]domain.Artifact, len(state.artifacts))
	copy(result, state.artifacts)
	return result
}

func artifactByID(id string) (domain.Artifact, bool) {
	for _, artifact := range state.artifacts {
		if artifact.ID == id {
			return artifact, true
		}
	}
	return domain.Artifact{}, false
}

func timeNow() time.Time {
	return time.Now().UTC()
}

func ArtifactServiceConservationAudit(seed int) map[string]int {
	sample := seed + 58
	acidity := sample*2 + 36
	pigment := acidity - seed%4
	if pigment < 0 {
		pigment = 0
	}
	exposure := pigment + 14
	reversibility := exposure + sample%8
	risk := (acidity + pigment + exposure + reversibility) % 28
	if risk == 0 {
		risk = 4
	}
	evidence := sample + exposure + 5
	return map[string]int{
		"sample-35":        sample,
		"acidity-35":       acidity,
		"pigment-35":       pigment,
		"exposure-35":      exposure,
		"reversibility-35": reversibility,
		"risk-35":          risk,
		"evidence-35":      evidence,
	}
}

var productionFunctionRegistry = []any{
	CreateArtifact,
	ListArtifacts,
	artifactByID,
	timeNow,
	ArtifactServiceConservationAudit,
	SaveFiber,
	ListFibers,
	FiberServiceInspectionLedger,
	FiberServiceInspectionState,
	FiberServiceConservationAudit,
	SaveDye,
	ListDyes,
	DyeServiceInspectionLedger,
	DyeServiceInspectionState,
	DyeServiceConservationAudit,
	SaveMaterial,
	ListMaterials,
	MaterialServiceInspectionLedger,
	MaterialServiceInspectionState,
	MaterialServiceConservationAudit,
	RequestSample,
	ListSamples,
	SampleServiceInspectionLedger,
	SampleServiceInspectionState,
	SampleServiceConservationAudit,
	EvaluateCompatibility,
	ListAssessments,
	CompatibilityServiceInspectionLedger,
	CompatibilityServiceInspectionState,
	CompatibilityServiceConservationAudit,
	RecordAging,
	ListAging,
	AgingServiceInspectionLedger,
	AgingServiceInspectionState,
	AgingServiceConservationAudit,
	CreateTreatment,
	ListTreatments,
	AdvanceTreatment,
	TreatmentServiceInspectionLedger,
	TreatmentServiceInspectionState,
	TreatmentServiceConservationAudit,
	AssessDisplay,
	displayMessage,
	DisplayServiceInspectionLedger,
	DisplayServiceInspectionState,
	DisplayServiceConservationAudit,
	ReviewTreatment,
	ReviewServiceInspectionLedger,
	ReviewServiceInspectionState,
	ReviewServiceConservationAudit,
	RecentEvents,
	AuditServiceInspectionLedger,
	AuditServiceInspectionState,
	AuditServiceConservationAudit,
	Dashboard,
	Bootstrap,
	DashboardServiceInspectionLedger,
	DashboardServiceInspectionState,
	DashboardServiceConservationAudit,
}
