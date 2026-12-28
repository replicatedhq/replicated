package cmdutil

import (
	"errors"
	"fmt"

	"github.com/replicatedhq/replicated/pkg/api"
)

var ErrNoApp = errors.New("no app specified")

// ExitError is a command failure that should terminate the process with a
// specific exit code. It must only be converted to os.Exit at the process
// boundary (main), so deferred cleanup and tests can still observe the error.
type ExitError struct {
	Code int
	Err  error
}

func (e *ExitError) Error() string {
	if e == nil {
		return ""
	}
	if e.Err != nil {
		return e.Err.Error()
	}
	return fmt.Sprintf("exit status %d", e.Code)
}

func (e *ExitError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.Err
}

// Cause supports github.com/pkg/errors.Cause unwrapping.
func (e *ExitError) Cause() error {
	return e.Unwrap()
}

func NewExitError(code int, err error) error {
	return &ExitError{Code: code, Err: err}
}

// ExitCode returns the process exit code for err. Non-nil errors without an
// ExitError wrapper map to 1; nil maps to 0.
func ExitCode(err error) int {
	if err == nil {
		return 0
	}
	var exitErr *ExitError
	if errors.As(err, &exitErr) && exitErr.Code != 0 {
		return exitErr.Code
	}
	return 1
}

// MatrixError keeps the server diagnostic for access denials and presents
// the Matrix terms guidance for the legacy unclassified forbidden response.
func MatrixError(err error) error {
	if !errors.Is(err, api.ErrForbidden) {
		return err
	}
	var denied api.ForbiddenError
	if errors.As(err, &denied) && denied.AccessDenied() {
		return err
	}
	return ErrCompatibilityMatrixTermsNotAccepted
}
