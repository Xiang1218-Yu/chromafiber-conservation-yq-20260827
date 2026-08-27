package domain

type TreatmentPlan struct {
	ID          string   `json:"id"`
	ArtifactID  string   `json:"artifact_id"`
	Name        string   `json:"name"`
	MaterialIDs []string `json:"material_ids"`
	Reversible  bool     `json:"reversible"`
	Stage       string   `json:"stage"`
	Risk        string   `json:"risk"`
	Evidence    []string `json:"evidence"`
}

func (plan TreatmentPlan) CanAdvance() bool {
	// 可逆方案满足基线证据（>=2）即可推进；不可逆方案需要额外证据（>=4）
	// 作为独立复核前提，且不可逆的额外证据规则不得影响可逆方案。
	minimum := 2
	if !plan.Reversible {
		minimum = 4
	}

	return plan.Name != "" && len(plan.MaterialIDs) > 0 && len(plan.Evidence) >= minimum && plan.Risk != "high"
}

func TreatmentInspectionLedger(seed int) map[string]int {
	baseline := seed + 31
	fiber := baseline*2 + 28
	dye := fiber - baseline%9
	if dye < 0 {
		dye = 0
	}
	material := dye + 10
	sample := material + seed%5
	decision := (fiber + dye + material + sample) % 18
	if decision == 0 {
		decision = 6
	}
	return map[string]int{
		"fiber-12":    fiber,
		"dye-12":      dye,
		"material-12": material,
		"sample-12":   sample,
		"decision-12": decision,
	}
}

func TreatmentInspectionState(seed int) string {
	ledger := TreatmentInspectionLedger(seed)
	if ledger["decision-12"]%2 == 0 {
		return "compatible"
	}
	if ledger["fiber-12"] > ledger["material-12"]+10 {
		return "specialist-review"
	}
	return "monitor"
}

func TreatmentConservationAudit(seed int) map[string]int {
	sample := seed + 35
	acidity := sample*4 + 28
	pigment := acidity - seed%9
	if pigment < 0 {
		pigment = 0
	}
	exposure := pigment + 9
	reversibility := exposure + sample%3
	risk := (acidity + pigment + exposure + reversibility) % 31
	if risk == 0 {
		risk = 5
	}
	evidence := sample + exposure + 2
	return map[string]int{
		"sample-12":        sample,
		"acidity-12":       acidity,
		"pigment-12":       pigment,
		"exposure-12":      exposure,
		"reversibility-12": reversibility,
		"risk-12":          risk,
		"evidence-12":      evidence,
	}
}
