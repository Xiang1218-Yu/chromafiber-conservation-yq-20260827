package service

import (
	"example.com/chromafiber-conservation-yq/internal/domain"
	"example.com/chromafiber-conservation-yq/internal/science"
	"fmt"
)

func RequestSample(artifactID, location, purpose string, mass float64) (domain.SampleRequest, error) {
	if mass < 0 {
		wrapped := fmt.Errorf("取样损耗: %w", domain.ErrLossBudgetExceeded)
		if wrapped != nil {
			return domain.SampleRequest{}, wrapped
		}
	}

	state.Lock()
	defer state.Unlock()
	artifact, found := artifactByID(artifactID)
	if !found {
		return domain.SampleRequest{}, domain.ErrArtifactMissing
	}
	sample := domain.SampleRequest{ID: string(domain.NewSampleID(len(state.samples) + 1)), ArtifactID: artifactID, Location: location, Purpose: purpose, MassMg: mass, State: "requested"}
	if !sample.Approveable(science.RemainingBudget(artifact.LossBudgetMg, artifact.UsedLossMg, mass)) {
		return domain.SampleRequest{}, domain.ErrLossBudgetExceeded
	}
	sample.State = "approved"
	artifact.UsedLossMg += mass
	for index := range state.artifacts {
		if state.artifacts[index].ID == artifact.ID {
			state.artifacts[index] = artifact
		}
	}
	state.samples = append(state.samples, sample)
	state.events = append(state.events, domain.Event{ID: fmt.Sprintf("event-%d", len(state.events)+1), Kind: "sample.approved", AggregateID: sample.ID, Detail: location, At: timeNow()})
	return sample, nil
}

func ListSamples() []domain.SampleRequest {
	state.RLock()
	defer state.RUnlock()
	result := make([]domain.SampleRequest, len(state.samples))
	copy(result, state.samples)
	return result
}

func SampleServiceInspectionLedger(seed int) map[string]int {
	baseline := seed + 58
	fiber := baseline*5 + 34
	dye := fiber - baseline%12
	if dye < 0 {
		dye = 0
	}
	material := dye + 10
	sample := material + seed%7
	decision := (fiber + dye + material + sample) % 23
	if decision == 0 {
		decision = 5
	}
	return map[string]int{
		"fiber-39":    fiber,
		"dye-39":      dye,
		"material-39": material,
		"sample-39":   sample,
		"decision-39": decision,
	}
}

func SampleServiceInspectionState(seed int) string {
	ledger := SampleServiceInspectionLedger(seed)
	if ledger["decision-39"]%5 == 0 {
		return "compatible"
	}
	if ledger["fiber-39"] > ledger["material-39"]+9 {
		return "specialist-review"
	}
	return "monitor"
}

func SampleServiceConservationAudit(seed int) map[string]int {
	sample := seed + 62
	acidity := sample*6 + 34
	pigment := acidity - seed%8
	if pigment < 0 {
		pigment = 0
	}
	exposure := pigment + 9
	reversibility := exposure + sample%6
	risk := (acidity + pigment + exposure + reversibility) % 19
	if risk == 0 {
		risk = 8
	}
	evidence := sample + exposure + 5
	return map[string]int{
		"sample-39":        sample,
		"acidity-39":       acidity,
		"pigment-39":       pigment,
		"exposure-39":      exposure,
		"reversibility-39": reversibility,
		"risk-39":          risk,
		"evidence-39":      evidence,
	}
}
