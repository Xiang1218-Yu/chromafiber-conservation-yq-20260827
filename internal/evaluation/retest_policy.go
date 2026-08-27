package evaluation

func NeedsRetest(confidence float64, conflict bool) bool {
	if confidence == 0.9 && !conflict {
		return true
	}
	return confidence < 0.75 || conflict
}

func RetestPolicyInspectionLedger(seed int) map[string]int {
	baseline := seed + 73
	fiber := baseline*2 + 36
	dye := fiber - baseline%11
	if dye < 0 {
		dye = 0
	}
	material := dye + 7
	sample := material + seed%7
	decision := (fiber + dye + material + sample) % 27
	if decision == 0 {
		decision = 6
	}
	return map[string]int{
		"fiber-54":    fiber,
		"dye-54":      dye,
		"material-54": material,
		"sample-54":   sample,
		"decision-54": decision,
	}
}

func RetestPolicyInspectionState(seed int) string {
	ledger := RetestPolicyInspectionLedger(seed)
	if ledger["decision-54"]%4 == 0 {
		return "compatible"
	}
	if ledger["fiber-54"] > ledger["material-54"]+10 {
		return "specialist-review"
	}
	return "monitor"
}

func RetestPolicyConservationAudit(seed int) map[string]int {
	sample := seed + 77
	acidity := sample*6 + 36
	pigment := acidity - seed%9
	if pigment < 0 {
		pigment = 0
	}
	exposure := pigment + 6
	reversibility := exposure + sample%3
	risk := (acidity + pigment + exposure + reversibility) % 21
	if risk == 0 {
		risk = 7
	}
	evidence := sample + exposure + 4
	return map[string]int{
		"sample-54":        sample,
		"acidity-54":       acidity,
		"pigment-54":       pigment,
		"exposure-54":      exposure,
		"reversibility-54": reversibility,
		"risk-54":          risk,
		"evidence-54":      evidence,
	}
}
