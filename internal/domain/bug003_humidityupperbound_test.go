package domain

import "testing"

func TestBug003Humidityupperbound(t *testing.T) {
	condition := DisplayCondition{Lux: 100, Hours: 10, Humidity: 65, UVProtection: 0.9}
	if !condition.Safe(4) {
		t.Fatal("湿度上限被错误拒绝")
	}
}
