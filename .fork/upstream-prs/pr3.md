# Harden API authentication, CORS and rate limiting

**Merge order:** 3 of 4, stacked on PR 2.

## Fixes
- **`/rate-limit` was unauthenticated.** Anyone could change the global QPS (disable throttling, or set it to 1 to take the service down). It is now protected like the manage endpoints.
- **API keys:** rejected keys were logged in plaintext and keys were compared with a non-constant-time map lookup. Keys are now compared in constant time (SHA-256 + `subtle.ConstantTimeCompare`) and never logged. A custom `auth_apis` list used to *replace* the defaults and could silently expose every manage endpoint; it now only *adds* endpoints.
- **CORS:** the middleware reflected any `Origin` together with `Access-Control-Allow-Credentials: true`. New setting `cors_allowed_origins`: empty (default) answers `*` without credentials; when set, only exact matches are reflected and allowed credentials.
- **Global rate limit queued requests** (`limiter.Wait`) instead of rejecting them, so a flood turned into unbounded goroutines and connections. Over-limit requests now get `429` immediately.
- **No body size limits** on JSON endpoints: `check-data` 64 KB, `update-hot-config` 1 MB, `/rate-limit` 4 KB.

## New optional features (all off by default)
- **Per-client-IP rate limit** (`per_ip_rate_limit_qps` / `_burst`) for HTTP and a separate one for gRPC (`grpc_per_ip_rate_limit_*`), with `trusted_proxies` for `X-Forwarded-For` (right-to-left, spoofing-resistant; IPv6 per /64; bounded memory with eviction).
- **Bind a captcha to the client IP** that requested it (`bind_captcha_to_client_ip`).
- **README:** recommended deployment behind Nginx, where the browser only fetches captchas and the backend verifies the answer with an API key.

## Breaking changes for operators
- `/rate-limit` and every manage endpoint return `401` without a valid `X-API-Key`, even if `auth_apis` omits them. With the stock config (`"api_keys": []`) they cannot be used until a key is set.
- Clients over the global QPS get `429` instead of being delayed.
- A frontend that calls the API *with credentials* from another origin must be listed in `cors_allowed_origins`.

All new settings are validated and hot-reloadable.
