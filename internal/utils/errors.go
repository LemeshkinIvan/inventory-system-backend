package utils

import "errors"

type RegularError struct {
	Err error
	Msg string
}

func (e RegularError) Error() string {
	if e.Msg != "" {
		return e.Msg
	}
	return e.Err.Error()
}

func (e RegularError) Unwrap() error {
	return e.Err
}

// 404
var ErrUserNotExist = errors.New("user not exist")

// 400
var ErrCantParseJson = errors.New("can't parse json")

// 403
var ErrCodeLogin = errors.New("uncorrected login")

// 400
// for client errors and undefined
var ErrBadRequest = errors.New("bad request error")

// 500
// cant generate tokens, cache problem and etc
var ErrServerLogic = errors.New("server logic error")

// 403
// no beaver token or smt
var ErrAuthorization = errors.New("forbidden error")

// 404
var ErrNotFound = errors.New("not found error")
