package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestSetRequestUserAgent(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		prefix  string
		want    string
		wantErr bool
	}{
		{
			name:   "HTTP probe and unchanged response signature",
			input:  "Probe TCP GetRequest q|GET / HTTP/1.0\\r\\n\\r\\n|\nmatch http m|HTTP/1.0|\n",
			prefix: "Probe ",
			want:   "Probe TCP GetRequest q|GET / HTTP/1.0\\r\\nUser-Agent: RISKEN/1.0 nmap\\r\\n\\r\\n|\nmatch http m|HTTP/1.0|\n",
		},
		{
			name:   "replace existing header and preserve other headers",
			input:  `Probe TCP apple-iphoto q|GET /server-info HTTP/1.1\r\nClient-DPAP-Version: 1.1\r\nUser-Agent: iPhoto/9.1.1\r\n\r\n|`,
			prefix: "Probe ",
			want:   `Probe TCP apple-iphoto q|GET /server-info HTTP/1.1\r\nUser-Agent: RISKEN/1.0 nmap\r\nClient-DPAP-Version: 1.1\r\n\r\n|`,
		},
		{
			name:   "HTTP request following SOCKS negotiation",
			input:  `Probe TCP Socks5 q|\x05\x01\x00GET / HTTP/1.0\r\n\r\n|`,
			prefix: "Probe ",
			want:   `Probe TCP Socks5 q|\x05\x01\x00GET / HTTP/1.0\r\nUser-Agent: RISKEN/1.0 nmap\r\n\r\n|`,
		},
		{
			name:   "proxy GET request",
			input:  `  local req = "GET " .. test_url .. " HTTP/1.0\r\nHost: " .. hostname .. "\r\n\r\n"`,
			prefix: "local req = ",
			want:   `  local req = "GET " .. test_url .. " HTTP/1.0\r\nUser-Agent: RISKEN/1.0 nmap\r\nHost: " .. hostname .. "\r\n\r\n"`,
		},
		{
			name:   "proxy CONNECT request",
			input:  `  local req = "CONNECT " .. hostname .. ":80 HTTP/1.0\r\n\r\n"`,
			prefix: "local req = ",
			want:   `  local req = "CONNECT " .. hostname .. ":80 HTTP/1.0\r\nUser-Agent: RISKEN/1.0 nmap\r\n\r\n"`,
		},
		{
			name:  "direct HTTP request in version script",
			input: `    ("GET / HTTP/1.1\r\nHost: %s\r\n\r\n"):format(stdnse.get_hostname(host)))`,
			want:  `    ("GET / HTTP/1.1\r\nUser-Agent: RISKEN/1.0 nmap\r\nHost: %s\r\n\r\n"):format(stdnse.get_hostname(host)))`,
		},
		{
			name:    "HTTP2 connection preface is not an HTTP1 request",
			input:   `Probe TCP HTTP2 q|PRI * HTTP/2.0\r\n\r\nSM\r\n\r\n|`,
			prefix:  "Probe ",
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := setRequestUserAgent(tt.input, tt.prefix)
			if (err != nil) != tt.wantErr {
				t.Fatalf("setRequestUserAgent() error = %v, wantErr %v", err, tt.wantErr)
			}
			if diff := cmp.Diff(tt.want, got); diff != "" {
				t.Fatalf("setRequestUserAgent() mismatch (-want +got):\n%s", diff)
			}
			if !tt.wantErr {
				got, err = setRequestUserAgent(got, tt.prefix)
				if err != nil {
					t.Fatal(err)
				}
				if diff := cmp.Diff(tt.want, got); diff != "" {
					t.Fatalf("second application changed the request (-want +got):\n%s", diff)
				}
			}
		})
	}
}

func TestConfigureNmap(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "nselib"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(dir, "scripts"), 0755); err != nil {
		t.Fatal(err)
	}
	files := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "nmap-service-probes",
			input: `Probe TCP GetRequest q|GET / HTTP/1.0\r\n\r\n|`,
			want:  `Probe TCP GetRequest q|GET / HTTP/1.0\r\nUser-Agent: RISKEN/1.0 nmap\r\n\r\n|`,
		},
		{
			name:  "nselib/proxy.lua",
			input: `local req = "CONNECT " .. hostname .. ":80 HTTP/1.0\r\n\r\n"`,
			want:  `local req = "CONNECT " .. hostname .. ":80 HTTP/1.0\r\nUser-Agent: RISKEN/1.0 nmap\r\n\r\n"`,
		},
		{
			name:  "nselib/http.lua",
			input: "-- HTTP library\nUSER_AGENT = stdnse.get_script_args('http.useragent') or \"Nmap\"\n",
			want:  "-- HTTP library\nUSER_AGENT = \"RISKEN/1.0 nmap\"\n",
		},
		{
			name:  "scripts/http-server-header.nse",
			input: `comm.tryssl(host, port, "GET / HTTP/1.0\r\n\r\n")`,
			want:  `comm.tryssl(host, port, "GET / HTTP/1.0\r\nUser-Agent: RISKEN/1.0 nmap\r\n\r\n")`,
		},
		{
			name:  "scripts/https-redirect.nse",
			input: `comm.tryssl(host, port, "GET / HTTP/1.0\r\n\r\n")`,
			want:  `comm.tryssl(host, port, "GET / HTTP/1.0\r\nUser-Agent: RISKEN/1.0 nmap\r\n\r\n")`,
		},
		{
			name:  "scripts/skypev2-version.nse",
			input: `"GET / HTTP/1.0\r\n\r\n", {bytes=26})`,
			want:  `"GET / HTTP/1.0\r\nUser-Agent: RISKEN/1.0 nmap\r\n\r\n", {bytes=26})`,
		},
		{
			name:  "scripts/mcafee-epo-agent.nse",
			input: "  options['header']['User-Agent'] = \"Mozilla/4.0\"\n",
			want:  "  options['header']['User-Agent'] = \"RISKEN/1.0 nmap\"\n",
		},
	}
	for _, file := range files {
		if err := os.WriteFile(filepath.Join(dir, file.name), []byte(file.input), 0644); err != nil {
			t.Fatal(err)
		}
	}
	if err := configureNmap(dir); err != nil {
		t.Fatal(err)
	}
	for _, tt := range files {
		t.Run(tt.name, func(t *testing.T) {
			got, err := os.ReadFile(filepath.Join(dir, tt.name))
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(tt.want, string(got)); diff != "" {
				t.Fatalf("configureNmap() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}
