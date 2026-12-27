# Go Reverse Proxy Gateway: API Gateway with httputil Prefix Routing

A lightweight Go API gateway core that routes requests to different backends by URL path prefix using the standard library httputil.ReverseProxy, stripping the matched prefix before forwarding so backends see their own standard endpoints. One public entry point in front of several services, for example hosted and local LLM backends.

Full write-up: https://muhammadrauf.com/go-reverse-proxy-api-gateway-httputil/

## Features

- Prefix routing: map path prefixes such as /api/v1/openai and /api/v1/local to different backend servers
- Prefix stripping: /api/v1/openai/chat reaches the backend as /chat, with the leading slash repaired
- Standard library proxying: httputil.ReverseProxy forwards headers and bodies, streams responses, and removes hop-by-hop headers
- Host header set to the target host, for backends that route or authenticate by Host
- Unknown paths return 404 from the gateway, unreachable backends return the standard library default 502
- Zero external dependencies: net/http, net/http/httputil, net/url, strings, fmt

## Installation

```bash
git clone https://github.com/muhammadrauf786/Go-Reverse-Proxy-Gateway.git
cd Go-Reverse-Proxy-Gateway
go test ./gateway/... -v
```

Requires Go 1.20 or newer. The module name in go.mod is the local name proxy_gateway, so import it as proxy_gateway/gateway inside this repository or a vendored copy. It is not a go-gettable public module path as published. There is no main package: wire the Gateway into your own http.Server.

## Usage

```go
g := gateway.NewGateway()
if err := g.AddRoute("/api/v1/openai", "https://api.openai.com"); err != nil {
    log.Fatal(err)
}
if err := g.AddRoute("/api/v1/local", "http://127.0.0.1:11434"); err != nil {
    log.Fatal(err)
}

server := &http.Server{
    Addr:              ":8080",
    Handler:           g,
    ReadHeaderTimeout: 5 * time.Second,
}
log.Fatal(server.ListenAndServe())
```

Register all routes before serving. Register prefixes without a trailing slash, and use target URLs without a base path, for the reasons in Limitations.

## Testing

```bash
go test ./gateway/... -v
```

One test covers a valid prefixed route arriving stripped at an httptest backend, and an unknown path returning 404. It was read during the professional publishing check on 2026-12-27 but not executed there because Go was unavailable in that environment.

## Limitations

- Overlapping prefixes route nondeterministically: ServeHTTP ranges over a Go map, whose iteration order is random, so /api and /api/v1/openai can each win for the same request. There is no longest prefix matching
- No segment boundary check: a route for /api/test also matches /api/testing and forwards it as /ing
- Target URLs with a base path break stripping: the original Director joins the base path before TrimPrefix runs, so https://api.openai.com/v1 receives the unstripped path
- Weak target validation: relative, empty, and non-http scheme URLs are accepted by AddRoute and only fail per request
- Duplicate prefix registration silently overwrites the previous backend, and an empty prefix becomes a catch-all
- No lock on the route map: calling AddRoute while serving races ServeHTTP map reads and can panic
- Escaped path segments: Path is rewritten but RawPath is left stale
- Director based: forwarded headers from clients are carried into the chain, X-Forwarded-Host and X-Forwarded-Proto are not set, and hop-by-hop removal happens after Director returns. The Rewrite hook added in Go 1.20 is the modern alternative
- Host header is always overwritten with the target host, with no per-route option to preserve the inbound host
- No authentication, rate limiting, logging, metrics, load balancing, health checks, retries, circuit breaker, CORS, body size limits, custom error body, or transport timeouts: the default transport and default 502 error handling are used as-is
- No benchmark exists in this repository, so no performance claim is made

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md).

## License

MIT. See [LICENSE](LICENSE). Copyright holder as stated in the LICENSE file.

Maintainer: Muhammad Rauf. Related work: https://muhammadrauf.com/ai-solutions/
