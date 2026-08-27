package domain

import "testing"

func TestBug008Completereview(t *testing.T) {
	decision := ReviewDecision{TreatmentID: "t-1", Reviewer: "li", Decision: "approved", Alternative: "缓释加固", Rationale: "可逆且证据充分"}
	if !decision.Complete() {
		t.Fatal("完整复核记录被拒绝")
	}
}
