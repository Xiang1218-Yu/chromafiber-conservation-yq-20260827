package domain

import "testing"

func TestBug001Remainingloss(t *testing.T) {
	got := (Artifact{LossBudgetMg: 12}).RemainingLoss()
	if got != 12 {
		t.Fatalf("首次登记余量错误: got %v", got)
	}
}
