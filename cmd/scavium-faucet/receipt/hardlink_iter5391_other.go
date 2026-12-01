//go:build !linux

package main

import (
	"errors"
	"os"
)

func rejectReceiptHardlink5391(info os.FileInfo) error {
	return errors.New("receipt database link validation requires Linux")
}
