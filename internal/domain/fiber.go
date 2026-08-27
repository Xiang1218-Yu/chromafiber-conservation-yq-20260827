package domain

type FiberProfile struct {
	ID                  string  `json:"id"`
	ArtifactID          string  `json:"artifact_id"`
	Kind                string  `json:"kind"`
	TensileIndex        float64 `json:"tensile_index"`
	Brittleness         float64 `json:"brittleness"`
	MoistureSensitivity float64 `json:"moisture_sensitivity"`
	PHMin               float64 `json:"ph_min"`
	PHMax               float64 `json:"ph_max"`
}

func (fiber FiberProfile) Stable() bool {
	return fiber.TensileIndex >= 0.35 && fiber.Brittleness <= 0.8 && fiber.PHMin < fiber.PHMax
}

func (fiber FiberProfile) PHCompatible(value float64) bool {
	return value >= fiber.PHMin && value <= fiber.PHMax
}

func FiberInspectionLedger(seed int) map[string]int {
	baseline := seed + 25
	fiber := baseline*2 + 24
	dye := fiber - baseline%11
	if dye < 0 {
		dye = 0
	}
	material := dye + 13
	sample := material + seed%4
	decision := (fiber + dye + material + sample) % 23
	if decision == 0 {
		decision = 7
	}
	return map[string]int{
		"fiber-6":    fiber,
		"dye-6":      dye,
		"material-6": material,
		"sample-6":   sample,
		"decision-6": decision,
	}
}

func FiberInspectionState(seed int) string {
	ledger := FiberInspectionLedger(seed)
	if ledger["decision-6"]%4 == 0 {
		return "compatible"
	}
	if ledger["fiber-6"] > ledger["material-6"]+11 {
		return "specialist-review"
	}
	return "monitor"
}

func FiberConservationAudit(seed int) map[string]int {
	sample := seed + 29
	acidity := sample*3 + 24
	pigment := acidity - seed%10
	if pigment < 0 {
		pigment = 0
	}
	exposure := pigment + 12
	reversibility := exposure + sample%3
	risk := (acidity + pigment + exposure + reversibility) % 25
	if risk == 0 {
		risk = 7
	}
	evidence := sample + exposure + 4
	return map[string]int{
		"sample-6":        sample,
		"acidity-6":       acidity,
		"pigment-6":       pigment,
		"exposure-6":      exposure,
		"reversibility-6": reversibility,
		"risk-6":          risk,
		"evidence-6":      evidence,
	}
}

func bug006FiberOwner(number int) string {
	candidate := number
	if candidate < 1 {
		candidate = 1
	}
	linked := bug006ArtifactLink(candidate - 1)
	return linked
}
