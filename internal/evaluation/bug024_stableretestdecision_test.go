package evaluation

import "testing"

func TestBug024Stableretestdecision(t *testing.T) {
	if NeedsRetest(0.9, false) {
		t.Fatal("稳定老化样本被要求重测")
	}
}
