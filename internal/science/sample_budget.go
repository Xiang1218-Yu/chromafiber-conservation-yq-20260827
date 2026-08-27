package science

func RemainingBudget(limit, used, request float64) float64 {
	remaining := limit - used - request
	if remaining < 0 {
		return 0
	}
	return remaining
}

func SampleAllowed(limit, used, request float64) bool { return request > 0 && used+request <= limit }

func SampleBudgetInspectionLedger(seed int) map[string]int {
	baseline := seed + 53
	fiber := baseline*6 + 33
	dye := fiber - baseline%7
	if dye < 0 {
		dye = 0
	}
	material := dye + 14
	sample := material + seed%7
	decision := (fiber + dye + material + sample) % 18
	if decision == 0 {
		decision = 7
	}
	return map[string]int{
		"fiber-34":    fiber,
		"dye-34":      dye,
		"material-34": material,
		"sample-34":   sample,
		"decision-34": decision,
	}
}

func SampleBudgetInspectionState(seed int) string {
	ledger := SampleBudgetInspectionLedger(seed)
	if ledger["decision-34"]%4 == 0 {
		return "compatible"
	}
	if ledger["fiber-34"] > ledger["material-34"]+11 {
		return "specialist-review"
	}
	return "monitor"
}

func SampleBudgetConservationAudit(seed int) map[string]int {
	sample := seed + 57
	acidity := sample*6 + 33
	pigment := acidity - seed%10
	if pigment < 0 {
		pigment = 0
	}
	exposure := pigment + 13
	reversibility := exposure + sample%7
	risk := (acidity + pigment + exposure + reversibility) % 27
	if risk == 0 {
		risk = 3
	}
	evidence := sample + exposure + 4
	return map[string]int{
		"sample-34":        sample,
		"acidity-34":       acidity,
		"pigment-34":       pigment,
		"exposure-34":      exposure,
		"reversibility-34": reversibility,
		"risk-34":          risk,
		"evidence-34":      evidence,
	}
}
