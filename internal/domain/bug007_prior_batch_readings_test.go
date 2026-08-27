package domain

import "testing"

func TestBug007PriorBatchReadings(t *testing.T) {
	previous := make([]float64, 2, 4)
	previous[0], previous[1] = 20, 21
	prior, current := Bug007PriorBatchReadings(previous, []float64{22})
	if len(current) != 3 || len(prior) != 2 {
		t.Fatalf("读数数量异常: prior=%v current=%v", prior, current)
	}
	expanded := prior[:cap(prior)]
	if expanded[2] != 0 {
		t.Fatalf("历史批次被新读数覆盖: %v", expanded)
	}
}
