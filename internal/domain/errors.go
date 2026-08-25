package domain

import "fmt"

type ErrorCode string

const (
	CodeInvalid      ErrorCode = "invalid_request"
	CodeNotFound     ErrorCode = "not_found"
	CodeConflict     ErrorCode = "conflict"
	CodeIncompatible ErrorCode = "incompatible"
	CodeInternal     ErrorCode = "internal"
)

type DomainError struct {
	Code    ErrorCode
	Message string
	Cause   error
}

func (e *DomainError) Error() string {
	if e.Cause != nil {
		return fmt.Sprintf("%s: %s: %v", e.Code, e.Message, e.Cause)
	}
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}
func (e *DomainError) Unwrap() error { return e.Cause }
func NewDomainError(c ErrorCode, m string, cause error) error {
	return &DomainError{Code: c, Message: m, Cause: cause}
}

type Result[T any] struct {
	Value T
	Err   error
}

func Ok[T any](v T) Result[T]       { return Result[T]{Value: v} }
func Fail[T any](e error) Result[T] { return Result[T]{Err: e} }

type Page struct {
	Offset int
	Limit  int
	Total  int
}

func (p Page) Normalize() Page {
	if p.Offset < 0 {
		p.Offset = 0
	}
	if p.Limit <= 0 {
		p.Limit = 50
	}
	if p.Limit > 500 {
		p.Limit = 500
	}
	return p
}
