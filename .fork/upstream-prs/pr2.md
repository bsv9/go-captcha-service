# Fix captcha bypass, replay and key collisions

**Merge order:** 2 of 4, stacked on PR 1 (test suite).

This PR fixes vulnerabilities that let an automated client pass captchas without solving them. We observed them being exploited against a login form.

## Vulnerabilities fixed
1. **Universal captcha bypass via type confusion (critical).** `check-data` picks the validation logic from the client-supplied `id` but never compared it with the type of the stored captcha. Decoding another type's answer yields zero values, so a trivial answer matched:
   ```
   GET  /api/v1/public/get-data?id=rotate-default                              -> key K
   POST /api/v1/public/check-data {"id":"slide-default","captchaKey":"K","value":"0,0"} -> "ok"
   GET  /api/v1/public/check-status?captchaKey=K                               -> "ok"
   ```
   Works for every type pair, over HTTP and gRPC. `CheckData` now rejects entries of another type before decoding.
2. **Replay of solved captchas.** A solved key kept `status=1` for the whole `cache_ttl` (1800 s in the shipped config): `check-data` answered `ok` again for the same key and answer, and `check-status` only read the entry. One solve could be reused from many IPs.
3. **Parallel guessing.** `check-data` did read → validate → write in separate steps, so concurrent requests could test many guesses against one challenge.
4. **Predictable and colliding keys.** Keys were snowflake IDs from a `snowflake.Node` created on every call, so all keys issued within the same millisecond were identical (1998 duplicates in 2000 back-to-back calls). Concurrent users overwrote each other's captcha.
5. **Answer leak.** `get-status-info` (HTTP and gRPC) returned the stored solution (coordinates, angle, dots).

## Changes
- New `Cache.GetDelCache`: an atomic read-and-delete for every backend (memory under the write lock, Redis via a Lua script that works before 6.2, etcd `Delete` with `WithPrevKV`, Memcached `Get` + `DelCAS`).
- `check-data` atomically takes a *pending* entry, checks its type, evaluates exactly one answer, and only on success stores it back as verified. A wrong answer consumes the key. A solved captcha is not destroyed by a stray `check-data`.
- `check-status` redeems a verified captcha exactly once (also under concurrency) and leaves a pending one untouched.
- Captcha keys are random UUIDv4 from `crypto/rand`. The unused snowflake helpers and dependency are removed.
- `get-status-info` returns type and status only; `data` is always `{}`.

## Compatibility
Request and response formats are unchanged. Behaviour changes: a captcha key is single-use, and `check-status` returns `ok` once per solved key. The README documents that only the application backend should call `check-status`. Keys are UUID strings instead of decimal numbers (still opaque strings).

## Tests
Regression tests for every cross-type combination, replay, single redemption under 50 concurrent calls, parallel guessing, atomic `GetDelCache` (memory, Redis; also verified against real etcd and Memcached), key uniqueness and format, and the status-info response shape.
