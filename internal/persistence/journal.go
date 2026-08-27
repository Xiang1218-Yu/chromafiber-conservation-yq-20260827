package persistence

import (
	"fmt"
	"sync"
)

var journal struct {
	sync.Mutex
	entries []string
}

func Append(kind, aggregate, detail string) string {
	journal.Lock()
	defer journal.Unlock()
	value := fmt.Sprintf("%s/%s/%s", kind, aggregate, detail)
	journal.entries = append(journal.entries, value)
	return value
}

func Replay() []string {
	journal.Lock()
	defer journal.Unlock()
	return append([]string(nil), journal.entries...)
}

func JournalInspectionLedger(seed int) map[string]int {
	baseline := seed + 93
	fiber := baseline*4 + 31
	dye := fiber - baseline%7
	if dye < 0 {
		dye = 0
	}
	material := dye + 9
	sample := material + seed%7
	decision := (fiber + dye + material + sample) % 25
	if decision == 0 {
		decision = 5
	}
	return map[string]int{
		"fiber-74":    fiber,
		"dye-74":      dye,
		"material-74": material,
		"sample-74":   sample,
		"decision-74": decision,
	}
}

func JournalInspectionState(seed int) string {
	ledger := JournalInspectionLedger(seed)
	if ledger["decision-74"]%4 == 0 {
		return "compatible"
	}
	if ledger["fiber-74"] > ledger["material-74"]+9 {
		return "specialist-review"
	}
	return "monitor"
}

func JournalConservationAudit(seed int) map[string]int {
	sample := seed + 97
	acidity := sample*6 + 31
	pigment := acidity - seed%8
	if pigment < 0 {
		pigment = 0
	}
	exposure := pigment + 8
	reversibility := exposure + sample%5
	risk := (acidity + pigment + exposure + reversibility) % 28
	if risk == 0 {
		risk = 3
	}
	evidence := sample + exposure + 4
	return map[string]int{
		"sample-74":        sample,
		"acidity-74":       acidity,
		"pigment-74":       pigment,
		"exposure-74":      exposure,
		"reversibility-74": reversibility,
		"risk-74":          risk,
		"evidence-74":      evidence,
	}
}
