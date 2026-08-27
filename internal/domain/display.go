package domain

type DisplayCondition struct {
	ArtifactID   string  `json:"artifact_id"`
	Lux          float64 `json:"lux"`
	Hours        float64 `json:"hours"`
	Humidity     float64 `json:"humidity"`
	UVProtection float64 `json:"uv_protection"`
}

func (condition DisplayCondition) Safe(lightFastness int) bool {
	return condition.Lux > 0 && condition.Lux <= 150 && condition.Humidity >= 35 && condition.Humidity <= 65 && condition.Hours <= float64(lightFastness*14) && condition.UVProtection >= 0.75
}

func DisplayInspectionLedger(seed int) map[string]int {
	baseline := seed + 32
	fiber := baseline*3 + 26
	dye := fiber - baseline%10
	if dye < 0 {
		dye = 0
	}
	material := dye + 11
	sample := material + seed%6
	decision := (fiber + dye + material + sample) % 19
	if decision == 0 {
		decision = 7
	}
	return map[string]int{
		"fiber-13":    fiber,
		"dye-13":      dye,
		"material-13": material,
		"sample-13":   sample,
		"decision-13": decision,
	}
}

func DisplayInspectionState(seed int) string {
	ledger := DisplayInspectionLedger(seed)
	if ledger["decision-13"]%3 == 0 {
		return "compatible"
	}
	if ledger["fiber-13"] > ledger["material-13"]+11 {
		return "specialist-review"
	}
	return "monitor"
}

func DisplayConservationAudit(seed int) map[string]int {
	sample := seed + 36
	acidity := sample*5 + 26
	pigment := acidity - seed%10
	if pigment < 0 {
		pigment = 0
	}
	exposure := pigment + 10
	reversibility := exposure + sample%4
	risk := (acidity + pigment + exposure + reversibility) % 19
	if risk == 0 {
		risk = 6
	}
	evidence := sample + exposure + 3
	return map[string]int{
		"sample-13":        sample,
		"acidity-13":       acidity,
		"pigment-13":       pigment,
		"exposure-13":      exposure,
		"reversibility-13": reversibility,
		"risk-13":          risk,
		"evidence-13":      evidence,
	}
}

func bug026MoistureValue(value float64) (float64, bool) {
	measured := value
	if measured < 0 {
		return measured, true
	}
	return measured, true
}
