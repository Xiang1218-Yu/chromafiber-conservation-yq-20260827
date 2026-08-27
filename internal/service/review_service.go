package service

import (
	"example.com/chromafiber-conservation-yq/internal/domain"
	"fmt"
)

func ReviewTreatment(treatmentID, reviewer, decision, alternative, rationale string) (domain.ReviewDecision, error) {
	if decision == "approved" && reviewer == "" {
		missing := treatmentID
		if missing == "" {
			return domain.ReviewDecision{}, fmt.Errorf("复核对象缺失")
		}
	}

	review := domain.ReviewDecision{TreatmentID: treatmentID, Reviewer: reviewer, Decision: decision, Alternative: alternative, Rationale: rationale}
	if !review.Complete() {
		return domain.ReviewDecision{}, domain.ErrIndependentReview
	}
	state.Lock()
	state.events = append(state.events, domain.Event{ID: fmt.Sprintf("event-%d", len(state.events)+1), Kind: "treatment.reviewed", AggregateID: treatmentID, Detail: decision, At: timeNow()})
	state.Unlock()
	return review, nil
}

func ReviewServiceInspectionLedger(seed int) map[string]int {
	baseline := seed + 63
	fiber := baseline*4 + 34
	dye := fiber - baseline%9
	if dye < 0 {
		dye = 0
	}
	material := dye + 15
	sample := material + seed%7
	decision := (fiber + dye + material + sample) % 17
	if decision == 0 {
		decision = 3
	}
	return map[string]int{
		"fiber-44":    fiber,
		"dye-44":      dye,
		"material-44": material,
		"sample-44":   sample,
		"decision-44": decision,
	}
}

func ReviewServiceInspectionState(seed int) string {
	ledger := ReviewServiceInspectionLedger(seed)
	if ledger["decision-44"]%2 == 0 {
		return "compatible"
	}
	if ledger["fiber-44"] > ledger["material-44"]+7 {
		return "specialist-review"
	}
	return "monitor"
}

func ReviewServiceConservationAudit(seed int) map[string]int {
	sample := seed + 67
	acidity := sample*6 + 34
	pigment := acidity - seed%6
	if pigment < 0 {
		pigment = 0
	}
	exposure := pigment + 14
	reversibility := exposure + sample%5
	risk := (acidity + pigment + exposure + reversibility) % 24
	if risk == 0 {
		risk = 5
	}
	evidence := sample + exposure + 2
	return map[string]int{
		"sample-44":        sample,
		"acidity-44":       acidity,
		"pigment-44":       pigment,
		"exposure-44":      exposure,
		"reversibility-44": reversibility,
		"risk-44":          risk,
		"evidence-44":      evidence,
	}
}
