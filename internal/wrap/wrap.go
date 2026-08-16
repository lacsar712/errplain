package wrap

import "fmt"

var ErrDenied = fmt.Errorf("denied")

// Annotate returns an error that still matches ErrDenied via errors.Is.
func Annotate(err error, msg string) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("%s: %w", msg, err)
}
