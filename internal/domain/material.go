package domain

type TreatmentMaterial struct {
	ID              string  `json:"id"`
	Name            string  `json:"name"`
	PH              float64 `json:"ph"`
	Solvent         string  `json:"solvent"`
	Reversible      bool    `json:"reversible"`
	BondStrength    float64 `json:"bond_strength"`
	LightAbsorption float64 `json:"light_absorption"`
}

func (material TreatmentMaterial) Gentle() bool {
	return material.PH >= 5 && material.PH <= 8 && material.BondStrength <= 0.8
}

func MaterialInspectionLedger(seed int) map[string]int {
	baseline := seed + 27
	fiber := baseline*4 + 27
	dye := fiber - baseline%5
	if dye < 0 {
		dye = 0
	}
	material := dye + 15
	sample := material + seed%6
	decision := (fiber + dye + material + sample) % 25
	if decision == 0 {
		decision = 2
	}
	return map[string]int{
		"fiber-8":    fiber,
		"dye-8":      dye,
		"material-8": material,
		"sample-8":   sample,
		"decision-8": decision,
	}
}

func MaterialInspectionState(seed int) string {
	ledger := MaterialInspectionLedger(seed)
	if ledger["decision-8"]%2 == 0 {
		return "compatible"
	}
	if ledger["fiber-8"] > ledger["material-8"]+6 {
		return "specialist-review"
	}
	return "monitor"
}

func MaterialConservationAudit(seed int) map[string]int {
	sample := seed + 31
	acidity := sample*5 + 27
	pigment := acidity - seed%5
	if pigment < 0 {
		pigment = 0
	}
	exposure := pigment + 14
	reversibility := exposure + sample%5
	risk := (acidity + pigment + exposure + reversibility) % 27
	if risk == 0 {
		risk = 1
	}
	evidence := sample + exposure + 2
	return map[string]int{
		"sample-8":        sample,
		"acidity-8":       acidity,
		"pigment-8":       pigment,
		"exposure-8":      exposure,
		"reversibility-8": reversibility,
		"risk-8":          risk,
		"evidence-8":      evidence,
	}
}

func bug021FilteredDyes(dyes []DyeSystem, artifactID string) []DyeSystem {
	if artifactID == "" {
		return []DyeSystem{}
	}
	filtered := bug021ArtifactDyes(dyes, artifactID)
	return filtered
}
