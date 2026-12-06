# Changelog

## [6.1.0](https://github.com/roadrunner-server/centrifuge/compare/v6.0.1...v6.1.0) (2026-12-06)


### Features

* support multiple proxy listen addresses in centrifuge ([#257](https://github.com/roadrunner-server/centrifuge/issues/257)) ([bf92d7e](https://github.com/roadrunner-server/centrifuge/commit/bf92d7edee460d5d043e9f271a8b284a65783ab5))

## 6.0.1 (2026-12-01)

### 🎯 Core

- 🐛 **Worker readiness**: Treat active workers as ready in `Ready()` checks and assign `p.pool` only after pool creation succeeds. See [PR #253](https://github.com/roadrunner-server/centrifuge/pull/253) and [roadrunner#2403](https://github.com/roadrunner-server/roadrunner/issues/2403).
- ✨ **JSON v2**: Migrate proxy metadata JSON encoding to `encoding/json/v2` while preserving binary gRPC metadata handling. See [PR #251](https://github.com/roadrunner-server/centrifuge/pull/251).
- 📦 **Dependencies**: Update `github.com/roadrunner-server/goridge/v4` to `v4.0.1`, `github.com/roadrunner-server/pool/v2` to `v2.0.1`, `github.com/roadrunner-server/api-go/v6` to `v6.1.0`, `github.com/roadrunner-server/api-plugins/v6` to `v6.0.0`, `github.com/roadrunner-server/errors` to `v1.6.0`, `github.com/roadrunner-server/tcplisten` to `v1.6.1`, `github.com/prometheus/client_golang` to `v1.25.0`, `google.golang.org/grpc` to `v1.85.0`, and the Go toolchain in `go.mod`, `tests/go.mod`, and `go.work` to `go1.27.4`.
