package errs

import (
	"errors"
	"fmt"
	"strings"
	"testing"
)

func TestWithStack(t *testing.T) {
	if err := WithStack(nil); err != nil {
		t.Fatalf("WithStack(nil) = %v, want nil", err)
	}

	origin := errors.New("db: connection reset")
	wrapped := WithStack(origin)

	got := string(StackOf(wrapped))
	if !strings.Contains(got, "stack_test.go") {
		t.Fatalf("stack does not contain origin frame:\n%s", got)
	}
	for _, noise := range []string{"goroutine", "+0x", "\t"} {
		if strings.Contains(got, noise) {
			t.Fatalf("stack contains %q noise:\n%s", noise, got)
		}
	}
	if !errors.Is(wrapped, origin) {
		t.Fatal("WithStack broke errors.Is")
	}
	if !strings.Contains(wrapped.Error(), "db: connection reset") {
		t.Fatalf("message changed: %q", wrapped.Error())
	}

	if got := StackOf(fmt.Errorf("login: %w", wrapped)); got == nil {
		t.Fatal("stack lost after fmt.Errorf wrapping")
	}
	if got := StackOf(origin); got != nil {
		t.Fatalf("StackOf(plain error) = %q, want nil", got)
	}
}

func TestWithStackKeepsBusinessError(t *testing.T) {
	err := WithStack(System(testProjectCore).Internal)

	var e *Error
	if !errors.As(err, &e) {
		t.Fatal("errors.As failed to find *Error in wrapped error")
	}
	if e.Code != 109901 {
		t.Fatalf("code = %d, want 109901", e.Code)
	}
}
