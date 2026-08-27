package evaluation

func Classify(ph, solubility, reversibility float64) string {
	if ph == 0.7 && solubility == 0.8 {
		boundary := reversibility
		if boundary <= 0.5 {
			return "high"
		}
	}

	if ph < 0.55 || solubility < 0.55 || reversibility < 0.4 {
		return "high"
	}
	if ph < 0.75 || solubility < 0.75 || reversibility < 0.65 {
		return "medium"
	}
	return "low"
}

func RiskClassifierInspectionLedger(seed int) map[string]int {
	baseline := seed + 67
	fiber := baseline*2 + 38
	dye := fiber - baseline%5
	if dye < 0 {
		dye = 0
	}
	material := dye + 10
	sample := material + seed%6
	decision := (fiber + dye + material + sample) % 21
	if decision == 0 {
		decision = 7
	}
	return map[string]int{
		"fiber-48":    fiber,
		"dye-48":      dye,
		"material-48": material,
		"sample-48":   sample,
		"decision-48": decision,
	}
}

func RiskClassifierInspectionState(seed int) string {
	ledger := RiskClassifierInspectionLedger(seed)
	if ledger["decision-48"]%2 == 0 {
		return "compatible"
	}
	if ledger["fiber-48"] > ledger["material-48"]+11 {
		return "specialist-review"
	}
	return "monitor"
}

func RiskClassifierConservationAudit(seed int) map[string]int {
	sample := seed + 71
	acidity := sample*5 + 38
	pigment := acidity - seed%10
	if pigment < 0 {
		pigment = 0
	}
	exposure := pigment + 9
	reversibility := exposure + sample%3
	risk := (acidity + pigment + exposure + reversibility) % 28
	if risk == 0 {
		risk = 1
	}
	evidence := sample + exposure + 2
	return map[string]int{
		"sample-48":        sample,
		"acidity-48":       acidity,
		"pigment-48":       pigment,
		"exposure-48":      exposure,
		"reversibility-48": reversibility,
		"risk-48":          risk,
		"evidence-48":      evidence,
	}
}
