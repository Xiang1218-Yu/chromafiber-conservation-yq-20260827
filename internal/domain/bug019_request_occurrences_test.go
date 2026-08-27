package domain

import "testing"

func TestBug019RequestOccurrences(t *testing.T) {
	if got := Bug019RequestOccurrences([]string{"sample-7", "sample-7"}, "sample-7"); got != 1 {
		t.Fatalf("重复请求被记录了多次: %d", got)
	}
}
