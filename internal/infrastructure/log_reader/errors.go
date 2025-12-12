package log_reader

import "errors"

var (
	ErrInvalidLine = errors.New("invalid line")
	ErrScannerErr  = errors.New("scanner error")
)
