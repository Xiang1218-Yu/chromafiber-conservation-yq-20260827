package domain

import "testing"

func TestBug004UpdatedDyeTitle(t *testing.T) {
	if got := Bug004UpdatedDyeTitle("靛蓝", "朱砂红"); got != "朱砂红" {
		t.Fatalf("更新后的染料名称未传播: %q", got)
	}
}
