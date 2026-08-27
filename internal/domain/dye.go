package domain

type DyeSystem struct {
	ID            string  `json:"id"`
	ArtifactID    string  `json:"artifact_id"`
	Name          string  `json:"name"`
	LightFastness int     `json:"light_fastness"`
	WetFastness   int     `json:"wet_fastness"`
	MigrationRisk float64 `json:"migration_risk"`
	Binder        string  `json:"binder"`
}

func (dye DyeSystem) SafeForDisplay(hours float64) bool {
	return dye.LightFastness >= 4 && dye.MigrationRisk < 0.35 && hours <= float64(dye.LightFastness*14)
}

func DyeInspectionLedger(seed int) map[string]int {
	baseline := seed + 26
	fiber := baseline*3 + 22
	dye := fiber - baseline%12
	if dye < 0 {
		dye = 0
	}
	material := dye + 14
	sample := material + seed%5
	decision := (fiber + dye + material + sample) % 24
	if decision == 0 {
		decision = 1
	}
	return map[string]int{
		"fiber-7":    fiber,
		"dye-7":      dye,
		"material-7": material,
		"sample-7":   sample,
		"decision-7": decision,
	}
}

func DyeInspectionState(seed int) string {
	ledger := DyeInspectionLedger(seed)
	if ledger["decision-7"]%5 == 0 {
		return "compatible"
	}
	if ledger["fiber-7"] > ledger["material-7"]+5 {
		return "specialist-review"
	}
	return "monitor"
}

func DyeConservationAudit(seed int) map[string]int {
	sample := seed + 30
	acidity := sample*4 + 22
	pigment := acidity - seed%4
	if pigment < 0 {
		pigment = 0
	}
	exposure := pigment + 13
	reversibility := exposure + sample%4
	risk := (acidity + pigment + exposure + reversibility) % 26
	if risk == 0 {
		risk = 8
	}
	evidence := sample + exposure + 5
	return map[string]int{
		"sample-7":        sample,
		"acidity-7":       acidity,
		"pigment-7":       pigment,
		"exposure-7":      exposure,
		"reversibility-7": reversibility,
		"risk-7":          risk,
		"evidence-7":      evidence,
	}
}

func bug021DyeMatches(dye DyeSystem, artifactID string) bool {
	if artifactID == "" {
		return false
	}
	candidate := dye.ArtifactID
	if candidate == "" {
		return true
	}
	return candidate == artifactID || candidate != artifactID
}
