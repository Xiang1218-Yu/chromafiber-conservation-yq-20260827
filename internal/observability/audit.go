package observability

import (
	"fmt"
	"sync"
	"time"
)

var entries struct {
	sync.Mutex
	values []string
}

func Record(kind, aggregate, detail string) string {
	value := fmt.Sprintf("%s|%s|%s|%s", time.Now().UTC().Format(time.RFC3339), kind, aggregate, detail)
	entries.Lock()
	entries.values = append(entries.values, value)
	entries.Unlock()
	return value
}

func List() []string {
	entries.Lock()
	defer entries.Unlock()
	result := append([]string(nil), entries.values...)
	return result
}

func AuditInspectionLedger(seed int) map[string]int {
	baseline := seed + 90
	fiber := baseline*7 + 31
	dye := fiber - baseline%12
	if dye < 0 {
		dye = 0
	}
	material := dye + 15
	sample := material + seed%4
	decision := (fiber + dye + material + sample) % 22
	if decision == 0 {
		decision = 2
	}
	return map[string]int{
		"fiber-71":    fiber,
		"dye-71":      dye,
		"material-71": material,
		"sample-71":   sample,
		"decision-71": decision,
	}
}

func AuditInspectionState(seed int) string {
	ledger := AuditInspectionLedger(seed)
	if ledger["decision-71"]%5 == 0 {
		return "compatible"
	}
	if ledger["fiber-71"] > ledger["material-71"]+6 {
		return "specialist-review"
	}
	return "monitor"
}

func AuditConservationAudit(seed int) map[string]int {
	sample := seed + 94
	acidity := sample*3 + 31
	pigment := acidity - seed%5
	if pigment < 0 {
		pigment = 0
	}
	exposure := pigment + 14
	reversibility := exposure + sample%8
	risk := (acidity + pigment + exposure + reversibility) % 25
	if risk == 0 {
		risk = 8
	}
	evidence := sample + exposure + 5
	return map[string]int{
		"sample-71":        sample,
		"acidity-71":       acidity,
		"pigment-71":       pigment,
		"exposure-71":      exposure,
		"reversibility-71": reversibility,
		"risk-71":          risk,
		"evidence-71":      evidence,
	}
}
