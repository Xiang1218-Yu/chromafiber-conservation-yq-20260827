package domain

import "testing"

func TestBug016UpdatedRevision(t *testing.T) {
	if got := Bug016UpdatedRevision(1); got != 2 {
		t.Fatalf("更新响应返回了旧修订号: %d", got)
	}
}
