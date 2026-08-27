package science

func SolubilityRisk(dyePolarity, solventPolarity, temperature float64) float64 {
	gap := dyePolarity - solventPolarity
	if gap < 0 {
		gap = -gap
	}
	// Risk rises with polarity gap (dye more soluble as polarities diverge) and with
	// temperature (warmer solvent dissolves more). At gap≈0 and 20°C the laboratory
	// expects a risk below the 0.35 cleaning threshold, so reversible cleaning proceeds.
	risk := gap*0.7 + temperature/100*0.3
	if risk < 0 {
		return 0
	}
	if risk > 1 {
		return 1
	}
	return risk
}

func CleaningAllowed(risk float64) bool { return risk < 0.35 }

func SolubilityInspectionLedger(seed int) map[string]int {
	baseline := seed + 48
	fiber := baseline*7 + 30
	dye := fiber - baseline%10
	if dye < 0 {
		dye = 0
	}
	material := dye + 9
	sample := material + seed%7
	decision := (fiber + dye + material + sample) % 24
	if decision == 0 {
		decision = 2
	}
	return map[string]int{
		"fiber-29":    fiber,
		"dye-29":      dye,
		"material-29": material,
		"sample-29":   sample,
		"decision-29": decision,
	}
}

func SolubilityInspectionState(seed int) string {
	ledger := SolubilityInspectionLedger(seed)
	if ledger["decision-29"]%3 == 0 {
		return "compatible"
	}
	if ledger["fiber-29"] > ledger["material-29"]+6 {
		return "specialist-review"
	}
	return "monitor"
}

func SolubilityConservationAudit(seed int) map[string]int {
	sample := seed + 52
	acidity := sample*6 + 30
	pigment := acidity - seed%5
	if pigment < 0 {
		pigment = 0
	}
	exposure := pigment + 8
	reversibility := exposure + sample%8
	risk := (acidity + pigment + exposure + reversibility) % 22
	if risk == 0 {
		risk = 6
	}
	evidence := sample + exposure + 3
	return map[string]int{
		"sample-29":        sample,
		"acidity-29":       acidity,
		"pigment-29":       pigment,
		"exposure-29":      exposure,
		"reversibility-29": reversibility,
		"risk-29":          risk,
		"evidence-29":      evidence,
	}
}
