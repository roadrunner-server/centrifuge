# Changelog

## 6.1.2 (2026-12-29)

### 🎯 Core

- 📦 **Dependencies**: Update `github.com/roadrunner-server/pool/v2` to `v2.1.1`, `github.com/roadrunner-server/events` to `v1.1.1`, `github.com/roadrunner-server/api-go/v6` to `v6.1.1`, `google.golang.org/grpc` to `v1.86.0`, `github.com/prometheus/common` to `v0.75.0`, `golang.org/x/net`, and `golang.org/x/text`.

## 6.1.1 (2026-12-11)

### 🎯 Core

- 🐛 **Idle-worker readiness**: Restore `Ready()` to require at least one idle worker (`fsm.StateReady`) while preserving `IsActive()` in `Status()` and nil-pool guards. See [PR #260](https://github.com/roadrunner-server/centrifuge/pull/260).
- 📦 **Dependencies**: Update `github.com/roadrunner-server/goridge/v4` to `v4.0.2`, `google.golang.org/grpc` to `v1.85.1`, test dependencies, and the Go toolchain in `go.mod`, `tests/go.mod`, and `go.work` to `go1.27.5`.

## 6.1.0 (2026-12-06)

### 🎯 Core

- ✨ **Multi-address binding**: Accept either a single listen address string or a list of addresses in `centrifuge.proxy_address`, serve all gRPC proxy listeners concurrently, and stop sibling listeners on serve errors. See [PR #257](https://github.com/roadrunner-server/centrifuge/pull/257) and [roadrunner#2448](https://github.com/roadrunner-server/roadrunner/issues/2448).
- 📦 **Dependencies**: Update `github.com/roadrunner-server/tcplisten` to `v1.7.0`.

## 6.0.1 (2026-12-01)

### 🎯 Core

- 🐛 **Worker readiness**: Treat active workers as ready in `Ready()` checks and assign `p.pool` only after pool creation succeeds. See [PR #253](https://github.com/roadrunner-server/centrifuge/pull/253) and [roadrunner#2403](https://github.com/roadrunner-server/roadrunner/issues/2403).
- ✨ **JSON v2**: Migrate proxy metadata JSON encoding to `encoding/json/v2` while preserving binary gRPC metadata handling. See [PR #251](https://github.com/roadrunner-server/centrifuge/pull/251).
- 📦 **Dependencies**: Update `github.com/roadrunner-server/goridge/v4` to `v4.0.1`, `github.com/roadrunner-server/pool/v2` to `v2.0.1`, `github.com/roadrunner-server/api-go/v6` to `v6.1.0`, `github.com/roadrunner-server/api-plugins/v6` to `v6.0.0`, `github.com/roadrunner-server/errors` to `v1.6.0`, `github.com/roadrunner-server/tcplisten` to `v1.6.1`, `github.com/prometheus/client_golang` to `v1.25.0`, `google.golang.org/grpc` to `v1.85.0`, and the Go toolchain in `go.mod`, `tests/go.mod`, and `go.work` to `go1.27.4`.
