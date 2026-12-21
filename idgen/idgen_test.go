package idgen

import (
	"errors"
	"math"
	"testing"
)

func TestParseRoundTrip(t *testing.T) {
	for _, id := range []int{1, 42, 647115457047822337, math.MaxInt64} {
		got, err := Parse(Format(id))
		if err != nil {
			t.Fatalf("Parse(%d) error = %v", id, err)
		}
		if got != id {
			t.Fatalf("Parse(Format(%d)) = %d", id, got)
		}
	}
	if got, err := ParseUint(FormatUint(^uint64(0))); err != nil || got != ^uint64(0) {
		t.Fatalf("ParseUint/FormatUint 往返失败: %d, %v", got, err)
	}
}

func TestParseInvalid(t *testing.T) {
	for _, s := range []string{"", "abc", "-1", "0", "6f1c5f88-1d1e-4f5a-9b3c-2a7d8e9f0a1b"} {
		if _, err := Parse(s); !errors.Is(err, ErrInvalid) {
			t.Fatalf("Parse(%q) error = %v, want ErrInvalid", s, err)
		}
	}
}

func TestNewUUIDIsV7(t *testing.T) {
	id := NewUUID()
	if id.Version() != 7 {
		t.Fatalf("NewUUID() version = %d, want 7", id.Version())
	}
}
