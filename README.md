# Go Custom API Gateway (Reverse Proxy)

![License](https://img.shields.io/badge/license-MIT-blue.svg)

This repository implements a lightweight, high-performance API Gateway in Go using the standard library's `httputil.ReverseProxy`. In modern AI architectures, a reverse proxy gateway is used to route requests to different model backends (OpenAI, Anthropic, Local models) while providing a single unified entry point for clients.

> **White-Hat Educational Disclaimer:** This tool is purely for educational backend engineering purposes. It complies fully with GitHub's Terms of Service and Community Guidelines.

## Features
- **Dynamic Routing:** Easily map custom path prefixes (e.g., `/api/v1`) to target backend servers.
- **Prefix Stripping:** Automatically rewrites request paths before forwarding so the backend sees standard endpoints.
- **Header Safety:** The built-in Go reverse proxy safely strips Hop-by-Hop headers.
- **Zero External Dependencies:** Built entirely with Go's `net/http` standard library.

## Setup & Testing
Requires Go 1.20+.

```bash
# Run unit tests to verify routing behavior
go test ./gateway/... -v
```

## License
MIT License. See the `LICENSE` file for details.
