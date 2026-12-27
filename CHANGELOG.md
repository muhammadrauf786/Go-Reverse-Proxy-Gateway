# Changelog

## [0.1.0] - 2026-12-27

Initial public release, published 2026-12-27.

Repository created: 2026-08-02. First commit committer date: 2026-04-24, which predates repository creation and is labelled here for honesty, not as the release date.

### Added

- Go reverse proxy API gateway core: prefix routing to multiple backends with httputil.ReverseProxy, prefix stripping, Host header set to target, 404 for unknown paths, standard library default 502 for unreachable backends
- One test covering a valid stripped route and an unknown path 404, read during the professional publishing check; Go was unavailable there so it was not executed
- Professional README and community files, with verified limitations including nondeterministic overlapping prefixes, no segment boundary check, target base path stripping bug, weak URL validation, no route map lock, and no auth, rate limiting, logging, or load balancing
