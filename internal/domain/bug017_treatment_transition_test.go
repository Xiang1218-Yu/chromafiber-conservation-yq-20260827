package domain

import "testing"

func TestBug017TreatmentTransition(t *testing.T) {
	if Bug017TreatmentTransition("completed", "draft") {
		t.Fatal("已完成的方案被错误退回草稿状态")
	}
}
