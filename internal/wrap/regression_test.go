package wrap_test

import (
	"errors"
	"fmt"
	"testing"

	"example.com/errplain/internal/wrap"
)

// TestAnnotatePreservesIdentityRegression guards against the bug where Annotate
// built a fresh error with errors.New and thereby broke errors.Is matching.
func TestAnnotatePreservesIdentityRegression(t *testing.T) {
	annotated := wrap.Annotate(wrap.ErrDenied, "auth")

	if !errors.Is(annotated, wrap.ErrDenied) {
		t.Fatalf("errors.Is(annotated, ErrDenied) = false; want true (annotated=%v)", annotated)
	}

	// Sentinel should be reachable through the error chain, not merely mentioned
	// in the message text.
	if !errors.Is(annotated, wrap.ErrDenied) {
		t.Fatalf("identity lost: %v", annotated)
	}
}

// TestAnnotateWrapsArbitrarySentinels ensures Annotate preserves identity for
// any sentinel, not only ErrDenied.
func TestAnnotateWrapsArbitrarySentinels(t *testing.T) {
	sentinel := errors.New("custom sentinel")
	annotated := wrap.Annotate(sentinel, "ctx")

	if !errors.Is(annotated, sentinel) {
		t.Fatalf("errors.Is failed for custom sentinel: %v", annotated)
	}
}

// TestAnnotateMessageFormat ensures the annotation message remains readable.
func TestAnnotateMessageFormat(t *testing.T) {
	annotated := wrap.Annotate(wrap.ErrDenied, "auth")
	want := "auth: denied"
	if got := annotated.Error(); got != want {
		t.Fatalf("Error() = %q; want %q", got, want)
	}
}

// TestAnnotateNil ensures nil input yields nil output.
func TestAnnotateNil(t *testing.T) {
	if err := wrap.Annotate(nil, "auth"); err != nil {
		t.Fatalf("Annotate(nil, ...) = %v; want nil", err)
	}
}

// TestAnnotateUnwrapsToOriginal ensures Unwrap returns the original error.
func TestAnnotateUnwrapsToOriginal(t *testing.T) {
	annotated := wrap.Annotate(wrap.ErrDenied, "auth")
	if err := errors.Unwrap(annotated); err != wrap.ErrDenied {
		t.Fatalf("Unwrap() = %v; want ErrDenied", err)
	}

	// errors.Is over a deeper chain still matches.
	inner := fmt.Errorf("inner: %w", wrap.ErrDenied)
	chained := wrap.Annotate(inner, "outer")
	if !errors.Is(chained, wrap.ErrDenied) {
		t.Fatalf("errors.Is over chained annotation failed: %v", chained)
	}
}
