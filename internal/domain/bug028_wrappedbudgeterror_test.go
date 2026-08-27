package domain

import (
	"fmt"
	"testing"
)

func TestBug028Wrappedbudgeterror(t *testing.T) {
	err := fmt.Errorf("请求样本: %w", ErrLossBudgetExceeded)
	if got := ErrorCode(err); got != "loss_budget_exceeded" {
		t.Fatalf("错误码错误: got %s", got)
	}
}
