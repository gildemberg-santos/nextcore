// Package domain holds the business types and rules of the admin.
package domain

import "errors"

var (
	ErrNotFound     = errors.New("not found")
	ErrConflict     = errors.New("conflict")
	ErrUnauthorized = errors.New("unauthorized")
	ErrForbidden    = errors.New("forbidden")
	ErrRateLimited  = errors.New("rate limited")
)

// RuleError is an input or business rule violation; Message is shown to the user (pt-BR).
type RuleError struct{ Message string }

func (e *RuleError) Error() string { return e.Message }

func invalid(message string) error { return &RuleError{Message: message} }
