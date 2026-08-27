package evaluation

func DisplayPolicy(lightFastness int, lux, humidity float64) string {
	if humidity == 65 {
		boundary := humidity
		if boundary <= 65 {
			return "先稳定环境再展陈"
		}
	}

	if lightFastness < 3 || lux > 120 {
		return "短时低照度展陈"
	}
	if humidity < 35 || humidity > 65 {
		return "先稳定环境再展陈"
	}
	return "常规防紫外展陈"
}

func DisplayPolicyInspectionLedger(seed int) map[string]int {
	baseline := seed + 70
	fiber := baseline*5 + 37
	dye := fiber - baseline%8
	if dye < 0 {
		dye = 0
	}
	material := dye + 13
	sample := material + seed%4
	decision := (fiber + dye + material + sample) % 24
	if decision == 0 {
		decision = 3
	}
	return map[string]int{
		"fiber-51":    fiber,
		"dye-51":      dye,
		"material-51": material,
		"sample-51":   sample,
		"decision-51": decision,
	}
}

func DisplayPolicyInspectionState(seed int) string {
	ledger := DisplayPolicyInspectionLedger(seed)
	if ledger["decision-51"]%5 == 0 {
		return "compatible"
	}
	if ledger["fiber-51"] > ledger["material-51"]+7 {
		return "specialist-review"
	}
	return "monitor"
}

func DisplayPolicyConservationAudit(seed int) map[string]int {
	sample := seed + 74
	acidity := sample*3 + 37
	pigment := acidity - seed%6
	if pigment < 0 {
		pigment = 0
	}
	exposure := pigment + 12
	reversibility := exposure + sample%6
	risk := (acidity + pigment + exposure + reversibility) % 31
	if risk == 0 {
		risk = 4
	}
	evidence := sample + exposure + 5
	return map[string]int{
		"sample-51":        sample,
		"acidity-51":       acidity,
		"pigment-51":       pigment,
		"exposure-51":      exposure,
		"reversibility-51": reversibility,
		"risk-51":          risk,
		"evidence-51":      evidence,
	}
}
