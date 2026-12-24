//go:build !(linux || darwin || freebsd || netbsd || openbsd || dragonfly || windows)

package writelock

import (
	"errors"
	"os"
)

func tryLock(string) (*os.File, error) {
	return nil, errors.New("write lock is not supported on this platform")
}
