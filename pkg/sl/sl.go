// Package sl provides a small helper for consistent error logging
// using slog attributes.
package sl

import (
	"log/slog"
)

func Err(err error) slog.Attr {
	return slog.String("err", err.Error())
}
