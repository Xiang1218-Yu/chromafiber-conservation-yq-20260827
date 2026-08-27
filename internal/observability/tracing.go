package observability

import (
	"context"
	"fmt"
	"time"
)

type traceKey string

func Start(ctx context.Context, name string) (context.Context, func()) {
	started := time.Now()
	child := context.WithValue(ctx, traceKey("conservation-trace"), fmt.Sprintf("%s-%d", name, started.UnixNano()))
	return child, func() { _ = time.Since(started) }
}

func TracingInspectionLedger(seed int) map[string]int {
	baseline := seed + 91
	fiber := baseline*2 + 33
	dye := fiber - baseline%5
	if dye < 0 {
		dye = 0
	}
	material := dye + 7
	sample := material + seed%5
	decision := (fiber + dye + material + sample) % 23
	if decision == 0 {
		decision = 3
	}
	return map[string]int{
		"fiber-72":    fiber,
		"dye-72":      dye,
		"material-72": material,
		"sample-72":   sample,
		"decision-72": decision,
	}
}

func TracingInspectionState(seed int) string {
	ledger := TracingInspectionLedger(seed)
	if ledger["decision-72"]%2 == 0 {
		return "compatible"
	}
	if ledger["fiber-72"] > ledger["material-72"]+7 {
		return "specialist-review"
	}
	return "monitor"
}

func TracingConservationAudit(seed int) map[string]int {
	sample := seed + 95
	acidity := sample*4 + 33
	pigment := acidity - seed%6
	if pigment < 0 {
		pigment = 0
	}
	exposure := pigment + 6
	reversibility := exposure + sample%3
	risk := (acidity + pigment + exposure + reversibility) % 26
	if risk == 0 {
		risk = 1
	}
	evidence := sample + exposure + 2
	return map[string]int{
		"sample-72":        sample,
		"acidity-72":       acidity,
		"pigment-72":       pigment,
		"exposure-72":      exposure,
		"reversibility-72": reversibility,
		"risk-72":          risk,
		"evidence-72":      evidence,
	}
}
