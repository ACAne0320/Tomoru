package atomicfile

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func Read(path string) (data []byte, err error) {
	err = retry(func() error {
		data, err = os.ReadFile(path)
		return err
	})
	return data, err
}

func Rename(from, to string) error {
	return retry(func() error { return os.Rename(from, to) })
}

func MoveAside(path string) (kept string, err error) { return moveAside(path, Rename) }

func MoveAsideNow(path string) (kept string, err error) { return moveAside(path, os.Rename) }

func moveAside(path string, rename func(from, to string) error) (kept string, err error) {
	if kept, err = freeName(path); err != nil {
		return "", err
	}
	return kept, rename(path, kept)
}

func CopyAside(path string) (kept string, err error) {
	if kept, err = freeName(path); err != nil {
		return "", err
	}
	data, err := Read(path)
	if err != nil {
		return "", err
	}
	return kept, Write(kept, data, 0o644)
}

func freeName(path string) (string, error) {
	ext := filepath.Ext(path)
	base := strings.TrimSuffix(path, ext) + ".damaged"
	name := base + ext
	for n := 2; ; n++ {
		if _, err := os.Lstat(name); errors.Is(err, fs.ErrNotExist) {
			return name, nil
		} else if err != nil {
			return "", err
		}
		name = fmt.Sprintf("%s-%d%s", base, n, ext)
	}
}

func retry(try func() error) error {
	err := try()
	for i := 0; err != nil && !errors.Is(err, fs.ErrNotExist) && i < 5; i++ {
		time.Sleep(time.Duration(i+1) * 20 * time.Millisecond)
		err = try()
	}
	return err
}
