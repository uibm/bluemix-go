package helpers

import (
	"testing"
	"time"
)

func TestBool(t *testing.T) {
	truePtr := Bool(true)
	if truePtr == nil || *truePtr != true {
		t.Error("Bool(true) failed")
	}

	falsePtr := Bool(false)
	if falsePtr == nil || *falsePtr != false {
		t.Error("Bool(false) failed")
	}
}

func TestInt(t *testing.T) {
	tests := []int{0, 1, -1, 100, -100}
	for _, v := range tests {
		ptr := Int(v)
		if ptr == nil || *ptr != v {
			t.Errorf("Int(%d) failed", v)
		}
	}
}

func TestString(t *testing.T) {
	tests := []string{"", "test", "hello world", "特殊字符"}
	for _, v := range tests {
		ptr := String(v)
		if ptr == nil || *ptr != v {
			t.Errorf("String(%q) failed", v)
		}
	}
}

func TestMap(t *testing.T) {
	m := map[string]interface{}{
		"key1": "value1",
		"key2": 123,
	}

	ptr := Map(m)
	if ptr == nil {
		t.Error("Map() returned nil")
	}

	if (*ptr)["key1"] != "value1" {
		t.Error("Map() key1 mismatch")
	}
	if (*ptr)["key2"] != 123 {
		t.Error("Map() key2 mismatch")
	}
}

func TestIntSlice(t *testing.T) {
	slice := []int{1, 2, 3, 4, 5}
	ptr := IntSlice(slice)

	if ptr == nil {
		t.Error("IntSlice() returned nil")
	}

	if len(*ptr) != len(slice) {
		t.Errorf("IntSlice() length = %d, want %d", len(*ptr), len(slice))
	}

	for i, v := range *ptr {
		if v != slice[i] {
			t.Errorf("IntSlice()[%d] = %d, want %d", i, v, slice[i])
		}
	}
}

func TestDuration(t *testing.T) {
	tests := []time.Duration{
		0,
		time.Second,
		time.Minute,
		time.Hour,
		-time.Second,
	}

	for _, v := range tests {
		ptr := Duration(v)
		if ptr == nil || *ptr != v {
			t.Errorf("Duration(%v) failed", v)
		}
	}
}
