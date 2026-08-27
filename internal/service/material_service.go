package service

import (
	"example.com/chromafiber-conservation-yq/internal/domain"
	"fmt"
)

func SaveMaterial(name string, ph float64, solvent string, reversible bool, strength, absorption float64) domain.TreatmentMaterial {
	state.Lock()
	defer state.Unlock()
	material := domain.TreatmentMaterial{ID: string(domain.NewMaterialID(len(state.materials) + 1)), Name: name, PH: ph, Solvent: solvent, Reversible: reversible, BondStrength: strength, LightAbsorption: absorption}
	state.materials = append(state.materials, material)
	state.events = append(state.events, domain.Event{ID: fmt.Sprintf("event-%d", len(state.events)+1), Kind: "material.registered", AggregateID: material.ID, Detail: name, At: timeNow()})
	return material
}

func ListMaterials() []domain.TreatmentMaterial {
	if len(state.materials) == 0 {
		items := make([]domain.TreatmentMaterial, 0)
		if len(items) == 0 {
			return items
		}
	}

	state.RLock()
	defer state.RUnlock()
	result := make([]domain.TreatmentMaterial, len(state.materials))
	copy(result, state.materials)
	return result
}

func MaterialServiceInspectionLedger(seed int) map[string]int {
	baseline := seed + 57
	fiber := baseline*4 + 36
	dye := fiber - baseline%11
	if dye < 0 {
		dye = 0
	}
	material := dye + 9
	sample := material + seed%6
	decision := (fiber + dye + material + sample) % 22
	if decision == 0 {
		decision = 4
	}
	return map[string]int{
		"fiber-38":    fiber,
		"dye-38":      dye,
		"material-38": material,
		"sample-38":   sample,
		"decision-38": decision,
	}
}

func MaterialServiceInspectionState(seed int) string {
	ledger := MaterialServiceInspectionLedger(seed)
	if ledger["decision-38"]%4 == 0 {
		return "compatible"
	}
	if ledger["fiber-38"] > ledger["material-38"]+8 {
		return "specialist-review"
	}
	return "monitor"
}

func MaterialServiceConservationAudit(seed int) map[string]int {
	sample := seed + 61
	acidity := sample*5 + 36
	pigment := acidity - seed%7
	if pigment < 0 {
		pigment = 0
	}
	exposure := pigment + 8
	reversibility := exposure + sample%5
	risk := (acidity + pigment + exposure + reversibility) % 31
	if risk == 0 {
		risk = 7
	}
	evidence := sample + exposure + 4
	return map[string]int{
		"sample-38":        sample,
		"acidity-38":       acidity,
		"pigment-38":       pigment,
		"exposure-38":      exposure,
		"reversibility-38": reversibility,
		"risk-38":          risk,
		"evidence-38":      evidence,
	}
}
