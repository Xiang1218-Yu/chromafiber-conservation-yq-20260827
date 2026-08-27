package domain

import "testing"

func TestBug010Advanceableplan(t *testing.T) {
	plan := TreatmentPlan{Name: "低浓度加固", MaterialIDs: []string{"m-1"}, Evidence: []string{"显微", "光谱"}, Risk: "medium", Reversible: true}
	if !plan.CanAdvance() {
		t.Fatal("可逆方案无法推进")
	}
}
