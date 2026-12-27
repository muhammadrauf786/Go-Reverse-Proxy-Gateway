# Contributing

Thanks for your interest in Go Reverse Proxy Gateway.

## Setup

- Go 1.20 or newer
- Clone the repo and run `go test ./gateway/... -v`
- Run the race detector for concurrency changes: `go test -race ./gateway/...`

## Process

- Open an issue first for routing semantics, header policy, or API shape changes.
- Every behaviour change needs tests, including overlapping prefixes, boundary lookalikes, target base paths, invalid targets, duplicate registration, and unreachable backends.
- Routing must stay deterministic: longest prefix with a segment boundary check is the target behaviour.
- Standard library only unless a dependency is clearly justified.
- One focused change per pull request, with test output in the description.
