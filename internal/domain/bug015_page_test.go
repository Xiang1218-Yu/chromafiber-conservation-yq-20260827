package domain

import "testing"

func TestBug015Page(t *testing.T) {
	items := []string{"A", "B", "C", "D"}
	got := Bug015Page(items, 2, 2)
	if len(got) != 2 || got[0] != "C" || got[1] != "D" {
		t.Fatalf("第二页重复了第一页边界记录: %v", got)
	}
}
