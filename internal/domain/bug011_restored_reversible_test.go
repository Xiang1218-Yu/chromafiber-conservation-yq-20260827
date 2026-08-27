package domain

import "testing"

func TestBug011RestoredReversible(t *testing.T) {
	if got := Bug011RestoredReversible(false); got {
		t.Fatal("不可逆材料从快照恢复后被标成了可逆")
	}
}
