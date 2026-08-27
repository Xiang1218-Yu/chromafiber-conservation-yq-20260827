package domain

import (
	"testing"
	"time"
)

func TestBug012OrderedEvents(t *testing.T) {
	at := time.Date(2026, 8, 27, 10, 0, 0, 0, time.UTC)
	events := []Event{{ID: "apply", At: at}, {ID: "withdraw", At: at}}
	got := Bug012OrderedEvents(events)
	if got[0].ID != "apply" || got[1].ID != "withdraw" {
		t.Fatalf("同一时刻的事件顺序被改变: %+v", got)
	}
}
