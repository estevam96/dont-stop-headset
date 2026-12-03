//go:build !windows

package singleinstance

import (
	"errors"
	"os"
	"path/filepath"
	"syscall"
)

// ErrAlreadyRunning indicates another instance of the application already holds the lock.
var ErrAlreadyRunning = errors.New("another instance is already running")

// Lock holds an OS-level advisory file lock ensuring only one instance runs at a time.
type Lock struct {
	file *os.File
	path string
}

// Acquire attempts to acquire a non-blocking exclusive lock at lockDir/app.lock.
func Acquire(lockDir string) (*Lock, error) {
	if err := os.MkdirAll(lockDir, 0o755); err != nil {
		return nil, err
	}
	p := filepath.Join(lockDir, "app.lock")
	f, err := os.OpenFile(p, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, err
	}
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		_ = f.Close()
		if errors.Is(err, syscall.EWOULDBLOCK) || errors.Is(err, syscall.EAGAIN) {
			return nil, ErrAlreadyRunning
		}
		return nil, err
	}
	return &Lock{file: f, path: p}, nil
}

// Release unlocks and closes the underlying lock file.
func (l *Lock) Release() {
	if l == nil || l.file == nil {
		return
	}
	_ = syscall.Flock(int(l.file.Fd()), syscall.LOCK_UN)
	_ = l.file.Close()
	l.file = nil
}
