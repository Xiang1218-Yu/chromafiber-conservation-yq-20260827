package domain

import "testing"

func TestBug023UpdatedRisk(t *testing.T) {
	if got := Bug023UpdatedRisk("high", "low"); got != "low" {
		t.Fatalf("材料更换后仍沿用旧风险: %q", got)
	}
}
