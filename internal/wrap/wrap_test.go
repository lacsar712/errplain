package wrap_test

import (
	"errors"
	"testing"

	"example.com/errplain/internal/wrap"
)

func TestAnnotateKeepsIs(t *testing.T) {
	err := wrap.Annotate(wrap.ErrDenied, "auth")
	if !errors.Is(err, wrap.ErrDenied) {
		t.Fatalf("errors.Is failed: %v", err)
	}
}
