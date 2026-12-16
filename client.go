package xfeedapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

const (
	// DefaultBaseURL is the production XFeedAPI gateway origin.
	DefaultBaseURL = "https://api.xfeedapi.com"
	// DefaultTimeout is the default HTTP request timeout.
	DefaultTimeout = 30 * time.Second
	// DefaultUserAgent is sent on every SDK request unless overridden.
	DefaultUserAgent = "xfeedapi-go/0.1.0"
)

// AuthHeaderMode selects which header carries the xf_ API key.
type AuthHeaderMode int

const (
	// AuthBearer sends "Authorization: Bearer <key>" (default).
	AuthBearer AuthHeaderMode = iota
	// AuthAPIKey sends "X-API-Key: <key>".
	AuthAPIKey
)

// Option configures a Client instance.
type Option func(*clientConfig)

type clientConfig struct {
	baseURL              string
	httpClient           *http.Client
	timeout              time.Duration
	userAgent            string
	authMode             AuthHeaderMode
	paymentSignature     string
	allowUnauthenticated bool
	headers              http.Header
}

// WithBaseURL overrides the API gateway base URL.
func WithBaseURL(baseURL string) Option {
	return func(c *clientConfig) {
		c.baseURL = strings.TrimRight(strings.TrimSpace(baseURL), "/")
	}
}

// WithHTTPClient provides a custom *http.Client.
func WithHTTPClient(httpClient *http.Client) Option {
	return func(c *clientConfig) {
		c.httpClient = httpClient
	}
}

// WithTimeout configures the default HTTP timeout when no custom *http.Client is provided.
func WithTimeout(timeout time.Duration) Option {
	return func(c *clientConfig) {
		c.timeout = timeout
	}
}

// WithUserAgent overrides the User-Agent header.
func WithUserAgent(userAgent string) Option {
	return func(c *clientConfig) {
		if trimmed := strings.TrimSpace(userAgent); trimmed != "" {
			c.userAgent = trimmed
		}
	}
}

// WithAuthHeaderMode selects Authorization: Bearer (AuthBearer) or X-API-Key (AuthAPIKey).
func WithAuthHeaderMode(mode AuthHeaderMode) Option {
	return func(c *clientConfig) {
		c.authMode = mode
	}
}

// WithPaymentSignature configures a default x402 PAYMENT-SIGNATURE header.
func WithPaymentSignature(signature string) Option {
	return func(c *clientConfig) {
		c.paymentSignature = strings.TrimSpace(signature)
	}
}

// WithAllowUnauthenticated allows requests without an API key (for x402 HTTP 402 challenges).
func WithAllowUnauthenticated(allow bool) Option {
	return func(c *clientConfig) {
		c.allowUnauthenticated = allow
	}
}

// WithHeader adds a default header to every request.
func WithHeader(key, value string) Option {
	return func(c *clientConfig) {
		if c.headers == nil {
			c.headers = make(http.Header)
		}
		c.headers.Set(key, value)
	}
}

// CallOption customizes a single request.
type CallOption func(*callConfig)

type callConfig struct {
	fresh            bool
	paymentSignature string
	headers          http.Header
}

// WithFresh sets fresh=true to bypass the gateway cache for a live pull.
func WithFresh() CallOption {
	return func(c *callConfig) {
		c.fresh = true
	}
}

// WithCallPaymentSignature sets a per-request x402 PAYMENT-SIGNATURE header.
func WithCallPaymentSignature(signature string) CallOption {
	return func(c *callConfig) {
		c.paymentSignature = strings.TrimSpace(signature)
	}
}

// WithCallHeader adds a header to a single request.
func WithCallHeader(key, value string) CallOption {
	return func(c *callConfig) {
		if c.headers == nil {
			c.headers = make(http.Header)
		}
		c.headers.Set(key, value)
	}
}

// Client is a pure-stdlib synchronous client for XFeedAPI.
type Client struct {
	baseURL              string
	apiKey               string
	authMode             AuthHeaderMode
	paymentSignature     string
	allowUnauthenticated bool
	userAgent            string
	defaultHeaders       http.Header
	httpClient           *http.Client
}

