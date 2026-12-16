# ProxyHat Go SDK

[![Go Reference](https://pkg.go.dev/badge/github.com/ProxyHatCom/go-sdk.svg)](https://pkg.go.dev/github.com/ProxyHatCom/go-sdk?utm_source=github&utm_medium=readme&utm_campaign=sdk-go)
[![Go Version](https://img.shields.io/github/go-mod/go-version/ProxyHatCom/go-sdk)](https://github.com/ProxyHatCom/go-sdk/blob/main/go.mod)
[![CI](https://github.com/ProxyHatCom/go-sdk/actions/workflows/ci.yml/badge.svg)](https://github.com/ProxyHatCom/go-sdk/actions/workflows/ci.yml)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://github.com/ProxyHatCom/go-sdk/blob/main/LICENSE)

The official Go client library for the [ProxyHat](https://proxyhat.com?utm_source=github&utm_medium=readme&utm_campaign=sdk-go) API (`https://api.proxyhat.com/v1`).

## Installation

```bash
go get github.com/ProxyHatCom/go-sdk
```

**Requirements:** Go 1.22+. No dependencies beyond the standard library.

## Authentication

Create an API key in the [dashboard](https://dashboard.proxyhat.com) and pass it to `NewClient`. It is sent as `Authorization: Bearer <key>`.

There are two different credentials, do not mix them up:

- the **API token** authenticates calls to `api.proxyhat.com` (this SDK);
- the **proxy username and password** of a sub-user authenticate traffic through `gate.proxyhat.com`.

```go
client := proxyhat.NewClient(os.Getenv("PROXYHAT_API_KEY"))
```

Options: `WithBaseURL`, `WithHTTPClient`, `WithTimeout`, `WithMaxRetries`.

## Quick start

```go
ctx := context.Background()
client := proxyhat.NewClient(os.Getenv("PROXYHAT_API_KEY"))

su, err := client.SubUsers.Create(ctx, proxyhat.CreateSubUserParams{
	ProxyPassword: "ChangeMe12345",              // 9-40 letters/digits
	TrafficLimit:  proxyhat.Int64(proxyhat.GB(5)), // bytes
})
if err != nil {
	log.Fatal(err)
}

proxyURL, err := proxyhat.ConnectionURL(proxyhat.ConnectionOptions{
	Username: su.ProxyUsername,
	Password: "ChangeMe12345",
	Country:  "us",
})
// http://<user>-country-us:<pass>@gate.proxyhat.com:8080
```

## Units: traffic is in bytes

Every traffic field (`TrafficLimit`, `UsedTraffic`, analytics) is an integer number of **bytes**, and 1 GB = 10^9 bytes. Use `proxyhat.GB(n)` to convert; fields are `int64`.

`TrafficLimit` of **0 cuts the sub-user off** (no traffic), it does not mean "unlimited". Omit the field to leave it unchanged.

## Errors

All API errors are `*proxyhat.Error` (rate limits are `*proxyhat.RateLimitError`) with `StatusCode`, `Message`, `Errors`, and:

- `Code`: the machine-readable business code when available (for example `ISP_DISCONTINUED`, `insufficient_balance`, `connection_expired`, `idempotency_conflict`);
- `Requires2FA`: true on a 403 that asks for a two-factor code; repeat the call with `TwofaCode` set.

```go
_, err := client.Payments.Create(ctx, params)
switch {
case proxyhat.IsTwoFactorRequired(err):
	// ask for the code, retry with it
case proxyhat.ErrorCode(err) == "ISP_DISCONTINUED":
	// show a message
case proxyhat.IsRateLimitError(err):
	rle, _ := proxyhat.AsRateLimitError(err)
	log.Printf("retry after %d s", rle.RetryAfter)
}
```

Helpers: `IsAuthenticationError`, `IsPermissionError`, `IsNotFoundError`, `IsGoneError`, `IsValidationError`, `IsRateLimitError`, `IsTwoFactorRequired`, `ErrorCode`.

## Retries

The default is 2 retries (`WithMaxRetries(n)`; 0 disables):

- **429** is retried on any method, waiting for `Retry-After` (capped at 60 s) even if the response body is truncated. A request carrying a `twofa_code` is never retried, because a TOTP code is single-use;
- **502/503/504 and connection errors** are retried only for GET, PUT and DELETE. A **POST is never retried on a 5xx**, because the request may have been processed (a duplicate payment or order). For `Reseller.Orders.Create` and `Reseller.Proxies.Renew` the generated `IdempotencyKey` is written back into the params struct you pass (`CreateResellerOrderParams`, `RenewResellerProxyParams`); after a network error call again with the same struct.

The [reseller order example](examples/reseller-order) only quotes by default. To buy, set `CONFIRM=1` and a unique `ORDER_KEY`. Save the key before running the example. If the response is lost, the order may already have succeeded. Rerun the same order with the same key to avoid buying twice. Use a new key for each new purchase.

The rate limit is 120 requests per minute.

## Building a proxy URL

`ConnectionURL` builds the gateway URL locally, with no API call. HTTP uses port 8080, SOCKS5 uses 1080 with the `socks5h://` scheme (DNS resolved by the gateway).

```go
u, err := proxyhat.ConnectionURL(proxyhat.ConnectionOptions{
	Username: "user", Password: "pass",
	Protocol: proxyhat.ProtocolSOCKS5,
	Country:  "de", Region: "berlin", City: "berlin",
	Session:  proxyhat.SessionSticky, TTLSeconds: 3600,
	Filter:   proxyhat.FilterMedium,
})
```

A **city needs a region**: `ConnectionURL` returns `ErrCityWithoutRegion` otherwise. Leaving `Filter` empty adds no filter token, which means no quality filtering. The server-side `ProxyDescriptors.Create` defaults to `filter-medium`, so set `FilterMedium` here if you want the same pool.

## Saved connections and proxy tests

`ProxyDescriptors.Create` returns a `ConnectionID` and `ConnectionExpiresAt`. Reuse the ID for 30 days after its last use to rebuild a descriptor or test the target. A fresh test uses the sub-user's traffic.

```go
d, err := client.ProxyDescriptors.Create(ctx, &proxyhat.CreateProxyDescriptorParams{
	SubUserUUID: id, Protocol: proxyhat.ProtocolHTTP,
})
if err != nil {
	log.Fatal(err)
}

op, err := client.ProxyTests.Create(ctx, &proxyhat.CreateProxyTestParams{
	CreateProxyDescriptorParams: proxyhat.CreateProxyDescriptorParams{ConnectionID: d.ConnectionID},
	Mode: "summary",
})
if err != nil {
	log.Fatal(err)
}
if op.Error != nil {
	log.Print(op.Error.Message)
} else if op.Observed != nil {
	fmt.Println(op.Observed.IP)
}
```

You can also pass the original descriptor parameters directly in `CreateProxyDescriptorParams`. Summary mode can reuse a successful test from the last 10 minutes. For manual retries, reuse the same optional `IdempotencyKey` and request body. Read the result for 90 days with `client.ProxyTests.Get(ctx, op.OperationID)`.

## Resources

One example per resource. Runnable scripts are in [examples/](examples).

Reseller ledger entries, top-ups, orders, proxies and webhook deliveries accept `Page` and `PerPage`. For example, pass `&proxyhat.ResellerOrdersParams{Page: proxyhat.Int(2), PerPage: proxyhat.Int(25)}` to `client.Reseller.Orders.List` for the second page. Request the next page while `CurrentPage < LastPage`.

```go
// Sub-users (traffic in bytes; PUT/DELETE send the uuid in path and body)
users, _ := client.SubUsers.List(ctx)
_, _ = client.SubUsers.Update(ctx, id, proxyhat.UpdateSubUserParams{TrafficLimit: proxyhat.Int64(proxyhat.GB(10))})
_, _ = client.SubUsers.ResetUsage(ctx, []string{id})
_ = client.SubUsers.Delete(ctx, id, nil)

// Sub-user groups
g, _ := client.SubUserGroups.Create(ctx, proxyhat.CreateSubUserGroupParams{Name: "team"})
_, _ = client.SubUsers.BulkMoveToGroup(ctx, []string{id}, &g.ID)

// Locations
// The server returns at most Limit rows (default 100) plus a leading "Random"
// row on the first page. Increase Offset by Limit until fewer than Limit
// rows come back, excluding "Random" from the count.
countries, _ := client.Locations.Countries(ctx, &proxyhat.LocationParams{Limit: proxyhat.Int(100)})

// Analytics (POST; period is an integer enum)
ts, _ := client.Analytics.Traffic(ctx, &proxyhat.AnalyticsParams{Period: proxyhat.Period7d})

// Proxy presets (no show route: Get lists and filters)
presets, _ := client.ProxyPresets.List(ctx)

// Proxy descriptors: the server builds a ready URL for a sub-user
d, _ := client.ProxyDescriptors.Create(ctx, &proxyhat.CreateProxyDescriptorParams{
	SubUserUUID: id, Protocol: proxyhat.ProtocolHTTP, Location: &proxyhat.DescriptorLocation{Country: "us"},
})

// Profile and API keys
prefs, _ := client.Profile.GetPreferences(ctx)
keys, _ := client.Profile.ListAPIKeys(ctx)

// Coupons
cr, _ := client.Coupons.Validate(ctx, proxyhat.CouponParams{Code: "WELCOME"})

// Plans
regular, _ := client.Plans.ListRegular(ctx)
sub, _ := client.Plans.ListSubscriptions(ctx)
isp, _ := client.Plans.GetISP(ctx, planID)

// Payments: there is no default gate, pick one (see Payments.Geo)
pay, _ := client.Payments.Create(ctx, proxyhat.CreatePaymentParams{
	Type: proxyhat.PaymentTypeRegular, PlanID: planID, Gate: proxyhat.GateCard,
})
status, _ := client.Payments.Check(ctx, pay.PaymentID)
geo, _ := client.Payments.Geo(ctx)

// Subscription
_, _ = client.Subscription.BillingPortal(ctx)
_, _ = client.Subscription.Cancel(ctx)

// ISP proxies, store and auto-renewal
list, _ := client.ISPProxies.List(ctx)
_, _ = client.ISPProxies.UpdateNotes(ctx, ispID, "primary")
_, _ = client.ISPProxies.Test(ctx, ispID)
cat, _ := client.ISPStore.Catalog(ctx)
_ = client.ISPSubscriptions.Cancel(ctx, subID)

// Tools
info, _ := client.Tools.IPInfo(ctx, "8.8.8.8")
res, _ := client.Tools.ProxyCheck(ctx, "host:port:user:pass", nil)

// Reseller: account, catalog, ledger, topups, orders, proxies, webhook
acc, meta, _ := client.Reseller.Account(ctx)
plans, _, _ := client.Reseller.Catalog.List(ctx)
topup, _ := client.Reseller.Topups.Create(ctx, &proxyhat.CreateResellerTopupParams{AmountUSD: 100})
key := strings.TrimSpace(os.Getenv("ORDER_KEY"))
if key == "" {
	log.Fatal("set ORDER_KEY and reuse it for retries of this order")
}
order, _ := client.Reseller.Orders.Create(ctx, &proxyhat.CreateResellerOrderParams{
	PlanID: plans[0].ID, Quantity: 1, IdempotencyKey: key,
})
whk, _ := client.Reseller.Webhook.Get(ctx)
```

## Services

| Service | Methods |
|---------|---------|
| `client.Auth` | Register, Login, User, Logout |
| `client.SubUsers` | List, Create, Get, Update, Delete, ResetUsage, BulkDelete, BulkMoveToGroup |
| `client.SubUserGroups` | List, Create, Get, Update, Delete |
| `client.Locations` | Countries, Regions, Cities, ISPs, Zipcodes |
| `client.Analytics` | Traffic, TrafficTotal, Requests, RequestsTotal, DomainBreakdown |
| `client.ProxyPresets` | List, Create, Get, Update, Delete |
| `client.ProxyDescriptors` | Create |
| `client.Connections` | List, Get, Revoke |
| `client.ProxyTests` | Create, Get |
| `client.Profile` | GetPreferences, UpdatePreferences, ListAPIKeys, CreateAPIKey, DeleteAPIKey, RegenerateAPIKey |
| `client.Coupons` | Validate, Apply, Redeem |
| `client.Plans` | ListRegular, ListSubscriptions, GetRegular, GetSubscription, GetISP, PricingRegular, PricingSubscriptions |
| `client.Payments` | List, Create, Get, Check, Invoice, Cryptocurrencies, Geo |
| `client.Subscription` | Cancel, BillingPortal |
| `client.ISPProxies` | List, History, Get, UpdateNotes, Test |
| `client.ISPStore` | Catalog, TariffRequest |
| `client.ISPSubscriptions` | Cancel |
| `client.Tools` | IPInfo, ProxyCheck |
| `client.Reseller` | Apply, Account, Ledger; Catalog, Topups, Orders, Proxies, Webhook sub-services |

Not covered: webhooks, CRM, bot, ops, blog, discord, bug reports and partner endpoints.

## Documentation

- [Getting Started](https://docs.proxyhat.com?utm_source=github&utm_medium=readme&utm_campaign=sdk-go&utm_content=getting-started)
- [API Reference](https://docs.proxyhat.com/api/auth?utm_source=github&utm_medium=readme&utm_campaign=sdk-go&utm_content=api-reference)
- [Full Documentation](https://docs.proxyhat.com?utm_source=github&utm_medium=readme&utm_campaign=sdk-go&utm_content=docs-home)

## Links

- [ProxyHat](https://proxyhat.com?utm_source=github&utm_medium=readme&utm_campaign=sdk-go&utm_content=links) — Residential & mobile proxy network
- [Dashboard](https://dashboard.proxyhat.com?utm_source=github&utm_medium=readme&utm_campaign=sdk-go&utm_content=links) — Manage proxies, sub-users, and API keys
- [GitHub](https://github.com/ProxyHatCom/go-sdk) — Source code & issue tracker

## License

MIT — see [LICENSE](LICENSE) for details.
