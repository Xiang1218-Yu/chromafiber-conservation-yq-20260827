package domain

import "testing"

func TestBug026ExportMoisture(t *testing.T) {
	got := Bug026ExportMoisture(0)
	value, ok := got["moisture"]
	if !ok || value != 0 {
		t.Fatalf("零值湿度字段未导出: %+v", got)
	}
}
