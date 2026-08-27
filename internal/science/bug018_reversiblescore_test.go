package science

import "testing"

func TestBug018Reversiblescore(t *testing.T) {
	got := ReversibilityScore(true, 0.1, 0.2)
	if got < 0.8 {
		t.Fatalf("可逆性评分过低: got %v", got)
	}
}
