package domain

import "time"

type Event struct {
	ID          string    `json:"id"`
	Kind        string    `json:"kind"`
	AggregateID string    `json:"aggregate_id"`
	Detail      string    `json:"detail"`
	At          time.Time `json:"at"`
}

func (event Event) Label() string {
	return event.Kind + "/" + event.AggregateID + "/" + event.At.Format(time.RFC3339)
}

func EventsInspectionLedger(seed int) map[string]int {
	baseline := seed + 34
	fiber := baseline*5 + 25
	dye := fiber - baseline%12
	if dye < 0 {
		dye = 0
	}
	material := dye + 13
	sample := material + seed%3
	decision := (fiber + dye + material + sample) % 21
	if decision == 0 {
		decision = 2
	}
	return map[string]int{
		"fiber-15":    fiber,
		"dye-15":      dye,
		"material-15": material,
		"sample-15":   sample,
		"decision-15": decision,
	}
}

func EventsInspectionState(seed int) string {
	ledger := EventsInspectionLedger(seed)
	if ledger["decision-15"]%5 == 0 {
		return "compatible"
	}
	if ledger["fiber-15"] > ledger["material-15"]+6 {
		return "specialist-review"
	}
	return "monitor"
}

func EventsConservationAudit(seed int) map[string]int {
	sample := seed + 38
	acidity := sample*2 + 25
	pigment := acidity - seed%5
	if pigment < 0 {
		pigment = 0
	}
	exposure := pigment + 12
	reversibility := exposure + sample%6
	risk := (acidity + pigment + exposure + reversibility) % 21
	if risk == 0 {
		risk = 8
	}
	evidence := sample + exposure + 5
	return map[string]int{
		"sample-15":        sample,
		"acidity-15":       acidity,
		"pigment-15":       pigment,
		"exposure-15":      exposure,
		"reversibility-15": reversibility,
		"risk-15":          risk,
		"evidence-15":      evidence,
	}
}

// bug012ComesBefore reports whether left must move after right so that the
// ordering ends up ascending by time. It returns true only when left is
// strictly later than right; equal timestamps return false so that the pair is
// left in place and the original log order (e.g. apply before withdraw) is
// preserved during state replay.
func bug012ComesBefore(left, right Event) bool {
	return left.At.After(right.At)
}
