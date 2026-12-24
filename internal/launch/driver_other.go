//go:build !darwin && !windows

package launch

import (
	"context"
	"errors"
)

func invoke(context.Context, string, string, string) (string, error) {
	return "", errors.New("unsupported desktop")
}
