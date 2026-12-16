package xfeedapi

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestNewClientRequiresKeyUnlessX402(t *testing.T) {
	t.Setenv("XFEEDAPI_API_KEY", "")
	if _, err := NewClient(""); !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("expected ErrUnauthorized, got %v", err)
	}
	if _, err := NewClient("", WithAllowUnauthenticated(true)); err != nil {
		t.Fatalf("expected allowUnauthenticated client to succeed, got %v", err)
	}
	if _, err := NewClient("", WithPaymentSignature("sig_123")); err != nil {
		t.Fatalf("expected paymentSignature client to succeed, got %v", err)
	}
}

func TestGetUserInfoAndHeaders(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/twitter/user/info" {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
		if r.URL.Query().Get("userName") != "elonmusk" {
			t.Fatalf("unexpected userName: %s", r.URL.Query().Get("userName"))
		}
		if r.Header.Get("Authorization") != "Bearer xf_test_123" {
			t.Fatalf("unexpected auth header: %s", r.Header.Get("Authorization"))
		}
		w.Header().Set("X-Request-Id", "req_abc")
		w.Header().Set("X-Cache", "HIT")
		w.Header().Set("X-Cache-Age", "42")
		w.Header().Set("X-Credits-Used", "5")
		w.Header().Set("X-Credits-Remaining", "99995")
		_, _ = w.Write([]byte(`{"status":"success","msg":"success","data":{"id":"44196397","userName":"elonmusk","name":"Elon Musk","followers":210500000}}`))
	}))
	defer srv.Close()

	client, err := NewClient("xf_test_123", WithBaseURL(srv.URL))
	if err != nil {
		t.Fatal(err)
	}

	resp, err := client.GetUserInfo(context.Background(), "@elonmusk")
	if err != nil {
		t.Fatal(err)
	}
	if resp.Data.UserName != "elonmusk" || resp.Data.Followers != 210500000 {
		t.Fatalf("unexpected user data: %+v", resp.Data)
	}
	if resp.Meta.CacheStatus != "HIT" || resp.Meta.CreditsUsed != 5 || resp.Meta.CreditsRemaining != 99995 || resp.Meta.RequestID != "req_abc" {
		t.Fatalf("unexpected meta: %+v", resp.Meta)
	}
}

