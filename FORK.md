# bsv9/go-captcha-service fork

This fork tracks [wenlng/go-captcha-service](https://github.com/wenlng/go-captcha-service)
and carries security and reliability fixes that are proposed upstream but may
not be merged there yet. `master` in this fork is the deployable build:
upstream plus every fix listed below.

## Branch model

| Branch | Content | Rules |
|---|---|---|
| `upstream/master` (remote `upstream`) | Upstream code as is | Fetch only |
| `fix/*`, `test/*`, `chore/*` | One change each, based on upstream | Source of upstream PRs. May be rebased and force-pushed (`--force-with-lease`) |
| `master` | Upstream + all topic branches | Merge only (`--no-ff`). Never rebase or force-push |

One-time setup in a clone:

```sh
git remote add upstream https://github.com/wenlng/go-captcha-service
git config rerere.enabled true      # reuse recorded conflict resolutions
git config rerere.autoupdate true
```

## Workflows

**New fix**

1. `git fetch upstream`
2. Branch from `upstream/master`. Until `chore/fix-test-build` is merged
   upstream, branch from `chore/fix-test-build` instead, so the tests build.
3. Commit, add tests, run `go test ./...` (and `make test-integration` for
   cache changes), get a review, then push and open the upstream PR.
4. `git checkout master && git merge --no-ff fix/<name>` and push.

**Follow-up change to an existing fix:** commit on the topic branch, then merge
that branch into `master` again. Do not edit `master` directly, except to
resolve merge conflicts or to change fork-only files such as this one.

**Upstream moved**

1. `git fetch upstream`
2. `git checkout master && git merge upstream/master`
3. Rebase every open topic branch onto `upstream/master` and push it with
   `--force-with-lease`, so the upstream PRs stay clean.

**Upstream merged one of our PRs:** the next upstream merge into `master` is
(nearly) conflict-free because the content is identical. Delete the topic
branch and mark it as merged below.

**Upstream rejected one of our PRs:** keep the fix. It stays in `master`.

## Releases

Tag `master` as `v<upstream version>-bsv9.<n>`, e.g. `v1.0.4-bsv9.1`.
Build images under your own name: `make docker-build DOCKER_IMAGE=<registry>/go-captcha-service`
(the Makefile default is the upstream image name).

## Tests

- `go test ./...`: unit tests, no external services.
- `make test-integration`: starts Redis, etcd and Memcached from
  `docker-compose.test.yml`, runs the cache integration tests, removes the
  containers. Requires Docker Compose v2.3+.

## Topic branches

Merge order into `master` follows the dependencies.

| Branch | Depends on | Summary | Upstream PR | Status |
|---|---|---|---|---|
| `chore/fix-test-build` | | Make the upstream test suite build and pass | not opened | in master |
| `test/container-integration-tests` | chore | Cache integration tests against containers | not opened | in master |
| `fix/etcd-cache-lease` | test/container-integration-tests | etcd deleted every key right after writing it | not opened | in master |
| `fix/one-time-captcha` | chore | Captcha keys are single-use; atomic check (no replay, no parallel guessing) | not opened | in master |
| `fix/protect-rate-limit-endpoint` | chore | `/rate-limit` always requires an API key (breaking for keyless callers) | not opened | in master |
| `fix/random-captcha-keys` | chore | Random UUIDv4 keys; snowflake keys were predictable and collided within a millisecond | not opened | in master |
| `fix/cors-whitelist` | chore | `cors_allowed_origins`; no more reflecting any origin with credentials | not opened | in master |
| `fix/no-answer-in-status-info` | chore | `get-status-info` no longer returns the captcha answer | not opened | in master |
| `fix/per-ip-rate-limit` | chore | Optional per-client-IP rate limit and `trusted_proxies` (off by default) | not opened | in master |
| `fix/bind-captcha-to-client` | fix/per-ip-rate-limit | Optional binding of a captcha to the requesting client IP (off by default) | not opened | in master |

## Known open issues

- Basic slide mode (`slide-default`) returns the answer's Y as `display_y` by
  design; the tile is cut from the master image, so it is solvable by computer
  vision either way. Prefer `drag-default` or click captchas for sensitive forms.
- The global rate limiter waits for a token instead of rejecting (requests
  queue up rather than get 429).
- The circuit breaker (HTTP and gRPC) never sees handler failures, so it never
  trips.
- `GetDelCache` is covered against real etcd/Memcached only by an ad-hoc run;
  a committed integration test is still to be added.
