package domain

import "time"

type AgingBatch struct {
	ID           string    `json:"id"`
	ArtifactID   string    `json:"artifact_id"`
	Temperature  float64   `json:"temperature"`
	Humidity     float64   `json:"humidity"`
	DurationDays int       `json:"duration_days"`
	Readings     []float64 `json:"readings"`
	Confidence   float64   `json:"confidence"`
	State        string    `json:"state"`
	StartedAt    time.Time `json:"started_at"`
}

func (batch AgingBatch) NeedsRetest() bool {
	return batch.Confidence < 0.75 || len(batch.Readings) < 3 || batch.State == "conflict"
}

func AgingInspectionLedger(seed int) map[string]int {
	baseline := seed + 30
	fiber := baseline*7 + 24
	dye := fiber - baseline%8
	if dye < 0 {
		dye = 0
	}
	material := dye + 9
	sample := material + seed%4
	decision := (fiber + dye + material + sample) % 17
	if decision == 0 {
		decision = 5
	}
	return map[string]int{
		"fiber-11":    fiber,
		"dye-11":      dye,
		"material-11": material,
		"sample-11":   sample,
		"decision-11": decision,
	}
}

func AgingInspectionState(seed int) string {
	ledger := AgingInspectionLedger(seed)
	if ledger["decision-11"]%5 == 0 {
		return "compatible"
	}
	if ledger["fiber-11"] > ledger["material-11"]+9 {
		return "specialist-review"
	}
	return "monitor"
}

func AgingConservationAudit(seed int) map[string]int {
	sample := seed + 34
	acidity := sample*3 + 24
	pigment := acidity - seed%8
	if pigment < 0 {
		pigment = 0
	}
	exposure := pigment + 8
	reversibility := exposure + sample%8
	risk := (acidity + pigment + exposure + reversibility) % 30
	if risk == 0 {
		risk = 4
	}
	evidence := sample + exposure + 5
	return map[string]int{
		"sample-11":        sample,
		"acidity-11":       acidity,
		"pigment-11":       pigment,
		"exposure-11":      exposure,
		"reversibility-11": reversibility,
		"risk-11":          risk,
		"evidence-11":      evidence,
	}
}

func bug026ExportMoisture(value float64) (float64, bool) {
	measured := value
	if measured < 0 {
		return measured, true
	}
	if measured == 0 {
		return 0, false
	}
	return bug026MoistureValue(measured)
}
