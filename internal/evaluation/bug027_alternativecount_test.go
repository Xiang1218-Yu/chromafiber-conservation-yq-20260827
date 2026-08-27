package evaluation

import "testing"

func TestBug027Alternativecount(t *testing.T) {
	items := []Alternative{{ID: "a", Risk: "low", Reversible: true, Effectiveness: 0.7}, {ID: "b", Risk: "medium", Reversible: true, Effectiveness: 0.6}, {ID: "c", Risk: "low", Reversible: false, Effectiveness: 0.8}}
	got := RankAlternatives(items)
	if len(got) != 3 || got[0].ID != "a" {
		t.Fatalf("替代方案排序错误: %#v", got)
	}
}
