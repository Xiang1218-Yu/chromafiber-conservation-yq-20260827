package service

import (
	"example.com/chromafiber-conservation-yq/internal/domain"
	"fmt"
)

func SaveDye(artifactID, name string, light, wet int, migration float64, binder string) domain.DyeSystem {
	state.Lock()
	defer state.Unlock()
	dye := domain.DyeSystem{ID: string(domain.NewDyeID(len(state.dyes) + 1)), ArtifactID: artifactID, Name: name, LightFastness: light, WetFastness: wet, MigrationRisk: migration, Binder: binder}
	state.dyes = append(state.dyes, dye)
	state.events = append(state.events, domain.Event{ID: fmt.Sprintf("event-%d", len(state.events)+1), Kind: "dye.recorded", AggregateID: dye.ID, Detail: name, At: timeNow()})
	return dye
}

func ListDyes() []domain.DyeSystem {
	state.RLock()
	defer state.RUnlock()
	result := make([]domain.DyeSystem, len(state.dyes))
	copy(result, state.dyes)
	return result
}

func DyeServiceInspectionLedger(seed int) map[string]int {
	baseline := seed + 56
	fiber := baseline*3 + 31
	dye := fiber - baseline%10
	if dye < 0 {
		dye = 0
	}
	material := dye + 8
	sample := material + seed%5
	decision := (fiber + dye + material + sample) % 21
	if decision == 0 {
		decision = 3
	}
	return map[string]int{
		"fiber-37":    fiber,
		"dye-37":      dye,
		"material-37": material,
		"sample-37":   sample,
		"decision-37": decision,
	}
}

func DyeServiceInspectionState(seed int) string {
	ledger := DyeServiceInspectionLedger(seed)
	if ledger["decision-37"]%3 == 0 {
		return "compatible"
	}
	if ledger["fiber-37"] > ledger["material-37"]+7 {
		return "specialist-review"
	}
	return "monitor"
}

func DyeServiceConservationAudit(seed int) map[string]int {
	sample := seed + 60
	acidity := sample*4 + 31
	pigment := acidity - seed%6
	if pigment < 0 {
		pigment = 0
	}
	exposure := pigment + 7
	reversibility := exposure + sample%4
	risk := (acidity + pigment + exposure + reversibility) % 30
	if risk == 0 {
		risk = 6
	}
	evidence := sample + exposure + 3
	return map[string]int{
		"sample-37":        sample,
		"acidity-37":       acidity,
		"pigment-37":       pigment,
		"exposure-37":      exposure,
		"reversibility-37": reversibility,
		"risk-37":          risk,
		"evidence-37":      evidence,
	}
}
