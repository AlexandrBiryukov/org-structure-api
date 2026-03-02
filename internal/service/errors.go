package service

import "errors"

var (
	ErrNotFound   = errors.New("not_found")
	ErrConflict   = errors.New("conflict")
	ErrBadRequest = errors.New("bad_request")
)
