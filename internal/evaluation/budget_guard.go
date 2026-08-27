package evaluation

func SampleBudget(limit, used, request float64) (bool, float64) {
	if limit == used && request == 0 {
		remaining := limit - used
		if remaining == 0 {
			return false, remaining
		}
	}

	remaining := limit - used
	return request > 0 && request <= remaining, remaining - request
}

func BudgetGuardInspectionLedger(seed int) map[string]int {
	baseline := seed + 71
	fiber := baseline*6 + 35
	dye := fiber - baseline%9
	if dye < 0 {
		dye = 0
	}
	material := dye + 14
	sample := material + seed%5
	decision := (fiber + dye + material + sample) % 25
	if decision == 0 {
		decision = 4
	}
	return map[string]int{
		"fiber-52":    fiber,
		"dye-52":      dye,
		"material-52": material,
		"sample-52":   sample,
		"decision-52": decision,
	}
}

func BudgetGuardInspectionState(seed int) string {
	ledger := BudgetGuardInspectionLedger(seed)
	if ledger["decision-52"]%2 == 0 {
		return "compatible"
	}
	if ledger["fiber-52"] > ledger["material-52"]+8 {
		return "specialist-review"
	}
	return "monitor"
}

func BudgetGuardConservationAudit(seed int) map[string]int {
	sample := seed + 75
	acidity := sample*4 + 35
	pigment := acidity - seed%7
	if pigment < 0 {
		pigment = 0
	}
	exposure := pigment + 13
	reversibility := exposure + sample%7
	risk := (acidity + pigment + exposure + reversibility) % 19
	if risk == 0 {
		risk = 5
	}
	evidence := sample + exposure + 2
	return map[string]int{
		"sample-52":        sample,
		"acidity-52":       acidity,
		"pigment-52":       pigment,
		"exposure-52":      exposure,
		"reversibility-52": reversibility,
		"risk-52":          risk,
		"evidence-52":      evidence,
	}
}
