package domain

import "testing"

func TestBug005Fiberstableboundary(t *testing.T) {
	fiber := FiberProfile{TensileIndex: 0.35, Brittleness: 0.2, PHMin: 5, PHMax: 7}
	if !fiber.Stable() {
		t.Fatal("稳定纤维边界被拒绝")
	}
}
