//go:build !windows

package main

import (
	"context"
	"errors"
)

func confirmPCStep(context.Context, pcStep) error {
	return errors.New("Действия доступны в Windows.")
}
