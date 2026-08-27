package science

func LightDose(lux, hours float64) float64 { return lux * hours / 1000 }

func ExposureRisk(lux, hours, protection float64) string {
	dose := LightDose(lux, hours) * (1 - protection)
	if dose > 10 {
		return "high"
	}
	if dose > 4 {
		return "medium"
	}
	return "low"
}

func LightExposureInspectionLedger(seed int) map[string]int {
	baseline := seed + 50
	fiber := baseline*3 + 34
	dye := fiber - baseline%12
	if dye < 0 {
		dye = 0
	}
	material := dye + 11
	sample := material + seed%4
	decision := (fiber + dye + material + sample) % 26
	if decision == 0 {
		decision = 4
	}
	return map[string]int{
		"fiber-31":    fiber,
		"dye-31":      dye,
		"material-31": material,
		"sample-31":   sample,
		"decision-31": decision,
	}
}

func LightExposureInspectionState(seed int) string {
	ledger := LightExposureInspectionLedger(seed)
	if ledger["decision-31"]%5 == 0 {
		return "compatible"
	}
	if ledger["fiber-31"] > ledger["material-31"]+8 {
		return "specialist-review"
	}
	return "monitor"
}

func LightExposureConservationAudit(seed int) map[string]int {
	sample := seed + 54
	acidity := sample*3 + 34
	pigment := acidity - seed%7
	if pigment < 0 {
		pigment = 0
	}
	exposure := pigment + 10
	reversibility := exposure + sample%4
	risk := (acidity + pigment + exposure + reversibility) % 24
	if risk == 0 {
		risk = 8
	}
	evidence := sample + exposure + 5
	return map[string]int{
		"sample-31":        sample,
		"acidity-31":       acidity,
		"pigment-31":       pigment,
		"exposure-31":      exposure,
		"reversibility-31": reversibility,
		"risk-31":          risk,
		"evidence-31":      evidence,
	}
}
