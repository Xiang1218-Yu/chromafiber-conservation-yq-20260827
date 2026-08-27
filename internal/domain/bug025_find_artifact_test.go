package domain

import "testing"

func TestBug025FindArtifact(t *testing.T) {
	artifacts := []Artifact{{ID: "artifact-1", Title: "甲"}}
	if _, ok := Bug025FindArtifact(artifacts, "artifact-9"); ok {
		t.Fatal("不存在的文物编号被错误映射到第一条记录")
	}
}
