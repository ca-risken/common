//go:build integration

package portscan

import (
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/google/go-cmp/cmp"
)

// Run as root with Nmap configured by cmd/configure-nmap.
func TestHTTPUserAgent(t *testing.T) {
	tests := []struct {
		name string
		port int
		tls  bool
	}{
		{name: "HTTP with redirect", port: 80},
		{name: "HTTPS with redirect", port: 443, tls: true},
		{name: "HTTP proxy GET HEAD CONNECT", port: 8080},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var mu sync.Mutex
			var agents []string
			methods := map[string]bool{}
			redirected := false
			srv := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				mu.Lock()
				agents = append(agents, r.UserAgent())
				methods[r.Method] = true
				redirected = redirected || r.URL.Path == "/final"
				mu.Unlock()
				w.Header().Set("Server", "Apache/2.4.62")
				if tt.port != 8080 && r.URL.Path == "/" {
					http.Redirect(w, r, "/final", http.StatusFound)
					return
				}
				if tt.port == 8080 && (r.URL.IsAbs() || r.Method == http.MethodConnect) {
					w.Header().Set("Server", "gws")
				}
				w.WriteHeader(http.StatusOK)
				_, _ = fmt.Fprintln(w, "Portscan User-Agent test")
			}))
			if err := srv.Listener.Close(); err != nil {
				t.Fatal(err)
			}
			listener, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", tt.port))
			if err != nil {
				t.Fatal(err)
			}
			srv.Listener = listener
			if tt.tls {
				srv.StartTLS()
			} else {
				srv.Start()
			}
			defer srv.Close()

			if tt.port == 8080 {
				got, err := checkHTTPOpenProxy("127.0.0.1", tt.port)
				if err != nil {
					t.Fatal(err)
				}
				if !got {
					t.Fatal("open proxy was not detected")
				}
			} else {
				got, err := Scan("127.0.0.1", "tcp", tt.port, tt.port)
				if err != nil {
					t.Fatal(err)
				}
				if len(got) != 1 || got[0].Status != "open" || got[0].ScanDetail["status"] != "200 OK" {
					t.Fatalf("unexpected scan result: %+v", got)
				}
			}
			mu.Lock()
			defer mu.Unlock()
			if len(agents) == 0 {
				t.Fatal("no HTTP requests received")
			}
			for _, got := range agents {
				if diff := cmp.Diff("RISKEN/1.0 nmap", got); diff != "" {
					t.Errorf("User-Agent mismatch (-want +got):\n%s", diff)
				}
			}
			if tt.port == 8080 {
				for _, method := range []string{"GET", "HEAD", "CONNECT"} {
					if !methods[method] {
						t.Errorf("%s proxy request was not received", method)
					}
				}
			} else if !redirected {
				t.Error("redirect destination was not requested")
			}
		})
	}
}
