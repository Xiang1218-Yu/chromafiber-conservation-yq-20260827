package domain

import "testing"

func TestBug021DyeMatchesFiltersByArtifact(t *testing.T) {
	dyes := []DyeSystem{
		{ID: "d1", ArtifactID: "artifact-1", Name: "苏木媒染红"},
		{ID: "d2", ArtifactID: "artifact-2", Name: "靛蓝"},
	}
	got := Bug021DyesForArtifact(dyes, "artifact-1")
	if len(got) != 1 || got[0].ID != "d1" {
		t.Fatalf("expected only d1 for artifact-1, got %+v", got)
	}
	got2 := Bug021DyesForArtifact(dyes, "artifact-2")
	if len(got2) != 1 || got2[0].ID != "d2" {
		t.Fatalf("expected only d2 for artifact-2, got %+v", got2)
	}
	if empty := Bug021DyesForArtifact(dyes, ""); len(empty) != 0 {
		t.Fatalf("expected no dyes for empty artifactID, got %+v", empty)
	}
}
