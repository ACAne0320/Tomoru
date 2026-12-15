package neterr

import (
	"errors"
	"io"
	"net"
	"strings"
	"syscall"
)

const (
	winConnAborted = syscall.Errno(10053)
	winConnReset   = syscall.Errno(10054)
)

func Dropped(err error) bool {
	for _, e := range []error{io.EOF, io.ErrUnexpectedEOF, net.ErrClosed, syscall.ECONNRESET, syscall.ECONNABORTED, syscall.EPIPE, winConnAborted, winConnReset} {
		if errors.Is(err, e) {
			return true
		}
	}
	return err != nil && strings.Contains(err.Error(), "server closed idle connection")
}
