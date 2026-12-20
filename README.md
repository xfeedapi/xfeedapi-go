# xfeedapi-go

[![pkg.go.dev](https://pkg.go.dev/badge/github.com/xfeedapi/xfeedapi-go.svg)](https://pkg.go.dev/github.com/xfeedapi/xfeedapi-go)
[![Go CI](https://github.com/xfeedapi/xfeedapi-go/actions/workflows/ci.yml/badge.svg)](https://github.com/xfeedapi/xfeedapi-go/actions/workflows/ci.yml)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

Official zero-dependency Go SDK for **[XFeedAPI](https://xfeedapi.com)** — Public X (Twitter) Data API with 1-line `twitterapi.io` drop-in compatibility, non-expiring PAYG credits ($0.060–$0.080/1K tweets, $0.010/1K followers), 50% cache-hit discounts, Fair Empty `$0` protection, and accountless x402 Base USDC pay-per-request settlement.

- **Website & Dashboard:** https://xfeedapi.com
- **API Reference & OpenAPI 3.1:** https://xfeedapi.com/docs
- **Pricing & PAYG Credit Packs:** https://xfeedapi.com/pricing
- **x402 Base USDC Docs:** https://xfeedapi.com/docs/x402
- **Hosted MCP Server:** https://mcp.xfeedapi.com/mcp

## Installation

```bash
go get github.com/xfeedapi/xfeedapi-go
```

Requires Go 1.22+. Uses only the Go standard library (`net/http`, `encoding/json`) with zero third-party dependencies.

## Quickstart

Create an API key (`xf_...`) at https://xfeedapi.com (includes **5,000 free trial credits**, no credit card required) and set `XFEEDAPI_API_KEY`:

```go
package main

import (
	"context"
	"fmt"
	"log"

	xfeedapi "github.com/xfeedapi/xfeedapi-go"
)

func main() {
	client, err := xfeedapi.NewClient("") // reads XFEEDAPI_API_KEY
	if err != nil {
		log.Fatal(err)
	}

	ctx := context.Background()

	// 1. User profile lookup
	profile, err := client.GetUserInfo(ctx, "elonmusk")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%s (@%s) — %d followers (cache=%s, credits_used=%d)\n",
		profile.Data.Name, profile.Data.UserName, profile.Data.Followers,
		profile.Meta.CacheStatus, profile.Meta.CreditsUsed)

	// 2. Advanced search with cursor pagination
	search, err := client.AdvancedSearch(ctx, xfeedapi.SearchOptions{
		Query:     `from:openai OR "gpt-5" lang:en`,
		QueryType: "Latest",
	})
	if err != nil {
		log.Fatal(err)
	}
	for _, tweet := range search.Tweets {
		fmt.Printf("[%s] %s\n", tweet.ID, tweet.Text)
	}

	// 3. Batch hydrate up to 50 tweets
	batch, err := client.GetTweetsByIDs(ctx, []string{"1891234567890123456"})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Hydrated %d tweets (%d unavailable)\n", len(batch.Tweets), len(batch.Unavailable))
}
```

## Migrating from twitterapi.io (HTTP 410)

Effective December 19, 2026, `https://api.twitterapi.io` permanently returns `HTTP 410 Gone` (`service_discontinued`).

For existing Go `net/http` callers, replace only the base URL and header:

```go
baseURL := os.Getenv("TWITTER_API_BASE_URL")
if baseURL == "" {
	baseURL = "https://api.xfeedapi.com"
}
req, _ := http.NewRequestWithContext(ctx, http.MethodGet,
	baseURL+"/twitter/user/info?userName=openai", nil)
req.Header.Set("X-API-Key", os.Getenv("XFEEDAPI_API_KEY"))
```

Or adopt `github.com/xfeedapi/xfeedapi-go` (`go get github.com/xfeedapi/xfeedapi-go`) for zero-dependency typed responses across public read-only X endpoints.

- **Scope:** 37 compatible public read-only `/twitter/*` routes across 24 actions. Write/posting, login/cookie sessions, DMs, `/oapi/my/info`, `/twitter/article`, and WebSocket/Webhook streams require Official X API v2 or a dedicated webhook provider.
- **Billing & Trial:** `5,000` free credits (14 days, no card), non-expiring PAYG (`$1 = 100,000 cr`, `+20%` first top-up bonus), Whop (Card/Apple Pay), Alipay (CNY), NOWPayments Crypto (`+2%`), accountless x402 Base USDC.
- **Guide:** <https://xfeedapi.com/docs/twitterapi-io-migration>

## Authentication Options

Both `Authorization: Bearer xf_...` (default) and `X-API-Key: xf_...` are supported:

```go
client, err := xfeedapi.NewClient("xf_your_key",
	xfeedapi.WithAuthHeaderMode(xfeedapi.AuthAPIKey),
)
```

## Supported Endpoints

| Method | Endpoint | Description |
| --- | --- | --- |
| `GetUserInfo` / `GetUserInfoByID` | `/twitter/user/info`, `/twitter/user/info_by_id` | Public profile by handle or ID |
| `BatchUsersByIDs` | `/twitter/user/batch_info_by_ids` | Up to 100 profiles per call |
| `GetUserAbout` | `/twitter/user_about` | Region, username history, verification metadata |
| `GetUserLastTweets` | `/twitter/user/last_tweets` | Pinned tweet + recent timeline |
| `GetUserTimeline` / `GetUserTweets` / `GetUserTweetsAndReplies` / `GetUserMedia` / `GetUserHighlights` | `/twitter/user/*` | User timelines, replies, media, highlights |
| `GetUserFollowers` / `GetUserFollowings` / `GetVerifiedFollowers` | `/twitter/user/*` | Paginated follower/following lists |
| `GetUserMentions` / `SearchUsers` | `/twitter/user/mentions`, `/twitter/user/search` | Mentions and user search |
| `GetTweetsByIDs` / `GetTweetDetail` | `/twitter/tweets`, `/twitter/tweet/detail` | Batch tweet hydration (up to 50) or single detail |
| `AdvancedSearch` | `/twitter/tweet/advanced_search` | Full X search operators (`Latest` / `Top`) |
| `GetTweetReplies` / `GetTweetThreadContext` / `GetTweetQuotes` / `GetTweetRetweeters` | `/twitter/tweet/*` | Replies, full threads, quote posts, retweeters |
| `GetListInfo` / `GetListTweets` / `GetListMembers` / `GetListSubscribers` | `/twitter/list/*` | List metadata, timelines, members, subscribers |
| `GetCommunityInfo` / `GetCommunityTweets` / `GetCommunityMembers` | `/twitter/community/*` | Community metadata, posts, members |
| `GetTrends` | `/twitter/trends` | Trending topics (`trending`, `news`, `sports`, `entertainment`) |
| `GetSpaceDetail` | `/twitter/spaces/detail` | Audio Space metadata and participants |
| `Do` | Any `/twitter/*` or `/v1/*` path | Low-level typed GET helper with `ResponseMeta` |

Pass `xfeedapi.WithFresh()` to any method to bypass the gateway cache (`fresh=true`).

## Error Handling & x402 Pay-Per-Request

```go
_, err := client.AdvancedSearch(ctx, xfeedapi.SearchOptions{Query: "golang"})
var apiErr *xfeedapi.APIError
if errors.Is(err, xfeedapi.ErrRateLimited) && errors.As(err, &apiErr) {
	time.Sleep(apiErr.RetryAfter)
}
if errors.Is(err, xfeedapi.ErrPaymentRequired) && errors.As(err, &apiErr) && apiErr.PaymentRequired != nil {
	fmt.Printf("x402 challenge: %+v\n", apiErr.PaymentRequired.Decoded)
}
```

Accountless x402 probes can initialize a client with `xfeedapi.WithAllowUnauthenticated(true)` and supply a signed payment via `xfeedapi.WithCallPaymentSignature(sig)`.

## License

[MIT](LICENSE)
