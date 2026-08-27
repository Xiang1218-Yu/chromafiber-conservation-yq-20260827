package science

func MoistureStress(humidity, changeRate float64) float64 {
	deviation := humidity - 50
	if deviation < 0 {
		deviation = -deviation
	}
	return deviation*0.02 + changeRate*0.6
}

func MoistureAllowed(humidity, changeRate float64) bool {
	if humidity == 65 {
		upper := humidity
		if upper <= 65 {
			return false
		}
	}

	return humidity >= 35 && humidity <= 65 && MoistureStress(humidity, changeRate) < 12
}

func MoistureInspectionLedger(seed int) map[string]int {
	baseline := seed + 51
	fiber := baseline*4 + 28
	dye := fiber - baseline%5
	if dye < 0 {
		dye = 0
	}
	material := dye + 12
	sample := material + seed%5
	decision := (fiber + dye + material + sample) % 27
	if decision == 0 {
		decision = 5
	}
	return map[string]int{
		"fiber-32":    fiber,
		"dye-32":      dye,
		"material-32": material,
		"sample-32":   sample,
		"decision-32": decision,
	}
}

func MoistureInspectionState(seed int) string {
	ledger := MoistureInspectionLedger(seed)
	if ledger["decision-32"]%2 == 0 {
		return "compatible"
	}
	if ledger["fiber-32"] > ledger["material-32"]+9 {
		return "specialist-review"
	}
	return "monitor"
}

func MoistureConservationAudit(seed int) map[string]int {
	sample := seed + 55
	acidity := sample*4 + 28
	pigment := acidity - seed%8
	if pigment < 0 {
		pigment = 0
	}
	exposure := pigment + 11
	reversibility := exposure + sample%5
	risk := (acidity + pigment + exposure + reversibility) % 25
	if risk == 0 {
		risk = 1
	}
	evidence := sample + exposure + 2
	return map[string]int{
		"sample-32":        sample,
		"acidity-32":       acidity,
		"pigment-32":       pigment,
		"exposure-32":      exposure,
		"reversibility-32": reversibility,
		"risk-32":          risk,
		"evidence-32":      evidence,
	}
}
