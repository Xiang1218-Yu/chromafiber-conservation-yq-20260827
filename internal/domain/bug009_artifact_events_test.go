package domain

import (
	"testing"
	"time"
)

func TestBug009ArtifactEvents(t *testing.T) {
	now := time.Now()
	events := []Event{{ID: "1", AggregateID: "artifact-1", At: now}, {ID: "2", AggregateID: "", At: now}, {ID: "3", AggregateID: "artifact-2", At: now}}
	got := Bug009ArtifactEvents(events, "artifact-1")
	if len(got) != 1 || got[0].ID != "1" {
		t.Fatalf("事件筛选混入了其他档案: %+v", got)
	}
}
