package offline

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"tomoru/internal/proxy"
)

func TestOffline(t *testing.T) {
	t.Setenv("HTTPS_PROXY", "http://127.0.0.1:1")
	srv := httptest.NewServer(http.NotFoundHandler())
	defer srv.Close()
	for name, c := range map[string]*http.Client{"default": http.DefaultClient, "through the proxy settings": {Transport: proxy.Transport()}} {
		t.Run(name, func(t *testing.T) {
			if _, err := c.Get("https://translate.example"); err == nil || !strings.Contains(err.Error(), "tests stay offline") {
				t.Errorf("reached out: %v", err)
			}
			resp, err := c.Get(srv.URL)
			if err != nil {
				t.Fatal(err)
			}
			resp.Body.Close()
		})
	}
}