// NewClient constructs a new XFeedAPI Client.
// If apiKey is empty, XFEEDAPI_API_KEY is read from the environment.
func NewClient(apiKey string, opts ...Option) (*Client, error) {
	cfg := clientConfig{
		baseURL:   DefaultBaseURL,
		timeout:   DefaultTimeout,
		userAgent: DefaultUserAgent,
		authMode:  AuthBearer,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}
	if cfg.baseURL == "" {
		return nil, errors.New("xfeedapi: baseURL must not be empty")
	}

	resolvedKey := strings.TrimSpace(apiKey)
	if resolvedKey == "" {
		resolvedKey = strings.TrimSpace(os.Getenv("XFEEDAPI_API_KEY"))
	}
	if resolvedKey == "" && cfg.paymentSignature == "" && !cfg.allowUnauthenticated {
		return nil, fmt.Errorf("%w: missing API key; pass apiKey or set XFEEDAPI_API_KEY (or use WithAllowUnauthenticated for x402)", ErrUnauthorized)
	}

	httpClient := cfg.httpClient
	if httpClient == nil {
		httpClient = &http.Client{Timeout: cfg.timeout}
	}

	return &Client{
		baseURL:              cfg.baseURL,
		apiKey:               resolvedKey,
		authMode:             cfg.authMode,
		paymentSignature:     cfg.paymentSignature,
		allowUnauthenticated: cfg.allowUnauthenticated,
		userAgent:            cfg.userAgent,
		defaultHeaders:       cfg.headers.Clone(),
		httpClient:           httpClient,
	}, nil
}

// BaseURL returns the configured API gateway base URL.
func (c *Client) BaseURL() string {
	return c.baseURL
}

// Do executes a GET request against any XFeedAPI path (e.g. "/twitter/user/info" or "/v1/user/info"),
// decodes the JSON body into target (when target != nil), and returns parsed ResponseMeta headers.
func (c *Client) Do(ctx context.Context, path string, query url.Values, target any, callOpts ...CallOption) (ResponseMeta, error) {
	var cc callConfig
	for _, opt := range callOpts {
		if opt != nil {
			opt(&cc)
		}
	}

	params := url.Values{}
	for k, vals := range query {
		for _, v := range vals {
			if strings.TrimSpace(v) != "" {
				params.Add(k, v)
			}
		}
	}
	if cc.fresh {
		params.Set("fresh", "true")
	}

	cleanPath := "/" + strings.TrimLeft(strings.TrimSpace(path), "/")
	fullURL := c.baseURL + cleanPath
	if encoded := params.Encode(); encoded != "" {
		fullURL += "?" + encoded
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, fullURL, nil)
	if err != nil {
		return ResponseMeta{}, fmt.Errorf("xfeedapi: build request: %w", err)
	}

	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", c.userAgent)
	for k, vals := range c.defaultHeaders {
		for _, v := range vals {
			req.Header.Add(k, v)
		}
	}
	if c.apiKey != "" {
		switch c.authMode {
		case AuthAPIKey:
			req.Header.Set("X-API-Key", c.apiKey)
		default:
			req.Header.Set("Authorization", "Bearer "+c.apiKey)
		}
	}

	sig := cc.paymentSignature
	if sig == "" {
		sig = c.paymentSignature
	}
	if sig != "" {
		req.Header.Set("PAYMENT-SIGNATURE", sig)
	}
	for k, vals := range cc.headers {
		req.Header.Del(k)
		for _, v := range vals {
			req.Header.Add(k, v)
		}
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return ResponseMeta{}, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 32<<20))
	if err != nil {
		return ResponseMeta{}, fmt.Errorf("xfeedapi: read response body: %w", err)
	}

	meta := parseResponseMeta(resp.Header)

	if resp.StatusCode >= 400 {
		return meta, buildAPIError(resp.StatusCode, resp.Header, meta, body)
	}

	if target != nil {
		if err := json.Unmarshal(body, target); err != nil {
			return meta, fmt.Errorf("xfeedapi: decode response JSON: %w", err)
		}
	}
	return meta, nil
}

