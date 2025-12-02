package model

import "errors"

var (
	// User errors
	ErrUserNotFound    = errors.New("user not found")
	ErrUserExists      = errors.New("user already exists")
	ErrInvalidUsername = errors.New("invalid username")

	// Account errors
	ErrAccountNotFound    = errors.New("account not found")
	ErrCardNotFound       = errors.New("card not found")
	ErrCardExists         = errors.New("card number already exists")
	ErrInvalidAccountType = errors.New("invalid account type")
	ErrAccountBlocked     = errors.New("account is blocked")
	ErrInsufficientFunds  = errors.New("insufficient funds")

	// Transaction errors
	ErrTransactionFailed = errors.New("transaction failed")
	ErrInvalidAmount     = errors.New("invalid amount")
	ErrSameAccount       = errors.New("source and destination accounts cannot be the same")

	// Validation errors
	ErrInvalidInput = errors.New("invalid input")
)
