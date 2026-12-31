package offline

import (
	"context"
	"fmt"
	"net"
	"net/http"

	"tomoru/internal/proxy"
)

func init() {
	t := http.DefaultTransport.(*http.Transport)
	dial := t.DialContext
	t.DialContext = func(ctx context.Context, network, addr string) (net.Conn, error) {
		host, _, err := net.SplitHostPort(addr)
		if err != nil {
			return nil, err
		}
		if ip := net.ParseIP(host); host != "localhost" && !ip.IsLoopback() {
			return nil, fmt.Errorf("tests stay offline: %s", addr)
		}
		return dial(ctx, network, addr)
	}
	proxy.Set(true, "")
	proxy.Install()
}
