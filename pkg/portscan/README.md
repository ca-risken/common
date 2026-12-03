# Portscan HTTP User-Agent

Portscan uses `RISKEN/1.0 nmap` for HTTP/HTTPS requests, including redirects.

After installing `nmap` and `nmap-scripts` in a Portscan image, run the
`cmd/configure-nmap` binary against `/usr/share/nmap`. It updates HTTP/1.x service
probes, the NSE HTTP library, version detection scripts and the GET/HEAD/CONNECT
requests in `proxy.lua`.
These direct probes do not use the `http.useragent` script argument.
The command fails if the expected HTTP definitions cannot be found.

Run the integration tests as root in a disposable container with these Nmap
data files configured:

```sh
go test -tags integration -run TestHTTPUserAgent -v .
```

The tests use only local servers on ports 80, 443 and 8080. They verify received
User-Agent headers, service detection, redirects and open proxy detection.
