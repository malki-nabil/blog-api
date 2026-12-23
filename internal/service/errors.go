package service

import "errors"

var (
    ErrEmailTaken = errors.New("Email already taken")
    ErrInavlidCredentials = errors.New("Invalid credentials")
    ErrUnauthorized = errors.New("Unauthorized")
    ErrNotFound = errors.New("Not found")
)

type ValidationError struct {
    Message string
}

func (validationError ValidationError) Error() string {
    return validationError.Message
}
