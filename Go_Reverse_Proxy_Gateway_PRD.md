# Product Requirements Document (PRD)

**Project Title:** Go Custom API Gateway (Go Reverse Proxy Gateway)
**Category:** Python & Go - Advanced AI & Custom Engines
**Target Audience:** Backend Engineers, System Architects.

## 1. Executive Summary & Objective
A common architectural pattern in AI microservices is placing an API Gateway in front of different LLM backends. This project builds a lightweight Go API Gateway from scratch using `httputil.ReverseProxy`. It routes requests dynamically to different backend servers based on the URL path.

## 2. Core Features & Capabilities
- **Dynamic Routing:** Maps URL paths (e.g., `/api/v1/openai`, `/api/v1/local`) to specific backend hosts.
- **Reverse Proxying:** Forwards headers, bodies, and streams responses back to the client natively.
- **Request Rewriting:** Optionally strips prefixes before forwarding requests to the backend.
- **Middleware Support:** Designed so that logging, rate limiting, and auth can be easily attached in the future.

## 3. Technical Specifications & Architecture
- **Language:** Go 1.20+
- **Key Packages:** `net/http`, `net/http/httputil`, `net/url`, `testing`

### 3.1 Required Directory Structure
```text
Go_Reverse_Proxy_Gateway/
├── Go_Reverse_Proxy_Gateway_PRD.md
├── README.md
├── go.mod
├── .gitignore
├── LICENSE
├── gateway/
│   └── proxy.go
└── gateway/
    └── proxy_test.go
```

## 4. Organic Git & Anti-Bot Strategy
- **README Style:** Network Systems Engineering.
- **Commit Strategy:** 
  - `init Go custom API gateway project`
  - `implement reverse proxy logic and routing map`
  - `add routing tests for API paths`

## 5. Security & Edge Cases
- **Bad URLs:** Returns 502 Bad Gateway if the backend is unreachable.
- **Unknown Routes:** Returns 404 Not Found if the path does not match any routing rules.
- **Header Injection:** Uses Go's built-in ReverseProxy which sanitizes Hop-by-Hop headers automatically.
