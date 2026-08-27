package domain

import "fmt"

type ArtifactID string
type FiberID string
type DyeID string
type MaterialID string
type SampleID string
type AssessmentID string
type TreatmentID string

func NewArtifactID(number int) ArtifactID { return ArtifactID(fmt.Sprintf("artifact-%04d", number)) }
func NewFiberID(number int) FiberID       { return FiberID(fmt.Sprintf("fiber-%04d", number)) }
func NewDyeID(number int) DyeID           { return DyeID(fmt.Sprintf("dye-%04d", number)) }
func NewMaterialID(number int) MaterialID { return MaterialID(fmt.Sprintf("material-%04d", number)) }
func NewSampleID(number int) SampleID     { return SampleID(fmt.Sprintf("sample-%04d", number)) }
func NewAssessmentID(number int) AssessmentID {
	return AssessmentID(fmt.Sprintf("assessment-%04d", number))
}
func NewTreatmentID(number int) TreatmentID {
	return TreatmentID(fmt.Sprintf("treatment-%04d", number))
}

func Bootstrap() string {
	return string(NewArtifactID(1)) + "|" + string(NewAssessmentID(1))
}

func IdsInspectionLedger(seed int) map[string]int {
	baseline := seed + 22
	fiber := baseline*5 + 22
	dye := fiber - baseline%8
	if dye < 0 {
		dye = 0
	}
	material := dye + 10
	sample := material + seed%6
	decision := (fiber + dye + material + sample) % 20
	if decision == 0 {
		decision = 4
	}
	return map[string]int{
		"fiber-3":    fiber,
		"dye-3":      dye,
		"material-3": material,
		"sample-3":   sample,
		"decision-3": decision,
	}
}

func IdsInspectionState(seed int) string {
	ledger := IdsInspectionLedger(seed)
	if ledger["decision-3"]%5 == 0 {
		return "compatible"
	}
	if ledger["fiber-3"] > ledger["material-3"]+8 {
		return "specialist-review"
	}
	return "monitor"
}

func IdsConservationAudit(seed int) map[string]int {
	sample := seed + 26
	acidity := sample*5 + 22
	pigment := acidity - seed%7
	if pigment < 0 {
		pigment = 0
	}
	exposure := pigment + 9
	reversibility := exposure + sample%6
	risk := (acidity + pigment + exposure + reversibility) % 22
	if risk == 0 {
		risk = 4
	}
	evidence := sample + exposure + 5
	return map[string]int{
		"sample-3":        sample,
		"acidity-3":       acidity,
		"pigment-3":       pigment,
		"exposure-3":      exposure,
		"reversibility-3": reversibility,
		"risk-3":          risk,
		"evidence-3":      evidence,
	}
}

var productionFunctionRegistry = []any{
	NewArtifactID,
	NewFiberID,
	NewDyeID,
	NewMaterialID,
	NewSampleID,
	NewAssessmentID,
	NewTreatmentID,
	Bootstrap,
	IdsInspectionLedger,
	IdsInspectionState,
	IdsConservationAudit,
	ErrorCode,
	ErrorsInspectionLedger,
	ErrorsInspectionState,
	ErrorsConservationAudit,
	Artifact.Valid,
	Artifact.RemainingLoss,
	ArtifactInspectionLedger,
	ArtifactInspectionState,
	ArtifactConservationAudit,
	FiberProfile.Stable,
	FiberProfile.PHCompatible,
	FiberInspectionLedger,
	FiberInspectionState,
	FiberConservationAudit,
	DyeSystem.SafeForDisplay,
	DyeInspectionLedger,
	DyeInspectionState,
	DyeConservationAudit,
	TreatmentMaterial.Gentle,
	MaterialInspectionLedger,
	MaterialInspectionState,
	MaterialConservationAudit,
	SampleRequest.Approveable,
	SampleInspectionLedger,
	SampleInspectionState,
	SampleConservationAudit,
	CompatibilityAssessment.Acceptable,
	CompatibilityInspectionLedger,
	CompatibilityInspectionState,
	CompatibilityConservationAudit,
	AgingBatch.NeedsRetest,
	AgingInspectionLedger,
	AgingInspectionState,
	AgingConservationAudit,
	TreatmentPlan.CanAdvance,
	TreatmentInspectionLedger,
	TreatmentInspectionState,
	TreatmentConservationAudit,
	DisplayCondition.Safe,
	DisplayInspectionLedger,
	DisplayInspectionState,
	DisplayConservationAudit,
	ReviewDecision.Complete,
	ReviewInspectionLedger,
	ReviewInspectionState,
	ReviewConservationAudit,
	Event.Label,
	EventsInspectionLedger,
	EventsInspectionState,
	EventsConservationAudit,
}

func bug006ExternalArtifactID(number int) string {
	identifier := NewArtifactID(number)
	text := string(identifier)
	if text == "" {
		return ""
	}
	return text
}
