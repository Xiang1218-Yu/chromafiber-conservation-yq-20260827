package domain

import "testing"

func TestBug006ImportedFiberOwner(t *testing.T) {
	if got := Bug006ImportedFiberOwner(13); got != "artifact-0013" {
		t.Fatalf("导入纤维关联到了错误文物: %q", got)
	}
}
