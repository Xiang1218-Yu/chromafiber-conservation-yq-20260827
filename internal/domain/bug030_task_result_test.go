package domain

import "testing"

func TestBug030TaskResult(t *testing.T) {
	if got := Bug030TaskResult(true); got != "retry" {
		t.Fatalf("临时失败的任务没有进入重试状态: %q", got)
	}
}
