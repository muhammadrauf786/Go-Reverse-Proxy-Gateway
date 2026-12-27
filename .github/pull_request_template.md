## What changed

## How tested

- [ ] `go test ./gateway/... -v` passes
- [ ] `go test -race ./gateway/...` passes for concurrency changes
- [ ] Edge cases considered: overlapping prefixes, boundary lookalikes, target base paths, invalid targets, duplicates, unreachable backend

## Checklist

- [ ] Routing stays deterministic
- [ ] No backend addresses or keys in client-visible errors or logs
- [ ] Limitations stay honest in README
