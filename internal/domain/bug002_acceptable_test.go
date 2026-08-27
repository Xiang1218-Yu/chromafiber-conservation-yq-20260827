package domain

import "testing"

func TestBug002Acceptable(t *testing.T) {
	assessment := CompatibilityAssessment{PHScore: 0.7, SolubilityScore: 0.7, ReversibilityScore: 0.5, Risk: "low"}
	if !assessment.Acceptable() {
		t.Fatal("合格边界评估被拒绝")
	}
}
