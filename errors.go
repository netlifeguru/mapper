package mapper

import "errors"

var (
	ErrNoRows      = errors.New("mapper: no rows")
	ErrTooManyRows = errors.New("mapper: too many rows")
)