func parseResponseMeta(h http.Header) ResponseMeta {
	meta := ResponseMeta{
		RequestID:       strings.TrimSpace(h.Get("X-Request-Id")),
		CacheStatus:     strings.TrimSpace(h.Get("X-Cache")),
		X402ChargedUSD:  strings.TrimSpace(h.Get("X-X402-Charged-Usd")),
		X402TxHash:      strings.TrimSpace(h.Get("X-X402-Tx-Hash")),
		PaymentResponse: strings.TrimSpace(h.Get("PAYMENT-RESPONSE")),
	}
	if meta.PaymentResponse == "" {
		meta.PaymentResponse = strings.TrimSpace(h.Get("X-PAYMENT-RESPONSE"))
	}
	if v, ok := parseIntHeader(h.Get("X-Cache-Age")); ok {
		meta.CacheAgeSeconds = v
	}
	if v, ok := parseIntHeader(h.Get("X-Credits-Used")); ok {
		meta.CreditsUsed = v
	}
	if v, ok := parseIntHeader(h.Get("X-Credits-Remaining")); ok {
		meta.CreditsRemaining = v
	}
	if v, ok := parseIntHeader(h.Get("Retry-After")); ok && v >= 0 {
		meta.RetryAfter = time.Duration(v) * time.Second
	}
	if v, ok := parseIntHeader(h.Get("X-RateLimit-Limit")); ok {
		meta.RateLimitLimit = v
	}
	if v, ok := parseIntHeader(h.Get("X-RateLimit-Remaining")); ok {
		meta.RateLimitRemaining = v
	}
	if v, err := strconv.ParseInt(strings.TrimSpace(h.Get("X-RateLimit-Reset")), 10, 64); err == nil {
		meta.RateLimitReset = v
	}
	if strings.EqualFold(strings.TrimSpace(h.Get("X-X402-Settled")), "true") {
		meta.X402Settled = true
	}
	return meta
}

func parseIntHeader(raw string) (int, bool) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return 0, false
	}
	v, err := strconv.Atoi(trimmed)
	if err != nil {
		return 0, false
	}
	return v, true
}

func buildAPIError(statusCode int, h http.Header, meta ResponseMeta, body []byte) error {
	var parsed struct {
		Status string `json:"status"`
		Code   string `json:"code"`
		Msg    string `json:"msg"`
	}
	_ = json.Unmarshal(body, &parsed)

	msg := strings.TrimSpace(parsed.Msg)
	if msg == "" {
		text := strings.TrimSpace(string(body))
		if len(text) > 200 {
			text = text[:200]
		}
		if text != "" {
			msg = text
		} else {
			msg = http.StatusText(statusCode)
		}
	}

	return &APIError{
		StatusCode:       statusCode,
		Code:             strings.TrimSpace(parsed.Code),
		Message:          msg,
		RequestID:        meta.RequestID,
		RetryAfter:       meta.RetryAfter,
		CreditsUsed:      meta.CreditsUsed,
		CreditsRemaining: meta.CreditsRemaining,
		PaymentRequired:  decodePaymentRequiredHeader(h.Get("PAYMENT-REQUIRED")),
		RawBody:          body,
	}
}

func requireNonEmpty(value, field string) (string, error) {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return "", fmt.Errorf("xfeedapi: %s must not be empty", field)
	}
	return trimmed, nil
}

func applyUserIdentity(q url.Values, userName, userID string) error {
	uName := strings.TrimSpace(strings.TrimPrefix(userName, "@"))
	uID := strings.TrimSpace(userID)
	if uName == "" && uID == "" {
		return errors.New("xfeedapi: either UserName or UserID is required")
	}
	if uName != "" {
		q.Set("userName", uName)
	}
	if uID != "" {
		q.Set("userId", uID)
	}
	return nil
}

func applyFresh(opts []CallOption, fresh bool) []CallOption {
	if fresh {
		return append(opts, WithFresh())
	}
	return opts
}

