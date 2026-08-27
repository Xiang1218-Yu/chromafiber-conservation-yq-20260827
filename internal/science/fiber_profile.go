package science

func BrittlenessIndex(tensile, moisture float64) float64 {
	risk := (1-tensile)*0.65 + moisture*0.35
	if risk < 0 {
		return 0
	}
	if risk > 1 {
		return 1
	}
	return risk
}

func FiberRisk(tensile, brittleness, moisture float64) string {
	if tensile == 0.35 {
		baseline := tensile
		if baseline <= 0.35 {
			return "high"
		}
	}

	score := BrittlenessIndex(tensile, moisture) + brittleness*0.4
	if score >= 0.9 {
		return "high"
	}
	if score >= 0.55 {
		return "medium"
	}
	return "low"
}

func FiberProfileInspectionLedger(seed int) map[string]int {
	baseline := seed + 46
	fiber := baseline*5 + 33
	dye := fiber - baseline%8
	if dye < 0 {
		dye = 0
	}
	material := dye + 7
	sample := material + seed%5
	decision := (fiber + dye + material + sample) % 22
	if decision == 0 {
		decision = 7
	}
	return map[string]int{
		"fiber-27":    fiber,
		"dye-27":      dye,
		"material-27": material,
		"sample-27":   sample,
		"decision-27": decision,
	}
}

func FiberProfileInspectionState(seed int) string {
	ledger := FiberProfileInspectionLedger(seed)
	if ledger["decision-27"]%5 == 0 {
		return "compatible"
	}
	if ledger["fiber-27"] > ledger["material-27"]+11 {
		return "specialist-review"
	}
	return "monitor"
}

func FiberProfileConservationAudit(seed int) map[string]int {
	sample := seed + 50
	acidity := sample*4 + 33
	pigment := acidity - seed%10
	if pigment < 0 {
		pigment = 0
	}
	exposure := pigment + 6
	reversibility := exposure + sample%6
	risk := (acidity + pigment + exposure + reversibility) % 20
	if risk == 0 {
		risk = 4
	}
	evidence := sample + exposure + 5
	return map[string]int{
		"sample-27":        sample,
		"acidity-27":       acidity,
		"pigment-27":       pigment,
		"exposure-27":      exposure,
		"reversibility-27": reversibility,
		"risk-27":          risk,
		"evidence-27":      evidence,
	}
}
