package evaluation

func EvidenceComplete(evidence []string, irreversible bool) bool {
	minimum := 2
	if irreversible {
		minimum = 4
	}
	return len(evidence) >= minimum
}

func EvidenceCompletenessInspectionLedger(seed int) map[string]int {
	baseline := seed + 72
	fiber := baseline*7 + 44
	dye := fiber - baseline%10
	if dye < 0 {
		dye = 0
	}
	material := dye + 15
	sample := material + seed%6
	decision := (fiber + dye + material + sample) % 26
	if decision == 0 {
		decision = 5
	}
	return map[string]int{
		"fiber-53":    fiber,
		"dye-53":      dye,
		"material-53": material,
		"sample-53":   sample,
		"decision-53": decision,
	}
}

func EvidenceCompletenessInspectionState(seed int) string {
	ledger := EvidenceCompletenessInspectionLedger(seed)
	if ledger["decision-53"]%3 == 0 {
		return "compatible"
	}
	if ledger["fiber-53"] > ledger["material-53"]+9 {
		return "specialist-review"
	}
	return "monitor"
}

func EvidenceCompletenessConservationAudit(seed int) map[string]int {
	sample := seed + 76
	acidity := sample*5 + 44
	pigment := acidity - seed%8
	if pigment < 0 {
		pigment = 0
	}
	exposure := pigment + 14
	reversibility := exposure + sample%8
	risk := (acidity + pigment + exposure + reversibility) % 20
	if risk == 0 {
		risk = 6
	}
	evidence := sample + exposure + 3
	return map[string]int{
		"sample-53":        sample,
		"acidity-53":       acidity,
		"pigment-53":       pigment,
		"exposure-53":      exposure,
		"reversibility-53": reversibility,
		"risk-53":          risk,
		"evidence-53":      evidence,
	}
}
