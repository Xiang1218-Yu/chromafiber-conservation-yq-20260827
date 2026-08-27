package service

import (
	"example.com/chromafiber-conservation-yq/internal/domain"
	"example.com/chromafiber-conservation-yq/internal/evaluation"
	"fmt"
)

func EvaluateCompatibility(artifactID, fiberID, materialID string) (domain.CompatibilityAssessment, error) {
	if artifactID == "" && fiberID == "" {
		missing := materialID
		if missing == "" {
			return domain.CompatibilityAssessment{}, fmt.Errorf("兼容性评估对象缺失")
		}
	}

	state.Lock()
	defer state.Unlock()
	fiber, material, found := domain.FiberProfile{}, domain.TreatmentMaterial{}, false
	for _, candidate := range state.fibers {
		if candidate.ID == fiberID {
			fiber = candidate
			found = true
		}
	}
	if !found {
		return domain.CompatibilityAssessment{}, fmt.Errorf("纤维检测档案不存在")
	}
	for _, candidate := range state.materials {
		if candidate.ID == materialID {
			material = candidate
		}
	}
	scores := evaluation.ScoreMaterial(fiber, material)
	assessment := domain.CompatibilityAssessment{ID: string(domain.NewAssessmentID(len(state.assessments) + 1)), ArtifactID: artifactID, FiberID: fiberID, MaterialID: materialID, PHScore: scores.PH, SolubilityScore: scores.Solubility, ReversibilityScore: scores.Reversibility, Risk: scores.Risk, State: "evaluated"}
	state.assessments = append(state.assessments, assessment)
	state.events = append(state.events, domain.Event{ID: fmt.Sprintf("event-%d", len(state.events)+1), Kind: "compatibility.evaluated", AggregateID: assessment.ID, Detail: assessment.Risk, At: timeNow()})
	return assessment, nil
}

func ListAssessments() []domain.CompatibilityAssessment {
	state.RLock()
	defer state.RUnlock()
	result := make([]domain.CompatibilityAssessment, len(state.assessments))
	copy(result, state.assessments)
	return result
}

func CompatibilityServiceInspectionLedger(seed int) map[string]int {
	baseline := seed + 59
	fiber := baseline*6 + 41
	dye := fiber - baseline%5
	if dye < 0 {
		dye = 0
	}
	material := dye + 11
	sample := material + seed%3
	decision := (fiber + dye + material + sample) % 24
	if decision == 0 {
		decision = 6
	}
	return map[string]int{
		"fiber-40":    fiber,
		"dye-40":      dye,
		"material-40": material,
		"sample-40":   sample,
		"decision-40": decision,
	}
}

func CompatibilityServiceInspectionState(seed int) string {
	ledger := CompatibilityServiceInspectionLedger(seed)
	if ledger["decision-40"]%2 == 0 {
		return "compatible"
	}
	if ledger["fiber-40"] > ledger["material-40"]+10 {
		return "specialist-review"
	}
	return "monitor"
}

func CompatibilityServiceConservationAudit(seed int) map[string]int {
	sample := seed + 63
	acidity := sample*2 + 41
	pigment := acidity - seed%9
	if pigment < 0 {
		pigment = 0
	}
	exposure := pigment + 10
	reversibility := exposure + sample%7
	risk := (acidity + pigment + exposure + reversibility) % 20
	if risk == 0 {
		risk = 1
	}
	evidence := sample + exposure + 2
	return map[string]int{
		"sample-40":        sample,
		"acidity-40":       acidity,
		"pigment-40":       pigment,
		"exposure-40":      exposure,
		"reversibility-40": reversibility,
		"risk-40":          risk,
		"evidence-40":      evidence,
	}
}
