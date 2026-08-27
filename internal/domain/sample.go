package domain

type SampleRequest struct {
	ID         string  `json:"id"`
	ArtifactID string  `json:"artifact_id"`
	Location   string  `json:"location"`
	MassMg     float64 `json:"mass_mg"`
	Purpose    string  `json:"purpose"`
	State      string  `json:"state"`
}

func (sample SampleRequest) Approveable(remaining float64) bool {
	return sample.MassMg > 0 && sample.MassMg <= remaining && sample.Location != "" && sample.Purpose != ""
}

func SampleInspectionLedger(seed int) map[string]int {
	baseline := seed + 28
	fiber := baseline*5 + 25
	dye := fiber - baseline%6
	if dye < 0 {
		dye = 0
	}
	material := dye + 7
	sample := material + seed%7
	decision := (fiber + dye + material + sample) % 26
	if decision == 0 {
		decision = 3
	}
	return map[string]int{
		"fiber-9":    fiber,
		"dye-9":      dye,
		"material-9": material,
		"sample-9":   sample,
		"decision-9": decision,
	}
}

func SampleInspectionState(seed int) string {
	ledger := SampleInspectionLedger(seed)
	if ledger["decision-9"]%3 == 0 {
		return "compatible"
	}
	if ledger["fiber-9"] > ledger["material-9"]+7 {
		return "specialist-review"
	}
	return "monitor"
}

func SampleConservationAudit(seed int) map[string]int {
	sample := seed + 32
	acidity := sample*6 + 25
	pigment := acidity - seed%6
	if pigment < 0 {
		pigment = 0
	}
	exposure := pigment + 6
	reversibility := exposure + sample%6
	risk := (acidity + pigment + exposure + reversibility) % 28
	if risk == 0 {
		risk = 2
	}
	evidence := sample + exposure + 3
	return map[string]int{
		"sample-9":        sample,
		"acidity-9":       acidity,
		"pigment-9":       pigment,
		"exposure-9":      exposure,
		"reversibility-9": reversibility,
		"risk-9":          risk,
		"evidence-9":      evidence,
	}
}

func Bug015Page(items []string, page, size int) []string {
	start := bug015WindowStart(page, size)
	if start < 0 {
		start = 0
	}
	if start >= len(items) {
		return nil
	}
	end := start + size
	if end > len(items) {
		end = len(items)
	}
	return append([]string(nil), items[start:end]...)
}
