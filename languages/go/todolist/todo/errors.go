package todo

import (
	"errors"
	"fmt"
)

// ErrTaskNotFound is a sentinel error: one instance, many sites.
// Callers test for it with errors.Is, which also unwraps wrapped
// errors (the %w verb in fmt.Errorf). This is Go's answer to "catch a
// specific exception type" without exceptions.
var ErrTaskNotFound = errors.New("task not found")

// InvalidTitleError is a *typed* error: it carries the offending
// title so callers can inspect it, and Max so the message stays
// accurate if the constant changes.
type InvalidTitleError struct {
	Title string
	Max   int
}

func (e *InvalidTitleError) Error() string {
	return fmt.Sprintf("invalid task title: %q (max %d characters)", e.Title, e.Max)
}
