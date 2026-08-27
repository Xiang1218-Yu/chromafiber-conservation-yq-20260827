package domain

import "testing"

func TestBug013ConfiguredDisplayHours(t *testing.T) {
	if got := Bug013ConfiguredDisplayHours(48); got != 48 {
		t.Fatalf("展示时长配置未生效: %v", got)
	}
}
