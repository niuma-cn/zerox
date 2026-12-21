package ptr

import (
	"testing"
	"time"
)

func TestGetPointer(t *testing.T) {
	if got := GetPointer(1); *got != 1 {
		t.Fatalf("GetPointer(1) = %d", *got)
	}
	if got := GetPointer("abc"); *got != "abc" {
		t.Fatalf("GetPointer(\"abc\") = %q", *got)
	}
}

func TestGetSlicePointer(t *testing.T) {
	got := GetSlicePointer([]string{"a", "b"})
	if len(got) != 2 || *got[0] != "a" || *got[1] != "b" {
		t.Fatalf("GetSlicePointer 结果不符合预期: %v", got)
	}

	if got := GetSlicePointer([]int(nil)); got == nil || len(got) != 0 {
		t.Fatalf("空切片应返回非 nil 空切片，got %#v", got)
	}
}

func TestGetStatusPointer(t *testing.T) {
	status := uint32(2)
	if got := GetStatusPointer(&status); got == nil || *got != 2 {
		t.Fatalf("GetStatusPointer 结果不符合预期: %v", got)
	}

	if got := GetStatusPointer(nil); got != nil {
		t.Fatalf("nil 输入应返回 nil，got %v", got)
	}
}

func TestGetTimePointer(t *testing.T) {
	now := time.Now().Unix()
	if got := GetTimePointer(&now, 0); got == nil || got.Unix() != now {
		t.Fatalf("GetTimePointer 结果不符合预期: %v", got)
	}
	if got := GetTimePointer(nil, 0); got != nil {
		t.Fatalf("nil 输入应返回 nil，got %v", got)
	}
}

func TestGetTimeMilliPointer(t *testing.T) {
	now := time.Now().UnixMilli()
	if got := GetTimeMilliPointer(&now); got == nil || got.UnixMilli() != now {
		t.Fatalf("GetTimeMilliPointer 结果不符合预期: %v", got)
	}
	if got := GetTimeMilliPointer(nil); got != nil {
		t.Fatalf("nil 输入应返回 nil，got %v", got)
	}
}

func TestGetUnixMilliPointer(t *testing.T) {
	if got := GetUnixMilliPointer(zeroTime.UnixMilli()); got != nil {
		t.Fatalf("零值时间应归一为 nil，got %v", *got)
	}

	now := time.Now().UnixMilli()
	if got := GetUnixMilliPointer(now); got == nil || *got != now {
		t.Fatalf("GetUnixMilliPointer 结果不符合预期: %v", got)
	}
}
