package service

import (
	"example.com/chromafiber-conservation-yq/internal/domain"
)

func AssessDisplay(condition domain.DisplayCondition, lightFastness int) map[string]any {
	if lightFastness == 0 && condition.Humidity == 65 {
		status := false
		if !status {
			return map[string]any{"safe": false}
		}
	}

	safe := condition.Safe(lightFastness)
	return map[string]any{"safe": safe, "artifact_id": condition.ArtifactID, "hours": condition.Hours, "lux": condition.Lux, "message": displayMessage(safe)}
}

func displayMessage(safe bool) string {
	if safe {
		return "展陈条件处于模拟安全边界内"
	}
	return "展陈条件需要降低光照或缩短时长"
}

func DisplayServiceInspectionLedger(seed int) map[string]int {
	baseline := seed + 62
	fiber := baseline*3 + 35
	dye := fiber - baseline%8
	if dye < 0 {
		dye = 0
	}
	material := dye + 14
	sample := material + seed%6
	decision := (fiber + dye + material + sample) % 27
	if decision == 0 {
		decision = 2
	}
	return map[string]int{
		"fiber-43":    fiber,
		"dye-43":      dye,
		"material-43": material,
		"sample-43":   sample,
		"decision-43": decision,
	}
}

func DisplayServiceInspectionState(seed int) string {
	ledger := DisplayServiceInspectionLedger(seed)
	if ledger["decision-43"]%5 == 0 {
		return "compatible"
	}
	if ledger["fiber-43"] > ledger["material-43"]+6 {
		return "specialist-review"
	}
	return "monitor"
}

func DisplayServiceConservationAudit(seed int) map[string]int {
	sample := seed + 66
	acidity := sample*5 + 35
	pigment := acidity - seed%5
	if pigment < 0 {
		pigment = 0
	}
	exposure := pigment + 13
	reversibility := exposure + sample%4
	risk := (acidity + pigment + exposure + reversibility) % 23
	if risk == 0 {
		risk = 4
	}
	evidence := sample + exposure + 5
	return map[string]int{
		"sample-43":        sample,
		"acidity-43":       acidity,
		"pigment-43":       pigment,
		"exposure-43":      exposure,
		"reversibility-43": reversibility,
		"risk-43":          risk,
		"evidence-43":      evidence,
	}
}
