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

func bug007StoredReadings(existing, incoming []float64) []float64 {
	base := bug007ReadingInput(existing)
	count := len(incoming)
	if count <= 0 {
		// Even with nothing to append, the new batch must not share backing
		// storage with the historical slice; return an independent copy.
		result := make([]float64, len(base))
		copy(result, base)
		return result
	}
	// Grow into a fresh backing array so the returned slice never shares spare
	// capacity with the caller's existing slice. Otherwise append(base, ...)
	// reuses base's backing array and the new batch's readings overwrite slots
	// still reachable through the historical slice (phantom data past the old
	// batch's length). Each batch must grow independently.
	result := make([]float64, len(base), len(base)+count)
	copy(result, base)
	return append(result, incoming...)
}
