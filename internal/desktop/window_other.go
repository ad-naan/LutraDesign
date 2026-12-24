//go:build !windows && !darwin

package desktop

import (
	"errors"
	"net/http"
)

func runGuide(http.Handler, string) error {
	return errors.New("desktop window requires Windows or macOS")
}
