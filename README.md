# Auth Service

A Go authentication-service development project exploring REST and gRPC integration, JWT authentication, and relational persistence.

## Technology

| Component | Library |
| --- | --- |
| Language | Go 1.24.2 |
| HTTP | Gin |
| RPC | gRPC and Protocol Buffers |
| Authentication dependencies | golang-jwt/jwt v5, golang.org/x/crypto |
| Persistence | GORM and SQLite |

The dependency versions and module configuration are recorded in [go.mod](go.mod).

## Development

Install Go 1.24.2 or later and a C compiler compatible with the CGO-based SQLite driver.

```bash
git clone https://github.com/Human-Unit/Auth-service.git
cd Auth-service
go mod download
go list ./...
go test ./...
```

Use the package listing to locate executable packages and inspect their configuration before running a server. Entrypoints, endpoints and runtime behavior have not been independently verified.

## Scope

This repository is a learning and development project, not a production-ready identity provider. Review secret management, credential storage, token expiration, transport security and dependency updates before using it with real users.
