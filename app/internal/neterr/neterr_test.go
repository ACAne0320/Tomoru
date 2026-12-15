package neterr

import (
	"context"
	"errors"
	"io"
	"net"
	"net/url"
	"os"
	"syscall"
	"testing"
)

func TestDropped(t *testing.T) {
	post := func(err error) error { return &url.Error{Op: "Post", URL: "http://127.0.0.1:1", Err: err} }
	op := func(name string, err error) error { return post(&net.OpError{Op: name, Net: "tcp", Err: err}) }
	for _, c := range []struct {
		err  error
		want bool
	}{
		{post(io.EOF), true},
		{post(errors.New("http: server closed idle connection")), true},
		{op("write", net.ErrClosed), true},
		{op("write", os.NewSyscallError("write", syscall.EPIPE)), true},
		{op("read", os.NewSyscallError("wsarecv", syscall.Errno(10054))), true},
		{op("write", os.NewSyscallError("wsasend", syscall.Errno(10053))), true},
		{op("dial", os.NewSyscallError("connect", syscall.ECONNREFUSED)), false},
		{post(context.DeadlineExceeded), false},
		{nil, false},
	} {
		if got := Dropped(c.err); got != c.want {
			t.Errorf("%v: %v", c.err, got)
		}
	}
}
