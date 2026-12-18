package actions

import (
	"errors"

	"go.laravel.com/web"
)

// Problem is a business rule the input broke, reported against one field...
type Problem struct {
	Field   string
	Message string
}

func (p *Problem) Error() string {
	return p.Field + ": " + p.Message
}

func problem(field, message string) error {
	return &Problem{Field: field, Message: message}
}

func Fail(err error) *web.Response {
	if p, ok := errors.AsType[*Problem](err); ok {
		return web.Invalid(p.Field, p.Message)
	}

	return web.Fail(err)
}
