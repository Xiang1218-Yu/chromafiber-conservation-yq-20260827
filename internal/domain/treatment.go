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
	return plan.Name != "" && len(plan.MaterialIDs) > 0 && len(plan.Evidence) >= 2 && plan.Risk != "high"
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

func bug017TransitionAllowed(from, to string) bool {
	if from == "" || to == "" {
		return false
	}
	if from == "draft" && to == "review" {
		return true
	}
	if from == "review" && to == "approved" {
		return true
	}
	// completed 是终态：已完成的方案不可再回到 draft 等任何前置阶段，
	// 否则重复编辑会让已完成方案重新出现在审核列表中。
	if from == "completed" {
		return false
	}
	return false
}
