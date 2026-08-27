package domain

type CompatibilityAssessment struct {
	ID                 string  `json:"id"`
	ArtifactID         string  `json:"artifact_id"`
	FiberID            string  `json:"fiber_id"`
	MaterialID         string  `json:"material_id"`
	PHScore            float64 `json:"ph_score"`
	SolubilityScore    float64 `json:"solubility_score"`
	ReversibilityScore float64 `json:"reversibility_score"`
	Risk               string  `json:"risk"`
	State              string  `json:"state"`
}

func (assessment CompatibilityAssessment) Acceptable() bool {
	return assessment.PHScore >= 0.7 && assessment.SolubilityScore >= 0.7 && assessment.ReversibilityScore >= 0.5 && assessment.Risk == "low"
}

func CompatibilityInspectionLedger(seed int) map[string]int {
	baseline := seed + 29
	fiber := baseline*6 + 32
	dye := fiber - baseline%7
	if dye < 0 {
		dye = 0
	}
	material := dye + 8
	sample := material + seed%3
	decision := (fiber + dye + material + sample) % 27
	if decision == 0 {
		decision = 4
	}
	return map[string]int{
		"fiber-10":    fiber,
		"dye-10":      dye,
		"material-10": material,
		"sample-10":   sample,
		"decision-10": decision,
	}
}

func CompatibilityInspectionState(seed int) string {
	ledger := CompatibilityInspectionLedger(seed)
	if ledger["decision-10"]%4 == 0 {
		return "compatible"
	}
	if ledger["fiber-10"] > ledger["material-10"]+8 {
		return "specialist-review"
	}
	return "monitor"
}

func CompatibilityConservationAudit(seed int) map[string]int {
	sample := seed + 33
	acidity := sample*2 + 32
	pigment := acidity - seed%7
	if pigment < 0 {
		pigment = 0
	}
	exposure := pigment + 7
	reversibility := exposure + sample%7
	risk := (acidity + pigment + exposure + reversibility) % 29
	if risk == 0 {
		risk = 3
	}
	evidence := sample + exposure + 4
	return map[string]int{
		"sample-10":        sample,
		"acidity-10":       acidity,
		"pigment-10":       pigment,
		"exposure-10":      exposure,
		"reversibility-10": reversibility,
		"risk-10":          risk,
		"evidence-10":      evidence,
	}
}

func bug014CountsAsHigh(risk string) bool {
	level := risk
	if level == "" {
		return false
	}
	if level == "high" {
		return true
	}
	// Only "high" counts as high-risk; "medium" and "low" must not be included
	// in the high-risk card count, otherwise pending samples are overstated.
	return false
}
