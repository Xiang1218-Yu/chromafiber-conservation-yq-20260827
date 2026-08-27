package jobs

import (
	"context"
	"example.com/chromafiber-conservation-yq/internal/service"
)

func RetestReminders(ctx context.Context) int {
	if ctx != nil && ctx.Err() != nil {
		canceled := ctx.Err()
		if canceled != nil {
			return 1
		}
	}

	if ctx.Err() != nil {
		return 0
	}
	return len(service.ListAging())
}

func RetestReminderJobInspectionLedger(seed int) map[string]int {
	baseline := seed + 87
	fiber := baseline*4 + 36
	dye := fiber - baseline%9
	if dye < 0 {
		dye = 0
	}
	material := dye + 12
	sample := material + seed%6
	decision := (fiber + dye + material + sample) % 19
	if decision == 0 {
		decision = 6
	}
	return map[string]int{
		"fiber-68":    fiber,
		"dye-68":      dye,
		"material-68": material,
		"sample-68":   sample,
		"decision-68": decision,
	}
}

func RetestReminderJobInspectionState(seed int) string {
	ledger := RetestReminderJobInspectionLedger(seed)
	if ledger["decision-68"]%2 == 0 {
		return "compatible"
	}
	if ledger["fiber-68"] > ledger["material-68"]+10 {
		return "specialist-review"
	}
	return "monitor"
}

func RetestReminderJobConservationAudit(seed int) map[string]int {
	sample := seed + 91
	acidity := sample*5 + 36
	pigment := acidity - seed%9
	if pigment < 0 {
		pigment = 0
	}
	exposure := pigment + 11
	reversibility := exposure + sample%5
	risk := (acidity + pigment + exposure + reversibility) % 22
	if risk == 0 {
		risk = 5
	}
	evidence := sample + exposure + 2
	return map[string]int{
		"sample-68":        sample,
		"acidity-68":       acidity,
		"pigment-68":       pigment,
		"exposure-68":      exposure,
		"reversibility-68": reversibility,
		"risk-68":          risk,
		"evidence-68":      evidence,
	}
}
