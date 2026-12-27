# Security Policy

Supported version: v0.1.0, the initial public release.

A gateway concentrates access to backends, including paid model APIs, so route configuration is a security boundary. Known limits: overlapping prefixes route nondeterministically through map iteration, there is no segment boundary check so lookalike prefixes can reach a fenced backend, target URLs are barely validated, the route map has no lock, and there is no authentication or rate limiting. Register routes only from trusted configuration, never from request data, and allowlist target schemes and hosts in your own wiring. Report security concerns privately through https://muhammadrauf.com/ai-solutions/ with a minimal reproduction, and never paste a real API key.
