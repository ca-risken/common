// configure-nmap sets the Portscan User-Agent in Nmap data files at image build time.
package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/ca-risken/common/pkg/portscan"
)

func main() {
	if len(os.Args) != 2 {
		log.Fatal("usage: configure-nmap <nmap-data-directory>")
	}
	if err := configureNmap(os.Args[1]); err != nil {
		log.Fatal(err)
	}
}

func configureNmap(dir string) error {
	// Version probes and some NSE scripts construct HTTP directly, bypassing http.useragent.
	for _, file := range []struct {
		name       string
		prefix     string
		assignment bool
	}{
		{name: "nmap-service-probes", prefix: "Probe "},
		{name: "nselib/proxy.lua", prefix: "local req = "},
		{name: "nselib/http.lua", prefix: "USER_AGENT = ", assignment: true},
		{name: "scripts/http-server-header.nse"},
		{name: "scripts/https-redirect.nse"},
		{name: "scripts/skypev2-version.nse"},
		{name: "scripts/mcafee-epo-agent.nse", prefix: "options['header']['User-Agent'] = ", assignment: true},
	} {
		path := filepath.Join(dir, file.name)
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		var updated string
		if file.assignment {
			updated, err = setAssignmentUserAgent(string(data), file.prefix)
		} else {
			updated, err = setRequestUserAgent(string(data), file.prefix)
		}
		if err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
		if err := os.WriteFile(path, []byte(updated), 0644); err != nil {
			return err
		}
	}
	return nil
}

func setAssignmentUserAgent(data, prefix string) (string, error) {
	lines := strings.Split(data, "\n")
	assignments := 0
	for i, line := range lines {
		trimmed := strings.TrimLeft(line, " \t")
		if strings.HasPrefix(trimmed, prefix) {
			lines[i] = line[:len(line)-len(trimmed)] + prefix + strconv.Quote(portscan.UserAgent)
			assignments++
		}
	}
	if assignments == 0 {
		return "", fmt.Errorf("HTTP User-Agent assignment %q not found", prefix)
	}
	return strings.Join(lines, "\n"), nil
}

func setRequestUserAgent(data, prefix string) (string, error) {
	lines := strings.Split(data, "\n")
	requests := 0
	for i, line := range lines {
		if !strings.HasPrefix(strings.TrimSpace(line), prefix) {
			continue
		}
		request, headers, ok := strings.Cut(line, `\r\n`)
		isHTTP := strings.HasSuffix(request, " HTTP/1.0") || strings.HasSuffix(request, " HTTP/1.1")
		if !ok || !isHTTP {
			continue
		}
		parts := []string{request, "User-Agent: " + portscan.UserAgent}
		for _, header := range strings.Split(headers, `\r\n`) {
			if !strings.HasPrefix(strings.ToLower(header), "user-agent:") {
				parts = append(parts, header)
			}
		}
		lines[i] = strings.Join(parts, `\r\n`)
		requests++
	}
	if requests == 0 {
		return "", fmt.Errorf("HTTP requests with prefix %q not found", prefix)
	}
	return strings.Join(lines, "\n"), nil
}
