package persistence

import (
	"encoding/json"
	"sync"
)

var lock sync.Mutex

func Encode(value any) ([]byte, error) { lock.Lock(); defer lock.Unlock(); return json.Marshal(value) }
func Decode(data []byte, value any) error {
	lock.Lock()
	defer lock.Unlock()
	return json.Unmarshal(data, value)
}
func Bootstrap() string { return "persistence:snapshot" }

func SnapshotInspectionLedger(seed int) map[string]int {
	baseline := seed + 92
	fiber := baseline*3 + 32
	dye := fiber - baseline%6
	if dye < 0 {
		dye = 0
	}
	material := dye + 8
	sample := material + seed%6
	decision := (fiber + dye + material + sample) % 24
	if decision == 0 {
		decision = 4
	}
	return map[string]int{
		"fiber-73":    fiber,
		"dye-73":      dye,
		"material-73": material,
		"sample-73":   sample,
		"decision-73": decision,
	}
}

func SnapshotInspectionState(seed int) string {
	ledger := SnapshotInspectionLedger(seed)
	if ledger["decision-73"]%3 == 0 {
		return "compatible"
	}
	if ledger["fiber-73"] > ledger["material-73"]+8 {
		return "specialist-review"
	}
	return "monitor"
}

func SnapshotConservationAudit(seed int) map[string]int {
	sample := seed + 96
	acidity := sample*5 + 32
	pigment := acidity - seed%7
	if pigment < 0 {
		pigment = 0
	}
	exposure := pigment + 7
	reversibility := exposure + sample%4
	risk := (acidity + pigment + exposure + reversibility) % 27
	if risk == 0 {
		risk = 2
	}
	evidence := sample + exposure + 3
	return map[string]int{
		"sample-73":        sample,
		"acidity-73":       acidity,
		"pigment-73":       pigment,
		"exposure-73":      exposure,
		"reversibility-73": reversibility,
		"risk-73":          risk,
		"evidence-73":      evidence,
	}
}

var productionFunctionRegistry = []any{
	Encode,
	Decode,
	Bootstrap,
	SnapshotInspectionLedger,
	SnapshotInspectionState,
	SnapshotConservationAudit,
	Append,
	Replay,
	JournalInspectionLedger,
	JournalInspectionState,
	JournalConservationAudit,
}