// GetUserInfo fetches public profile metadata by handle (/twitter/user/info).
func (c *Client) GetUserInfo(ctx context.Context, userName string, callOpts ...CallOption) (*UserResponse, error) {
	clean, err := requireNonEmpty(strings.TrimPrefix(userName, "@"), "userName")
	if err != nil {
		return nil, err
	}
	q := url.Values{"userName": {clean}}
	var out UserResponse
	meta, err := c.Do(ctx, "/twitter/user/info", q, &out, callOpts...)
	out.Meta = meta
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// GetUserInfoByID fetches a single public X profile by numeric user ID (/twitter/user/info_by_id).
func (c *Client) GetUserInfoByID(ctx context.Context, userID string, callOpts ...CallOption) (*UserResponse, error) {
	clean, err := requireNonEmpty(userID, "userID")
	if err != nil {
		return nil, err
	}
	q := url.Values{"userId": {clean}}
	var out UserResponse
	meta, err := c.Do(ctx, "/twitter/user/info_by_id", q, &out, callOpts...)
	out.Meta = meta
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// BatchUsersByIDs fetches up to 100 user profiles in a single call (/twitter/user/batch_info_by_ids).
func (c *Client) BatchUsersByIDs(ctx context.Context, userIDs []string, callOpts ...CallOption) (*BatchUsersResponse, error) {
	cleaned := make([]string, 0, len(userIDs))
	for _, id := range userIDs {
		if t := strings.TrimSpace(id); t != "" {
			cleaned = append(cleaned, t)
		}
	}
	if len(cleaned) == 0 {
		return nil, errors.New("xfeedapi: userIDs must contain at least one user ID")
	}
	q := url.Values{"userIds": {strings.Join(cleaned, ",")}}
	var out BatchUsersResponse
	meta, err := c.Do(ctx, "/twitter/user/batch_info_by_ids", q, &out, callOpts...)
	out.Meta = meta
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// GetUserAbout fetches extended account provenance metadata (/twitter/user_about).
func (c *Client) GetUserAbout(ctx context.Context, userName string, callOpts ...CallOption) (*UserAboutResponse, error) {
	clean, err := requireNonEmpty(strings.TrimPrefix(userName, "@"), "userName")
	if err != nil {
		return nil, err
	}
	q := url.Values{"userName": {clean}}
	var out UserAboutResponse
	meta, err := c.Do(ctx, "/twitter/user_about", q, &out, callOpts...)
	out.Meta = meta
	if err != nil {
		return nil, err
	}
	return &out, nil
}

func buildTimelineQuery(opts UserTimelineOptions) (url.Values, error) {
	q := url.Values{}
	if err := applyUserIdentity(q, opts.UserName, opts.UserID); err != nil {
		return nil, err
	}
	if opts.IncludeReplies != nil {
		q.Set("includeReplies", strconv.FormatBool(*opts.IncludeReplies))
	}
	if opts.SinceTime > 0 {
		q.Set("sinceTime", strconv.FormatInt(opts.SinceTime, 10))
	}
	if opts.UntilTime > 0 {
		q.Set("untilTime", strconv.FormatInt(opts.UntilTime, 10))
	}
	if strings.TrimSpace(opts.Cursor) != "" {
		q.Set("cursor", strings.TrimSpace(opts.Cursor))
	}
	return q, nil
}

// GetUserLastTweets returns pinned tweet and recent posts with cursor pagination (/twitter/user/last_tweets).
func (c *Client) GetUserLastTweets(ctx context.Context, opts UserTimelineOptions, callOpts ...CallOption) (*LastTweetsResponse, error) {
	q, err := buildTimelineQuery(opts)
	if err != nil {
		return nil, err
	}
	var out LastTweetsResponse
	meta, err := c.Do(ctx, "/twitter/user/last_tweets", q, &out, applyFresh(callOpts, opts.Fresh)...)
	out.Meta = meta
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// GetUserTimeline returns a flat tweets array for a user timeline (/twitter/user/tweet_timeline).
func (c *Client) GetUserTimeline(ctx context.Context, opts UserTimelineOptions, callOpts ...CallOption) (*TweetsPageResponse, error) {
	return c.getUserTweetPage(ctx, "/twitter/user/tweet_timeline", opts, callOpts...)
}

// GetUserTweets fetches chronological posts excluding replies (/twitter/user/tweets).
func (c *Client) GetUserTweets(ctx context.Context, opts UserTimelineOptions, callOpts ...CallOption) (*TweetsPageResponse, error) {
	return c.getUserTweetPage(ctx, "/twitter/user/tweets", opts, callOpts...)
}

// GetUserTweetsAndReplies fetches posts and replies authored by a user (/twitter/user/tweets_and_replies).
func (c *Client) GetUserTweetsAndReplies(ctx context.Context, opts UserTimelineOptions, callOpts ...CallOption) (*TweetsPageResponse, error) {
	return c.getUserTweetPage(ctx, "/twitter/user/tweets_and_replies", opts, callOpts...)
}

// GetUserMedia fetches posts containing photos, videos, or GIFs (/twitter/user/media).
func (c *Client) GetUserMedia(ctx context.Context, opts UserTimelineOptions, callOpts ...CallOption) (*TweetsPageResponse, error) {
	return c.getUserTweetPage(ctx, "/twitter/user/media", opts, callOpts...)
}

// GetUserHighlights fetches curated highlighted posts (/twitter/user/highlights).
func (c *Client) GetUserHighlights(ctx context.Context, opts UserTimelineOptions, callOpts ...CallOption) (*TweetsPageResponse, error) {
	return c.getUserTweetPage(ctx, "/twitter/user/highlights", opts, callOpts...)
}

func (c *Client) getUserTweetPage(ctx context.Context, path string, opts UserTimelineOptions, callOpts ...CallOption) (*TweetsPageResponse, error) {
	q, err := buildTimelineQuery(opts)
	if err != nil {
		return nil, err
	}
	var out TweetsPageResponse
	meta, err := c.Do(ctx, path, q, &out, applyFresh(callOpts, opts.Fresh)...)
	out.Meta = meta
	if err != nil {
		return nil, err
	}
	return &out, nil
}

func buildFollowersQuery(opts FollowersOptions) (url.Values, error) {
	q := url.Values{}
	if err := applyUserIdentity(q, opts.UserName, opts.UserID); err != nil {
		return nil, err
	}
	if opts.PageSize > 0 {
		q.Set("pageSize", strconv.Itoa(opts.PageSize))
	}
	if strings.TrimSpace(opts.Cursor) != "" {
		q.Set("cursor", strings.TrimSpace(opts.Cursor))
	}
	return q, nil
}

// GetUserFollowers lists accounts following the target user (/twitter/user/followers).
func (c *Client) GetUserFollowers(ctx context.Context, opts FollowersOptions, callOpts ...CallOption) (*FollowersPageResponse, error) {
	q, err := buildFollowersQuery(opts)
	if err != nil {
		return nil, err
	}
	var out FollowersPageResponse
	meta, err := c.Do(ctx, "/twitter/user/followers", q, &out, applyFresh(callOpts, opts.Fresh)...)
	out.Meta = meta
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// GetUserFollowings lists accounts the target user follows (/twitter/user/followings).
func (c *Client) GetUserFollowings(ctx context.Context, opts FollowersOptions, callOpts ...CallOption) (*FollowingsPageResponse, error) {
	q, err := buildFollowersQuery(opts)
	if err != nil {
		return nil, err
	}
	var out FollowingsPageResponse
	meta, err := c.Do(ctx, "/twitter/user/followings", q, &out, applyFresh(callOpts, opts.Fresh)...)
	out.Meta = meta
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// GetVerifiedFollowers lists Blue-verified followers (/twitter/user/verifiedFollowers).
func (c *Client) GetVerifiedFollowers(ctx context.Context, opts FollowersOptions, callOpts ...CallOption) (*FollowersPageResponse, error) {
	q, err := buildFollowersQuery(opts)
	if err != nil {
		return nil, err
	}
	var out FollowersPageResponse
	meta, err := c.Do(ctx, "/twitter/user/verifiedFollowers", q, &out, applyFresh(callOpts, opts.Fresh)...)
	out.Meta = meta
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// GetUserMentions searches recent posts mentioning a handle (/twitter/user/mentions).
func (c *Client) GetUserMentions(ctx context.Context, opts UserTimelineOptions, callOpts ...CallOption) (*TweetsPageResponse, error) {
	clean, err := requireNonEmpty(strings.TrimPrefix(opts.UserName, "@"), "userName")
	if err != nil {
		return nil, err
	}
	q := url.Values{"userName": {clean}}
	if opts.SinceTime > 0 {
		q.Set("sinceTime", strconv.FormatInt(opts.SinceTime, 10))
	}
	if opts.UntilTime > 0 {
		q.Set("untilTime", strconv.FormatInt(opts.UntilTime, 10))
	}
	if strings.TrimSpace(opts.Cursor) != "" {
		q.Set("cursor", strings.TrimSpace(opts.Cursor))
	}
	var out TweetsPageResponse
	meta, err := c.Do(ctx, "/twitter/user/mentions", q, &out, applyFresh(callOpts, opts.Fresh)...)
	out.Meta = meta
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// SearchUsers searches public X accounts by keyword (/twitter/user/search).
func (c *Client) SearchUsers(ctx context.Context, opts SearchUsersOptions, callOpts ...CallOption) (*UsersPageResponse, error) {
	clean, err := requireNonEmpty(opts.Query, "query")
	if err != nil {
		return nil, err
	}
	q := url.Values{"query": {clean}}
	if strings.TrimSpace(opts.Cursor) != "" {
		q.Set("cursor", strings.TrimSpace(opts.Cursor))
	}
	var out UsersPageResponse
	meta, err := c.Do(ctx, "/twitter/user/search", q, &out, applyFresh(callOpts, opts.Fresh)...)
	out.Meta = meta
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// GetTweetsByIDs retrieves up to 50 hydrated tweet objects (/twitter/tweets).
func (c *Client) GetTweetsByIDs(ctx context.Context, tweetIDs []string, callOpts ...CallOption) (*BatchTweetsResponse, error) {
	cleaned := make([]string, 0, len(tweetIDs))
	for _, id := range tweetIDs {
		if t := strings.TrimSpace(id); t != "" {
			cleaned = append(cleaned, t)
		}
	}
	if len(cleaned) == 0 {
		return nil, errors.New("xfeedapi: tweetIDs must contain at least one tweet ID")
	}
	q := url.Values{"tweet_ids": {strings.Join(cleaned, ",")}}
	var out BatchTweetsResponse
	meta, err := c.Do(ctx, "/twitter/tweets", q, &out, callOpts...)
	out.Meta = meta
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// GetTweetDetail retrieves full engagement counts and author metadata for one tweet (/twitter/tweet/detail).
func (c *Client) GetTweetDetail(ctx context.Context, tweetID string, callOpts ...CallOption) (*TweetDetailResponse, error) {
	clean, err := requireNonEmpty(tweetID, "tweetID")
	if err != nil {
		return nil, err
	}
	q := url.Values{"id": {clean}}
	var out TweetDetailResponse
	meta, err := c.Do(ctx, "/twitter/tweet/detail", q, &out, callOpts...)
	out.Meta = meta
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// AdvancedSearch executes full X search syntax queries (/twitter/tweet/advanced_search).
func (c *Client) AdvancedSearch(ctx context.Context, opts SearchOptions, callOpts ...CallOption) (*TweetsPageResponse, error) {
	clean, err := requireNonEmpty(opts.Query, "query")
	if err != nil {
		return nil, err
	}
	q := url.Values{"query": {clean}}
	if strings.TrimSpace(opts.QueryType) != "" {
		q.Set("queryType", strings.TrimSpace(opts.QueryType))
	}
	if opts.SinceTime > 0 {
		q.Set("sinceTime", strconv.FormatInt(opts.SinceTime, 10))
	}
	if opts.UntilTime > 0 {
		q.Set("untilTime", strconv.FormatInt(opts.UntilTime, 10))
	}
	if opts.PageSize > 0 {
		q.Set("pageSize", strconv.Itoa(opts.PageSize))
	}
	if strings.TrimSpace(opts.Cursor) != "" {
		q.Set("cursor", strings.TrimSpace(opts.Cursor))
	}
	var out TweetsPageResponse
	meta, err := c.Do(ctx, "/twitter/tweet/advanced_search", q, &out, applyFresh(callOpts, opts.Fresh)...)
	out.Meta = meta
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// GetTweetReplies fetches direct replies to a focal tweet (/twitter/tweet/replies).
func (c *Client) GetTweetReplies(ctx context.Context, opts RepliesOptions, callOpts ...CallOption) (*TweetsPageResponse, error) {
	clean, err := requireNonEmpty(opts.TweetID, "tweetID")
	if err != nil {
		return nil, err
	}
	q := url.Values{"tweetId": {clean}}
	if strings.TrimSpace(opts.QueryType) != "" {
		q.Set("queryType", strings.TrimSpace(opts.QueryType))
	}
	if opts.SinceTime > 0 {
		q.Set("sinceTime", strconv.FormatInt(opts.SinceTime, 10))
	}
	if opts.UntilTime > 0 {
		q.Set("untilTime", strconv.FormatInt(opts.UntilTime, 10))
	}
	if strings.TrimSpace(opts.Cursor) != "" {
		q.Set("cursor", strings.TrimSpace(opts.Cursor))
	}
	var out TweetsPageResponse
	meta, err := c.Do(ctx, "/twitter/tweet/replies", q, &out, applyFresh(callOpts, opts.Fresh)...)
	out.Meta = meta
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// GetTweetThreadContext fetches the surrounding conversation thread (/twitter/tweet/thread_context).
func (c *Client) GetTweetThreadContext(ctx context.Context, opts ThreadContextOptions, callOpts ...CallOption) (*TweetsPageResponse, error) {
	clean, err := requireNonEmpty(opts.TweetID, "tweetID")
	if err != nil {
		return nil, err
	}
	q := url.Values{"tweetId": {clean}}
	if strings.TrimSpace(opts.RankingMode) != "" {
		q.Set("rankingMode", strings.TrimSpace(opts.RankingMode))
	}
	if strings.TrimSpace(opts.Cursor) != "" {
		q.Set("cursor", strings.TrimSpace(opts.Cursor))
	}
	var out TweetsPageResponse
	meta, err := c.Do(ctx, "/twitter/tweet/thread_context", q, &out, applyFresh(callOpts, opts.Fresh)...)
	out.Meta = meta
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// GetTweetQuotes searches public quote tweets referencing a target tweet ID (/twitter/tweet/quotes).
func (c *Client) GetTweetQuotes(ctx context.Context, opts QuotesOptions, callOpts ...CallOption) (*TweetsPageResponse, error) {
	clean, err := requireNonEmpty(opts.TweetID, "tweetID")
	if err != nil {
		return nil, err
	}
	q := url.Values{"tweetId": {clean}}
	if opts.IncludeReplies != nil {
		q.Set("includeReplies", strconv.FormatBool(*opts.IncludeReplies))
	}
	if opts.SinceTime > 0 {
		q.Set("sinceTime", strconv.FormatInt(opts.SinceTime, 10))
	}
	if opts.UntilTime > 0 {
		q.Set("untilTime", strconv.FormatInt(opts.UntilTime, 10))
	}
	if strings.TrimSpace(opts.Cursor) != "" {
		q.Set("cursor", strings.TrimSpace(opts.Cursor))
	}
	var out TweetsPageResponse
	meta, err := c.Do(ctx, "/twitter/tweet/quotes", q, &out, applyFresh(callOpts, opts.Fresh)...)
	out.Meta = meta
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// GetTweetRetweeters lists accounts that reposted a tweet (/twitter/tweet/retweeters).
func (c *Client) GetTweetRetweeters(ctx context.Context, opts RetweetersOptions, callOpts ...CallOption) (*UsersPageResponse, error) {
	clean, err := requireNonEmpty(opts.TweetID, "tweetID")
	if err != nil {
		return nil, err
	}
	q := url.Values{"tweetId": {clean}}
	if opts.PageSize > 0 {
		q.Set("pageSize", strconv.Itoa(opts.PageSize))
	}
	if strings.TrimSpace(opts.Cursor) != "" {
		q.Set("cursor", strings.TrimSpace(opts.Cursor))
	}
	var out UsersPageResponse
	meta, err := c.Do(ctx, "/twitter/tweet/retweeters", q, &out, applyFresh(callOpts, opts.Fresh)...)
	out.Meta = meta
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// GetListInfo retrieves public X List metadata (/twitter/list/info).
func (c *Client) GetListInfo(ctx context.Context, listID string, callOpts ...CallOption) (*ListInfoResponse, error) {
	clean, err := requireNonEmpty(listID, "listID")
	if err != nil {
		return nil, err
	}
	q := url.Values{"listId": {clean}}
	var out ListInfoResponse
	meta, err := c.Do(ctx, "/twitter/list/info", q, &out, callOpts...)
	out.Meta = meta
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// GetListTweets fetches recent posts from members of an X List (/twitter/list/tweets).
func (c *Client) GetListTweets(ctx context.Context, opts ListTweetsOptions, callOpts ...CallOption) (*TweetsPageResponse, error) {
	clean, err := requireNonEmpty(opts.ListID, "listID")
	if err != nil {
		return nil, err
	}
	q := url.Values{"listId": {clean}}
	if opts.IncludeReplies != nil {
		q.Set("includeReplies", strconv.FormatBool(*opts.IncludeReplies))
	}
	if opts.SinceTime > 0 {
		q.Set("sinceTime", strconv.FormatInt(opts.SinceTime, 10))
	}
	if opts.UntilTime > 0 {
		q.Set("untilTime", strconv.FormatInt(opts.UntilTime, 10))
	}
	if strings.TrimSpace(opts.Cursor) != "" {
		q.Set("cursor", strings.TrimSpace(opts.Cursor))
	}
	var out TweetsPageResponse
	meta, err := c.Do(ctx, "/twitter/list/tweets", q, &out, applyFresh(callOpts, opts.Fresh)...)
	out.Meta = meta
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// GetListMembers lists accounts included in an X List (/twitter/list/members).
func (c *Client) GetListMembers(ctx context.Context, listID, cursor string, callOpts ...CallOption) (*MembersPageResponse, error) {
	clean, err := requireNonEmpty(listID, "listID")
	if err != nil {
		return nil, err
	}
	q := url.Values{"listId": {clean}}
	if strings.TrimSpace(cursor) != "" {
		q.Set("cursor", strings.TrimSpace(cursor))
	}
	var out MembersPageResponse
	meta, err := c.Do(ctx, "/twitter/list/members", q, &out, callOpts...)
	out.Meta = meta
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// GetListSubscribers lists accounts subscribed to an X List (/twitter/list/followers).
func (c *Client) GetListSubscribers(ctx context.Context, listID, cursor string, callOpts ...CallOption) (*FollowersPageResponse, error) {
	clean, err := requireNonEmpty(listID, "listID")
	if err != nil {
		return nil, err
	}
	q := url.Values{"listId": {clean}}
	if strings.TrimSpace(cursor) != "" {
		q.Set("cursor", strings.TrimSpace(cursor))
	}
	var out FollowersPageResponse
	meta, err := c.Do(ctx, "/twitter/list/followers", q, &out, callOpts...)
	out.Meta = meta
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// GetCommunityInfo retrieves public X Community metadata (/twitter/community/info).
func (c *Client) GetCommunityInfo(ctx context.Context, communityID string, callOpts ...CallOption) (*CommunityInfoResponse, error) {
	clean, err := requireNonEmpty(communityID, "communityID")
	if err != nil {
		return nil, err
	}
	q := url.Values{"community_id": {clean}}
	var out CommunityInfoResponse
	meta, err := c.Do(ctx, "/twitter/community/info", q, &out, callOpts...)
	out.Meta = meta
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// GetCommunityTweets fetches recent posts published inside an X Community (/twitter/community/tweets).
func (c *Client) GetCommunityTweets(ctx context.Context, opts CommunityTweetsOptions, callOpts ...CallOption) (*TweetsPageResponse, error) {
	clean, err := requireNonEmpty(opts.CommunityID, "communityID")
	if err != nil {
		return nil, err
	}
	q := url.Values{"community_id": {clean}}
	if opts.SinceTime > 0 {
		q.Set("sinceTime", strconv.FormatInt(opts.SinceTime, 10))
	}
	if opts.UntilTime > 0 {
		q.Set("untilTime", strconv.FormatInt(opts.UntilTime, 10))
	}
	if strings.TrimSpace(opts.Cursor) != "" {
		q.Set("cursor", strings.TrimSpace(opts.Cursor))
	}
	var out TweetsPageResponse
	meta, err := c.Do(ctx, "/twitter/community/tweets", q, &out, applyFresh(callOpts, opts.Fresh)...)
	out.Meta = meta
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// GetCommunityMembers lists public members of an X Community (/twitter/community/members).
func (c *Client) GetCommunityMembers(ctx context.Context, communityID, cursor string, callOpts ...CallOption) (*MembersPageResponse, error) {
	clean, err := requireNonEmpty(communityID, "communityID")
	if err != nil {
		return nil, err
	}
	q := url.Values{"community_id": {clean}}
	if strings.TrimSpace(cursor) != "" {
		q.Set("cursor", strings.TrimSpace(cursor))
	}
	var out MembersPageResponse
	meta, err := c.Do(ctx, "/twitter/community/members", q, &out, callOpts...)
	out.Meta = meta
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// GetTrends fetches current trending topics by tab (trending, news, sports, entertainment) (/twitter/trends).
func (c *Client) GetTrends(ctx context.Context, tab string, callOpts ...CallOption) (*TrendsResponse, error) {
	q := url.Values{}
	if strings.TrimSpace(tab) != "" {
		q.Set("tab", strings.TrimSpace(tab))
	}
	var out TrendsResponse
	meta, err := c.Do(ctx, "/twitter/trends", q, &out, callOpts...)
	out.Meta = meta
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// GetSpaceDetail retrieves audio Space metadata (/twitter/spaces/detail).
func (c *Client) GetSpaceDetail(ctx context.Context, spaceID string, callOpts ...CallOption) (*SpaceDetailResponse, error) {
	clean, err := requireNonEmpty(spaceID, "spaceID")
	if err != nil {
		return nil, err
	}
	q := url.Values{"space_id": {clean}}
	var out SpaceDetailResponse
	meta, err := c.Do(ctx, "/twitter/spaces/detail", q, &out, callOpts...)
	out.Meta = meta
	if err != nil {
		return nil, err
	}
	return &out, nil
}
