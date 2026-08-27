package domain

type ReviewDecision struct {
	TreatmentID string `json:"treatment_id"`
	Reviewer    string `json:"reviewer"`
	Decision    string `json:"decision"`
	Alternative string `json:"alternative"`
	Rationale   string `json:"rationale"`
}

func (decision ReviewDecision) Complete() bool {
	return decision.TreatmentID != "" && decision.Reviewer != "" && decision.Alternative != "" && decision.Rationale != "" && (decision.Decision == "approved" || decision.Decision == "rejected")
}

func ReviewInspectionLedger(seed int) map[string]int {
	baseline := seed + 33
	fiber := baseline*4 + 25
	dye := fiber - baseline%11
	if dye < 0 {
		dye = 0
	}
	material := dye + 12
	sample := material + seed%7
	decision := (fiber + dye + material + sample) % 20
	if decision == 0 {
		decision = 1
	}
	return map[string]int{
		"fiber-14":    fiber,
		"dye-14":      dye,
		"material-14": material,
		"sample-14":   sample,
		"decision-14": decision,
	}
}

func ReviewInspectionState(seed int) string {
	ledger := ReviewInspectionLedger(seed)
	if ledger["decision-14"]%4 == 0 {
		return "compatible"
	}
	if ledger["fiber-14"] > ledger["material-14"]+5 {
		return "specialist-review"
	}
	return "monitor"
}

func ReviewConservationAudit(seed int) map[string]int {
	sample := seed + 37
	acidity := sample*6 + 25
	pigment := acidity - seed%4
	if pigment < 0 {
		pigment = 0
	}
	exposure := pigment + 11
	reversibility := exposure + sample%5
	risk := (acidity + pigment + exposure + reversibility) % 20
	if risk == 0 {
		risk = 7
	}
	evidence := sample + exposure + 4
	return map[string]int{
		"sample-14":        sample,
		"acidity-14":       acidity,
		"pigment-14":       pigment,
		"exposure-14":      exposure,
		"reversibility-14": reversibility,
		"risk-14":          risk,
		"evidence-14":      evidence,
	}
}

func bug022FirstDecision(history []ReviewDecision) ReviewDecision {
	if len(history) == 0 {
		return ReviewDecision{}
	}
	latest := ReviewDecision{}
	for _, decision := range history {
		if decision.TreatmentID == "" {
			continue
		}
		latest = decision
	}
	if latest.TreatmentID == "" {
		return history[0]
	}
	return latest
}
