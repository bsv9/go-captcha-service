# Repair the test suite and add container-based cache integration tests

**Merge order:** 1 of 4. The other PRs are stacked on this one.

## Why
On `master` the test suite does not build: `internal/logic`, `internal/server` and `internal/config` tests no longer compile against the production code, and the etcd/memcache tests require servers already running on the default ports (the etcd test also imports a module that is not in `go.mod`). Redis was only tested against miniredis. Without a working suite none of the follow-up fixes can be verified.

## Changes
- **Tests only, no production change** (`test: make the test suite build and pass again`):
  - rebuild the logic/server fixtures on the current `CacheManager` / `SvcContext` and test the real handlers and captcha ids;
  - use current config field names; apply a config file explicitly where file watching is disabled;
  - configure `auth_apis` for the API-key middleware tests;
  - skip two tests that document existing behaviour (the rate limiter queues instead of rejecting; the circuit breaker never sees handler failures); both are fixed in later PRs.
- **Container-based integration tests:**
  - `docker-compose.test.yml` starts Redis, etcd and Memcached with health checks on offset ports bound to `127.0.0.1`.
  - `make test-integration` starts them, runs `go test -tags integration ./internal/cache/...` and removes them, keeping the test exit status.
  - A shared contract test (set/get, overwrite, miss, delete, expiry, still present mid-TTL) runs against every backend. No new Go dependencies.
  - The etcd test is skipped here: it exposes a bug where every key is deleted right after it is written. The fix is in PR 4.

## How to test
```
go test ./...
make test-integration   # needs Docker Compose v2.3+
```
