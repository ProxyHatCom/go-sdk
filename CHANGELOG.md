# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.3.0] - 2026-12-16

### Added

- `Connections` (List, Get, Revoke) and `ProxyDescriptors.Create` support for saved connection IDs and expiry times
- `ProxyTests` (Create, Get) with descriptor parameters or a saved connection ID, optional idempotency key and traffic budget
- `IsGoneError` for revoked or expired connections (HTTP 410)

## [0.2.0] - 2026-12-16

This release makes the SDK match the real public API. Most 0.1.0 calls used paths and fields that do not exist on `api.proxyhat.com`; several signatures change, so this is a breaking release.

### Added

- `ProxyDescriptors.Create`, `Subscription` (Cancel, BillingPortal), `ISPProxies`, `ISPStore`, `ISPSubscriptions`, `Tools` (IPInfo, ProxyCheck), `Plans.GetISP`, `Payments.Geo`
- `Reseller`: Apply, Account, Ledger, Catalog, Topups, Orders (Quote, Create, List, Get), Proxies (List, Get, Update, Renew, Test), Webhook (Get, Update, Deliveries, RotateSecret)
- `ConnectionURL` / `ConnectionUsername` helper for `gate.proxyhat.com` (HTTP 8080, `socks5h://` on 1080), with `ErrCityWithoutRegion`
- `GB()` and `BytesPerGB`; `Int64` pointer helper
- Retries: 429 on any method honouring `Retry-After` (capped at 60 s); 502/503/504 and connection errors on GET/PUT/DELETE only; never for a request carrying a one-time `twofa_code`; `WithMaxRetries` (default 2, 0 disables)
- `Error.Code`, `Error.Requires2FA`, `IsTwoFactorRequired`, `ErrorCode`
- `User-Agent: proxyhat-go/<version>` from a single `Version` constant
- Contract test against `testdata/api-routes.json`, `examples/`, `AGENTS.md`
- `SubUsers.Get` and `Locations` `Code`/`Availability` params
- `Page` for the reseller ledger, top-ups, orders, proxies and webhook deliveries

### Changed

- **Breaking:** traffic fields are `int64` bytes everywhere; `CreateSubUserParams.TrafficLimit` and `UpdateSubUserParams.TrafficLimit` are `*int64` (0 cuts the sub-user off)
- **Breaking:** `SubUsers.Update` and `Delete` send the uuid in the path and in the body; `Delete` and `BulkDelete` take an optional 2FA code; `ResetUsage` calls `POST /sub-users/reset-usage` and returns the sub-users
- **Breaking:** `BulkMoveToGroup` sends `sub_user_group_id`
- **Breaking:** analytics `Period` is an integer enum; analytics responses are decoded flat; `TotalResponse` has `Previous`
- **Breaking:** `CreatePaymentParams` has the real fields and no default gate; `Payments.Get/Check/Create` return the real shapes
- **Breaking:** `Preferences` and `APIKey` match the flat responses; `Plans` types match the real fields
- `RegisterParams` gained `TermsAccepted` and `CfTurnstileToken`
- Go 1.22 is the minimum; CI matrix is 1.22-1.24

### Removed - never worked against api.proxyhat.com

- `TwoFactor` (incl. password change) and `Email` services, `Auth.SupportedProviders`, `SocialAccounts`, `DisconnectSocial`, `OAuthRedirect` (dashboard-only routes, not in the public API)
- The `release` job in CI (releases are tags only)

### Fixed

- `ErrorCode` now reads reseller codes from `errors`, including `restriction.type`
- `Plans.GetRegular` and `Plans.GetSubscription` escape plan names in request paths
- `Reseller.Orders.Create` accepts nil params without panicking
- `ResellerOrder.Replayed` flags repeated purchases and renewals that return the original order
- Order quotes and purchases omit zero quantity so the server defaults to one
- Sticky session TTLs drop leftover seconds when they include hours
- Wrong paths and fields on sub-users, analytics, payments, plans, profile
- `SubUserGroups.Get` and `ProxyPresets.Get` called routes that do not exist; they now list and filter
- Clearing a sub-user group preserves the exact integer traffic limit in the same update
- Retries honour `Retry-After` on retryable responses even when the body is truncated
- The reseller purchase example requires a reusable `ORDER_KEY` to prevent duplicate purchases after a lost response

## [0.1.0] - 2026-02-14

### Added

- Initial release of ProxyHat Go SDK
- Client with functional options (`WithBaseURL`, `WithHTTPClient`, `WithTimeout`)
- Authentication service (register, login, logout, OAuth, social accounts)
- Sub-users service (CRUD, bulk operations, usage reset)
- Sub-user groups service (CRUD)
- Locations service (countries, regions, cities, ISPs, zipcodes with pagination)
- Analytics service (traffic, requests, domain breakdown)
- Proxy presets service (CRUD)
- Profile service (preferences, API keys)
- Two-factor authentication service (enable, disable, recovery codes, password change)
- Email service (request/confirm/cancel email change)
- Coupons service (validate, apply, redeem)
- Plans service (regular and subscription plans, pricing)
- Payments service (CRUD, invoice download, cryptocurrencies)
- Structured error types with status code helpers
- Zero external dependencies — stdlib `net/http` only

[0.3.0]: https://github.com/ProxyHatCom/go-sdk/releases/tag/v0.3.0
[0.2.0]: https://github.com/ProxyHatCom/go-sdk/releases/tag/v0.2.0
[0.1.0]: https://github.com/ProxyHatCom/go-sdk/releases/tag/v0.1.0
