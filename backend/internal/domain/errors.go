package domain

import "errors"

var (
	ErrNotFound            = errors.New("not found")
	ErrValidation          = errors.New("validation")
	ErrUsernameTaken       = errors.New("username taken")
	ErrISBNTaken           = errors.New("isbn taken")
	ErrInvalidCredentials  = errors.New("invalid credentials")
	ErrForbidden           = errors.New("forbidden")
	ErrBookUnavailable     = errors.New("book unavailable")
	ErrBookHasActiveLoan   = errors.New("book has active loan")
	ErrLoanAlreadyReturned = errors.New("loan already returned")
)
