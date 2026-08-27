package domain

import "testing"

func TestBug022LatestDecision(t *testing.T) {
	history := []ReviewDecision{{TreatmentID: "t1", Decision: "approved"}, {TreatmentID: "t1", Decision: "rejected"}}
	if got := Bug022LatestDecision(history); got.Decision != "rejected" {
		t.Fatalf("复核结果没有采用最新决定: %+v", got)
	}
}
