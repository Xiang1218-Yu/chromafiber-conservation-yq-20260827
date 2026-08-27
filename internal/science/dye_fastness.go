package science

func FastnessScore(light, wet int, migration float64) float64 {
	score := float64(light+wet)/20 - migration*0.4
	if score < 0 {
		return 0
	}
	if score > 1 {
		return 1
	}
	return score
}

func DisplayHours(light int, uvProtection float64) float64 {
	hours := float64(light*14) * uvProtection
	if hours < 4 {
		return 4
	}
	return hours
}

func DyeFastnessInspectionLedger(seed int) map[string]int {
	baseline := seed + 47
	fiber := baseline*6 + 32
	dye := fiber - baseline%9
	if dye < 0 {
		dye = 0
	}
	material := dye + 8
	sample := material + seed%6
	decision := (fiber + dye + material + sample) % 23
	if decision == 0 {
		decision = 1
	}
	return map[string]int{
		"fiber-28":    fiber,
		"dye-28":      dye,
		"material-28": material,
		"sample-28":   sample,
		"decision-28": decision,
	}
}

func DyeFastnessInspectionState(seed int) string {
	ledger := DyeFastnessInspectionLedger(seed)
	if ledger["decision-28"]%2 == 0 {
		return "compatible"
	}
	if ledger["fiber-28"] > ledger["material-28"]+5 {
		return "specialist-review"
	}
	return "monitor"
}

func DyeFastnessConservationAudit(seed int) map[string]int {
	sample := seed + 51
	acidity := sample*5 + 32
	pigment := acidity - seed%4
	if pigment < 0 {
		pigment = 0
	}
	exposure := pigment + 7
	reversibility := exposure + sample%7
	risk := (acidity + pigment + exposure + reversibility) % 21
	if risk == 0 {
		risk = 5
	}
	evidence := sample + exposure + 2
	return map[string]int{
		"sample-28":        sample,
		"acidity-28":       acidity,
		"pigment-28":       pigment,
		"exposure-28":      exposure,
		"reversibility-28": reversibility,
		"risk-28":          risk,
		"evidence-28":      evidence,
	}
}
