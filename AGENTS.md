# AGENTS.md - ProxyHat Go SDK

Module `github.com/ProxyHatCom/go-sdk`, package `proxyhat`, standard library only. API base `https://api.proxyhat.com/v1`, auth `Authorization: Bearer <token>`.

## Coverage

Auth (Register, Login, User, Logout), SubUsers, SubUserGroups, Locations, Analytics, ProxyPresets, ProxyDescriptors, Connections, ProxyTests, Profile, Coupons, Plans (incl. ISP), Payments, Subscription, ISPProxies, ISPStore, ISPSubscriptions, Tools, Reseller (Apply, Account, Ledger, Catalog, Topups, Orders, Proxies, Webhook), plus the local `ConnectionURL` helper.

Not covered on purpose: webhooks, CRM, bot, ops, blog, discord, bug reports, partner/plan-grants, and dashboard-only flows (2FA management, email change, password change, social login).

`testdata/api-routes.json` is the list of real routes. `contract_test.go` drives every SDK method and fails if a request does not match a route. When adding a method, add it to that test.

## Traps

- **Bytes.** Traffic is integer bytes (`int64`), 1 GB = 10^9. Use `GB(n)`. Never send gigabytes or strings. Preserve integer precision when clearing a group.
- **0 cuts off.** `TrafficLimit: Int64(0)` stops all traffic for the sub-user. It is not "unlimited". `nil` leaves it unchanged.
- **City needs region.** `ConnectionURL` returns `ErrCityWithoutRegion`. Location codes are sent verbatim (lowercased), not slugified.
- **Default filter.** `ConnectionOptions.Filter == ""` means no quality filter; the server `ProxyDescriptors.Create` defaults to `filter-medium`. Do not change either silently.
- **POST is not retried on 5xx** (money: payments, orders, renewals). 429 is retried on any method, honouring `Retry-After` even with a truncated body. Never retry a request carrying a one-time `twofa_code`. 502/503/504 and network errors retry only GET/PUT/DELETE. Reseller orders and renewals need an `Idempotency-Key`. Reuse the same key for manual retries. The purchase example requires `ORDER_KEY` so callers can reuse the key after a lost response.
- **Reseller pagination.** Ledger, top-ups, orders, proxies and webhook deliveries take optional `Page` and `PerPage` fields.
- **Which token.** The API token (Bearer) is for `api.proxyhat.com`. The sub-user proxy username and password are for `gate.proxyhat.com`. They are different.
- **Response shapes differ.** Most responses are `{success,payload,meta,...}`; payments and analytics are flat or wrapped in `data`; `Payments.Create`, `Subscription.*`, `Payments.Geo` and `ISPProxies.Test` are decoded from the whole body (`doRequestWhole`). `unwrap` prefers `payload`, then `data`: a flat response that has a `data` key must use `doRequestWhole`.
- **Sub-user writes** send the uuid in the path and as `uuid` in the body. `Delete`/`BulkDelete` may need `twofa_code` (403 with `Requires2FA`).
- **No show route** for sub-user groups and proxy presets: `Get` lists and filters client-side.
- **Analytics are POST**; `period` is an integer (1=24h, 2=7d, 3=30d, 4=90d).
- ISP sales are discontinued for most accounts. Only `POST /payments` returns top-level `code` `ISP_DISCONTINUED`. Reseller endpoints return `isp_discontinued` under `errors.plan` or `errors.proxy`. `ErrorCode` surfaces both forms.

## Checks

Run the checks with Go 1.24 in Docker.

```bash
docker run --rm -v "$PWD":/w -w /w --user 1000 -e HOME=/tmp -e GOCACHE=/tmp/gc -e GOPATH=/tmp/gp golang:1.24 sh -c 'gofmt -l . && go vet ./... && go test -race ./...'
```

The version lives in `version.go` (`Version`) and is the only source for the `proxyhat-go/<version>` User-Agent. Releases are tags only; there is no release workflow.
