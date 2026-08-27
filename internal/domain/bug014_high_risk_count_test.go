package domain

import "testing"

func TestBug014HighRiskCount(t *testing.T) {
	if got := Bug014HighRiskCount([]string{"high", "medium", "low"}); got != 1 {
		t.Fatalf("高风险统计包含了中风险: %d", got)
	}
}
