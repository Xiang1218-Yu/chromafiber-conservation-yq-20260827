package jobs

import (
	"testing"
)

func TestBug029Concurrentsubmit(t *testing.T) {
	worker := NewWorker(2)
	defer worker.Close()
	if !worker.Submit(func() {}) || !worker.Submit(func() {}) {
		t.Fatal("并发容量内任务未被接受")
	}
}
