# Fix resource handling, concurrency crashes and operational bugs

**Merge order:** 4 of 4, stacked on PR 3.

## Fixes
- **Resource path containment.** `IsSubPath` was inverted and had no separator boundary (sibling directories such as `resources-backup` were reachable through `get-resource-list` / `delete-resource`). Resource paths in `gocaptcha.json` were not contained at all: a hot config update with `"file_dir": "../../etc"` made the service read arbitrary files and serve decoded images to anonymous clients. All resource paths are now confined to the resource directory, in validation and in every loader.
- **Image decode bomb.** Images are limited to 4096x4096 (header checked before decoding). The decoder is chosen by content, not by the case-sensitive extension.
- **Uploads:** only PNG/JPEG (content must match the extension) and TrueType fonts are accepted; files are created with `O_EXCL`; partial files are removed; the 10 MB limit is now actually enforced (`FormValue` used to parse the body before the limit was installed).
- **Crash on hot reload.** Captcha instance maps were read without the right lock while hot reloads wrote them — a fatal `concurrent map read and map write`. All maps share one `RWMutex`; instances are built outside the lock; reloads are serialised.
- **etcd cache deleted every key immediately** (`defer session.Close()` revoked the lease the key was attached to), so with `cache_type: etcd` every captcha failed. Keys now get their own lease with the cache TTL. The etcd integration test from PR 1 is enabled.
- **Memcached:** `Close` released nothing (connections leaked on every cache hot swap); `cache_ttl` above 30 days is rejected because Memcached treats it as an absolute timestamp.
- **Docker health check never passed:** it expected 404 from `/status/health` (which returns 200), the flag was passed without a value, and `CMD [...] || exit 1` needs a shell that the `scratch` image does not have.
- **`log_level` / `--log-level` had no effect** (`WithOptions` result discarded; the flag was not merged into the config).
- **Development compose files** published unauthenticated Redis, etcd, Memcached and others on all interfaces; ports are now bound to `127.0.0.1`.

## Compatibility
HTTP and gRPC contracts are unchanged. Configurations whose resource paths leave the resource directory, or that reference images larger than 4096x4096, are rejected (at startup the service falls back to the built-in resources with a warning). Uploads of other file types are rejected with a 400.
