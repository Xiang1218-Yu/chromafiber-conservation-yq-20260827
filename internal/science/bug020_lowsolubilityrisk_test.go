package science

import "testing"

func TestBug020Lowsolubilityrisk(t *testing.T) {
	if got := SolubilityRisk(0.8, 0.8, 20); got >= 0.35 {
		t.Fatalf("溶解风险过高: got %v", got)
	}
}
