package registry

import "errors"

var (
	ErrInvalidInput = errors.
			New("invalid input")

	ErrReservedChar = errors.
			New("key contains reserved backup character")
)
