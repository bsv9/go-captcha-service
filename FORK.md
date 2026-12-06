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

## Upstream pull requests

The topic branches below are grouped into four stacked PR branches for
upstream (merge in order; each one contains the previous). Their content
equals `master` without the fork-only files. PR descriptions:
`.fork/upstream-prs/pr1.md` ... `pr4.md`.

| PR branch | Contains | Upstream PR | Status |
|---|---|---|---|
| `pr/1-test-infrastructure` | chore/fix-test-build, test/container-integration-tests | [#7](https://github.com/wenlng/go-captcha-service/pull/7) | open |
| `pr/2-captcha-verification` | fix/one-time-captcha, fix/check-data-type-confusion, fix/random-captcha-keys, fix/no-answer-in-status-info | [#8](https://github.com/wenlng/go-captcha-service/pull/8) | open |
| `pr/3-api-hardening` | fix/protect-rate-limit-endpoint, fix/api-key-handling, fix/cors-whitelist, fix/request-limits, fix/per-ip-rate-limit, fix/bind-captcha-to-client, docs/nginx-backend-integration | [#9](https://github.com/wenlng/go-captcha-service/pull/9) | open |
| `pr/4-resources-and-operations` | fix/captcha-instance-map-races, fix/resource-path-hardening, fix/etcd-cache-lease, fix/memcache-client-lifecycle, fix/health-check-and-log-level, fix/dev-compose-localhost | [#10](https://github.com/wenlng/go-captcha-service/pull/10) | open |

A follow-up change goes to its topic branch as usual; then cherry-pick it
onto the PR branch that contains that topic (and rebase the later PR
branches onto it).

## Topic branches

Merge order into `master` follows the dependencies.

| Branch | Depends on | Summary | Upstream PR | Status |
|---|---|---|---|---|
| `chore/fix-test-build` | | Make the upstream test suite build and pass | not opened | in master |
| `test/container-integration-tests` | chore | Cache integration tests against containers | not opened | in master |
| `fix/etcd-cache-lease` | test/container-integration-tests | etcd deleted every key right after writing it | not opened | in master |
| `fix/one-time-captcha` | chore | Captcha keys are single-use; atomic check (no replay, no parallel guessing); pending/solved captchas are not destroyed by stray calls | not opened | in master |
| `fix/protect-rate-limit-endpoint` | chore | `/rate-limit` always requires an API key (breaking for keyless callers) | not opened | in master |
| `fix/random-captcha-keys` | chore | Random UUIDv4 keys; snowflake keys were predictable and collided within a millisecond | not opened | in master |
| `fix/cors-whitelist` | chore | `cors_allowed_origins`; no more reflecting any origin with credentials | not opened | in master |
| `fix/no-answer-in-status-info` | chore | `get-status-info` no longer returns the captcha answer | not opened | in master |
| `fix/per-ip-rate-limit` | chore | Optional per-client-IP rate limit for HTTP and (separately) gRPC, `trusted_proxies` (off by default) | not opened | in master |
| `fix/bind-captcha-to-client` | fix/per-ip-rate-limit | Optional binding of a captcha to the requesting client IP (off by default) | not opened | in master |
| `fix/check-data-type-confusion` | chore | **Critical:** check-data validated against the client-chosen captcha type; any captcha passed with "0,0" | not opened | in master |
| `fix/captcha-instance-map-races` | chore | Unsynchronised captcha instance maps; hot reload under traffic crashed the process | not opened | in master |
| `fix/resource-path-hardening` | chore | Resource path containment, image size limit, upload type checks, upload size limit enforced | not opened | in master |
| `fix/health-check-and-log-level` | chore | Docker health check always failed; log level was never applied | not opened | in master |
| `fix/request-limits` | chore | Global limiter rejects with 429 instead of queueing; JSON body size limits | not opened | in master |
| `fix/api-key-handling` | fix/protect-rate-limit-endpoint | API keys not logged, constant-time comparison, all manage endpoints always protected | not opened | in master |
| `fix/memcache-client-lifecycle` | chore | Memcache Close releases connections; cache_ttl capped at 30 days for memcache | not opened | in master |
| `fix/dev-compose-localhost` | chore | Development compose files bind store ports to 127.0.0.1 | not opened | in master |
| `docs/nginx-backend-integration` | fix/bind-captcha-to-client | README: recommended Nginx setup (browser fetches, backend verifies) | not opened | in master |

## Known open issues

- Basic slide mode (`slide-default`) returns the answer's Y as `display_y` by
  design; the tile is cut from the master image, so it is solvable by computer
  vision either way. Prefer `drag-default` or click captchas for sensitive forms.
- A verified captcha keeps the full `cache_ttl` until it is redeemed (a shorter
  verified TTL would need a per-call TTL in every cache backend).
- CORS preflight (OPTIONS) requests are answered before the per-IP limit, so
  browsers can read 429 responses; preflights are cheap.
- `get-status-info` returns the bound client IP (`client`) when
  `bind_captcha_to_client_ip` is on (management endpoint, API key required).
- Slide (±4 px) and rotate (±2°) tolerances are unchanged (UX decision).
- Dependency vulnerability scan (`govulncheck`) has not been run yet:
  `go run golang.org/x/vuln/cmd/govulncheck@v1.1.4 ./...`
- `GetDelCache` is covered against real etcd/Memcached only by an ad-hoc run;
  a committed integration test is still to be added.
- `README_zh.md` only partly reflects the fork's new settings (changes are
  written in English).
