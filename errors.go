package md2quill

import "errors"

var (
	ErrMaxChar          = errors.New("page exceeds maximum character count")
	ErrPageOverflow     = errors.New("book exceeds maximum page count")
	ErrPageLineOverflow = errors.New("page exceeds 14 visible lines")
)
