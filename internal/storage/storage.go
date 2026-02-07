package storage

import "errors"

var (
	ErUrlNotFound = errors.New("url not found")
	ErrUrlExists  = errors.New("url already exists")
)
