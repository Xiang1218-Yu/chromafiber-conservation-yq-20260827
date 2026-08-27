package domain

import "testing"

func TestBug021DyesForArtifact(t *testing.T) {
	dyes := []DyeSystem{{ID: "d1", ArtifactID: "artifact-1"}, {ID: "d2", ArtifactID: "artifact-2"}}
	got := Bug021DyesForArtifact(dyes, "artifact-1")
	if len(got) != 1 || got[0].ID != "d1" {
		t.Fatalf("染料筛选返回了其他文物的记录: %+v", got)
	}
}
