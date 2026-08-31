package util

import "errors"

var (
	ErrValidation         = errors.New("validation error")
	ErrProviderUnavailable = errors.New("provider unavailable")
)