func TestAPIKeyHeaderAndSearchFresh(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-API-Key") != "xf_key_alt" {
			t.Fatalf("expected X-API-Key header, got %q", r.Header.Get("X-API-Key"))
		}
		if r.Header.Get("Authorization") != "" {
			t.Fatalf("did not expect Authorization header")
		}
		if r.URL.Path != "/twitter/tweet/advanced_search" {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
		q := r.URL.Query()
		if q.Get("query") != "from:openai" || q.Get("queryType") != "Latest" || q.Get("fresh") != "true" {
			t.Fatalf("unexpected query: %v", q)
		}
		_, _ = w.Write([]byte(`{"status":"success","msg":"success","has_next_page":true,"has_more":true,"next_cursor":"xfc2.cur","pagination_status":"more","tweets":[{"id":"1","text":"hi"}]}`))
	}))
	defer srv.Close()

	client, err := NewClient("xf_key_alt", WithBaseURL(srv.URL), WithAuthHeaderMode(AuthAPIKey))
	if err != nil {
		t.Fatal(err)
	}
	res, err := client.AdvancedSearch(context.Background(), SearchOptions{
		Query:     "from:openai",
		QueryType: "Latest",
		Fresh:     true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !res.HasNextPage || res.NextCursor != "xfc2.cur" || len(res.Tweets) != 1 {
		t.Fatalf("unexpected search response: %+v", res)
	}
}

func TestErrorHandlingAndX402Challenge(t *testing.T) {
	challengeJSON, _ := json.Marshal(map[string]any{
		"x402Version": 2,
		"network":     "eip155:8453",
		"amount":      "3000",
	})
	challengeHeader := base64.StdEncoding.EncodeToString(challengeJSON)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/twitter/trends":
			if r.Header.Get("PAYMENT-SIGNATURE") == "signed_ok" {
				w.Header().Set("X-X402-Settled", "true")
				w.Header().Set("X-X402-Charged-Usd", "0.0030")
				w.Header().Set("PAYMENT-RESPONSE", "receipt_b64")
				_, _ = w.Write([]byte(`{"status":"success","msg":"success","trends":[{"name":"#Go","rank":1}]}`))
				return
			}
			w.Header().Set("PAYMENT-REQUIRED", challengeHeader)
			w.WriteHeader(http.StatusPaymentRequired)
			_, _ = w.Write([]byte(`{"status":"error","code":"payment_required","msg":"x402 payment required"}`))
		case "/twitter/tweet/replies":
			w.Header().Set("Retry-After", "7")
			w.Header().Set("X-RateLimit-Limit", "20")
			w.WriteHeader(http.StatusTooManyRequests)
			_, _ = w.Write([]byte(`{"status":"error","code":"rate_limit_exceeded","msg":"Rate limit exceeded"}`))
		default:
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"status":"error","code":"unauthorized","msg":"Invalid API key"}`))
		}
	}))
	defer srv.Close()

	x402Client, err := NewClient("", WithBaseURL(srv.URL), WithAllowUnauthenticated(true))
	if err != nil {
		t.Fatal(err)
	}
	_, err = x402Client.GetTrends(context.Background(), "trending")
	if !errors.Is(err, ErrPaymentRequired) {
		t.Fatalf("expected ErrPaymentRequired, got %v", err)
	}
	var apiErr *APIError
	if !errors.As(err, &apiErr) || apiErr.PaymentRequired == nil || apiErr.PaymentRequired.Decoded["network"] != "eip155:8453" {
		t.Fatalf("expected decoded PAYMENT-REQUIRED, got %+v", apiErr)
	}

	settled, err := x402Client.GetTrends(context.Background(), "trending", WithCallPaymentSignature("signed_ok"))
	if err != nil {
		t.Fatal(err)
	}
	if !settled.Meta.X402Settled || settled.Meta.X402ChargedUSD != "0.0030" || len(settled.Trends) != 1 {
		t.Fatalf("unexpected settled response: %+v", settled)
	}

	_, err = x402Client.GetTweetReplies(context.Background(), RepliesOptions{TweetID: "123"})
	if !errors.Is(err, ErrRateLimited) {
		t.Fatalf("expected ErrRateLimited, got %v", err)
	}
	if !errors.As(err, &apiErr) || apiErr.RetryAfter != 7*time.Second {
		t.Fatalf("expected RetryAfter=7s, got %+v", apiErr)
	}
}

func TestBatchAndCollectionEndpoints(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/twitter/tweets":
			if r.URL.Query().Get("tweet_ids") != "1,2" {
				t.Fatalf("unexpected tweet_ids: %s", r.URL.Query().Get("tweet_ids"))
			}
			_, _ = w.Write([]byte(`{"status":"success","msg":"success","tweets":[{"id":"1","text":"a"}],"unavailable":[{"entity":"tweet","id":"2","kind":"tombstone"}]}`))
		case "/twitter/user/followers":
			_, _ = w.Write([]byte(`{"status":"success","msg":"success","followers":[{"id":"9","userName":"alice","name":"Alice"}],"has_more":false,"pagination_status":"exhausted"}`))
		case "/twitter/list/tweets":
			_, _ = w.Write([]byte(`{"status":"success","msg":"success","tweets":[{"id":"55","text":"list post"}],"has_more":false,"pagination_status":"exhausted"}`))
		default:
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
	}))
	defer srv.Close()

	client, err := NewClient("xf_123", WithBaseURL(srv.URL))
	if err != nil {
		t.Fatal(err)
	}
	batch, err := client.GetTweetsByIDs(context.Background(), []string{"1", "2"})
	if err != nil || len(batch.Tweets) != 1 || len(batch.Unavailable) != 1 {
		t.Fatalf("unexpected batch response: %+v, err=%v", batch, err)
	}
	followers, err := client.GetUserFollowers(context.Background(), FollowersOptions{UserName: "elonmusk", PageSize: 50})
	if err != nil || len(followers.Followers) != 1 || followers.PaginationStatus != "exhausted" {
		t.Fatalf("unexpected followers response: %+v, err=%v", followers, err)
	}
	listTweets, err := client.GetListTweets(context.Background(), ListTweetsOptions{ListID: "123456"})
	if err != nil || len(listTweets.Tweets) != 1 {
		t.Fatalf("unexpected list tweets response: %+v, err=%v", listTweets, err)
	}
}
