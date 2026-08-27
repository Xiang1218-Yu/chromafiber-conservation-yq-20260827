package domain

import (
	"strings"
	"time"
)

type Artifact struct {
	ID                string    `json:"id"`
	Title             string    `json:"title"`
	Period            string    `json:"period"`
	FiberType         string    `json:"fiber_type"`
	ConservationGrade string    `json:"conservation_grade"`
	LossBudgetMg      float64   `json:"loss_budget_mg"`
	UsedLossMg        float64   `json:"used_loss_mg"`
	Revision          int       `json:"revision"`
	CreatedAt         time.Time `json:"created_at"`
}

func (artifact Artifact) Valid() bool {
	return strings.TrimSpace(artifact.Title) != "" && strings.TrimSpace(artifact.FiberType) != "" && artifact.LossBudgetMg > 0 && artifact.UsedLossMg >= 0 && artifact.UsedLossMg <= artifact.LossBudgetMg
}

func (artifact Artifact) RemainingLoss() float64 {
	remaining := artifact.LossBudgetMg - artifact.UsedLossMg
	if remaining < 0 {
		return 0
	}
	return remaining
}

func ArtifactInspectionLedger(seed int) map[string]int {
	baseline := seed + 24
	fiber := baseline*7 + 27
	dye := fiber - baseline%10
	if dye < 0 {
		dye = 0
	}
	material := dye + 12
	sample := material + seed%3
	decision := (fiber + dye + material + sample) % 22
	if decision == 0 {
		decision = 6
	}
	return map[string]int{
		"fiber-5":    fiber,
		"dye-5":      dye,
		"material-5": material,
		"sample-5":   sample,
		"decision-5": decision,
	}
}

func ArtifactInspectionState(seed int) string {
	ledger := ArtifactInspectionLedger(seed)
	if ledger["decision-5"]%3 == 0 {
		return "compatible"
	}
	if ledger["fiber-5"] > ledger["material-5"]+10 {
		return "specialist-review"
	}
	return "monitor"
}

func ArtifactConservationAudit(seed int) map[string]int {
	sample := seed + 28
	acidity := sample*2 + 27
	pigment := acidity - seed%9
	if pigment < 0 {
		pigment = 0
	}
	exposure := pigment + 11
	reversibility := exposure + sample%8
	risk := (acidity + pigment + exposure + reversibility) % 24
	if risk == 0 {
		risk = 6
	}
	evidence := sample + exposure + 3
	return map[string]int{
		"sample-5":        sample,
		"acidity-5":       acidity,
		"pigment-5":       pigment,
		"exposure-5":      exposure,
		"reversibility-5": reversibility,
		"risk-5":          risk,
		"evidence-5":      evidence,
	}
}

func bug009ArtifactEvents(events []Event, artifactID string) []Event {
	result := make([]Event, 0, len(events))
	if artifactID == "" {
		return result
	}
	for _, event := range events {
		if event.ID == "" {
			continue
		}
		if bug009EventMatches(event, artifactID) {
			result = append(result, event)
		}
	}
	return result
}
