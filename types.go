package xfeedapi

import "time"

// ResponseMeta captures XFeedAPI gateway headers returned on each HTTP call.
type ResponseMeta struct {
	RequestID          string
	CacheStatus        string
	CacheAgeSeconds    int
	CreditsUsed        int
	CreditsRemaining   int
	RetryAfter         time.Duration
	RateLimitLimit     int
	RateLimitRemaining int
	RateLimitReset     int64
	X402Settled        bool
	X402ChargedUSD     string
	X402TxHash         string
	PaymentResponse    string
}

// PageInfo holds cursor pagination fields returned by paginated XFeedAPI endpoints.
type PageInfo struct {
	PaginationStatus string `json:"pagination_status,omitempty"`
	HasNextPage      bool   `json:"has_next_page,omitempty"`
	HasMore          bool   `json:"has_more,omitempty"`
	NextCursor       string `json:"next_cursor,omitempty"`
}

// BaseEnvelope carries standard status fields and response header metadata.
type BaseEnvelope struct {
	Status string       `json:"status"`
	Msg    string       `json:"msg"`
	Meta   ResponseMeta `json:"-"`
}

// User represents a public X user profile.
type User struct {
	Type            string   `json:"type,omitempty"`
	ID              string   `json:"id"`
	UserName        string   `json:"userName"`
	Name            string   `json:"name"`
	URL             string   `json:"url,omitempty"`
	TwitterURL      string   `json:"twitterUrl,omitempty"`
	Description     string   `json:"description,omitempty"`
	Location        string   `json:"location,omitempty"`
	ProfilePicture  string   `json:"profilePicture,omitempty"`
	CreatedAt       string   `json:"createdAt,omitempty"`
	Followers       int64    `json:"followers,omitempty"`
	Following       int64    `json:"following,omitempty"`
	StatusesCount   int64    `json:"statusesCount,omitempty"`
	FavouritesCount int64    `json:"favouritesCount,omitempty"`
	MediaCount      int64    `json:"mediaCount,omitempty"`
	IsBlueVerified  bool     `json:"isBlueVerified,omitempty"`
	IsProtected     bool     `json:"isProtected,omitempty"`
	PinnedTweetIDs  []string `json:"pinnedTweetIds,omitempty"`
}

// Tweet represents a public X post returned by timeline, search, and batch endpoints.
type Tweet struct {
	Type              string   `json:"type,omitempty"`
	ID                string   `json:"id"`
	URL               string   `json:"url,omitempty"`
	TwitterURL        string   `json:"twitterUrl,omitempty"`
	Text              string   `json:"text"`
	CreatedAt         string   `json:"createdAt,omitempty"`
	Lang              string   `json:"lang,omitempty"`
	Author            *User    `json:"author,omitempty"`
	PostType          string   `json:"postType,omitempty"`
	IsReply           bool     `json:"isReply,omitempty"`
	IsQuote           bool     `json:"isQuote,omitempty"`
	IsRetweet         bool     `json:"isRetweet,omitempty"`
	LikeCount         int64    `json:"likeCount,omitempty"`
	ReplyCount        int64    `json:"replyCount,omitempty"`
	RetweetCount      int64    `json:"retweetCount,omitempty"`
	QuoteCount        int64    `json:"quoteCount,omitempty"`
	BookmarkCount     int64    `json:"bookmarkCount,omitempty"`
	ViewCount         int64    `json:"viewCount,omitempty"`
	Hashtags          []string `json:"hashtags,omitempty"`
	Cashtags          []string `json:"cashtags,omitempty"`
	Mentions          []any    `json:"mentions,omitempty"`
	URLs              []any    `json:"urls,omitempty"`
	Media             []any    `json:"media,omitempty"`
	IsPinned          bool     `json:"isPinned,omitempty"`
	PossiblySensitive bool     `json:"possiblySensitive,omitempty"`
	IsEdited          bool     `json:"isEdited,omitempty"`
	EditTweetIDs      []string `json:"editTweetIds,omitempty"`
	Limited           bool     `json:"limited,omitempty"`
	QuotedTweet       *Tweet   `json:"quoted_tweet,omitempty"`
	RetweetedTweet    *Tweet   `json:"retweeted_tweet,omitempty"`
}

// UnavailableItem marks withheld or tombstone tweets omitted from batch hydration.
type UnavailableItem struct {
	Entity string `json:"entity"`
	ID     string `json:"id,omitempty"`
	Kind   string `json:"kind"`
	Reason string `json:"reason,omitempty"`
}

// UserAbout holds extended account provenance details from /twitter/user_about.
type UserAbout struct {
	UserName           string `json:"userName"`
	AccountBasedIn     string `json:"accountBasedIn,omitempty"`
	LocationAccurate   bool   `json:"locationAccurate,omitempty"`
	UsernameChanges    int    `json:"usernameChanges,omitempty"`
	VerifiedSince      string `json:"verifiedSince,omitempty"`
	IsIdentityVerified bool   `json:"isIdentityVerified,omitempty"`
}

// ListInfo holds metadata for a public X List.
type ListInfo struct {
	ID              string `json:"id"`
	Name            string `json:"name"`
	Description     string `json:"description,omitempty"`
	MemberCount     int64  `json:"memberCount,omitempty"`
	SubscriberCount int64  `json:"subscriberCount,omitempty"`
	IsPrivate       bool   `json:"isPrivate,omitempty"`
}

// CommunityInfo holds metadata for a public X Community.
type CommunityInfo struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	MemberCount int64  `json:"memberCount,omitempty"`
	Rules       []any  `json:"rules,omitempty"`
}

// Trend represents a trending topic returned by /twitter/trends.
type Trend struct {
	Name      string `json:"name"`
	Rank      int    `json:"rank,omitempty"`
	Context   string `json:"context,omitempty"`
	PostCount string `json:"postCount,omitempty"`
}

// SpaceInfo holds metadata for an X audio Space.
type SpaceInfo struct {
	ID               string `json:"id"`
	Title            string `json:"title,omitempty"`
	State            string `json:"state,omitempty"`
	ParticipantCount int64  `json:"participantCount,omitempty"`
	Admins           []User `json:"admins,omitempty"`
	Speakers         []User `json:"speakers,omitempty"`
}

// UserResponse wraps a single User response.
type UserResponse struct {
	BaseEnvelope
	Data User `json:"data"`
}

// BatchUsersResponse wraps /twitter/user/batch_info_by_ids.
type BatchUsersResponse struct {
	BaseEnvelope
	Users []User `json:"users"`
}

// UserAboutResponse wraps /twitter/user_about.
type UserAboutResponse struct {
	BaseEnvelope
	Data UserAbout `json:"data"`
}

// LastTweetsData contains pinned tweet and recent posts for /twitter/user/last_tweets.
type LastTweetsData struct {
	PinTweet *Tweet  `json:"pin_tweet"`
	Tweets   []Tweet `json:"tweets"`
}

// LastTweetsResponse wraps /twitter/user/last_tweets.
type LastTweetsResponse struct {
	BaseEnvelope
	PageInfo
	Data LastTweetsData `json:"data"`
}

// TweetsPageResponse wraps flat paginated tweet endpoints.
type TweetsPageResponse struct {
	BaseEnvelope
	PageInfo
	Tweets []Tweet `json:"tweets"`
}

// BatchTweetsResponse wraps /twitter/tweets.
type BatchTweetsResponse struct {
	BaseEnvelope
	Tweets      []Tweet           `json:"tweets"`
	Unavailable []UnavailableItem `json:"unavailable,omitempty"`
}

// TweetDetailResponse wraps /twitter/tweet/detail.
type TweetDetailResponse struct {
	BaseEnvelope
	Data Tweet `json:"data"`
}

// FollowersPageResponse wraps /twitter/user/followers and /twitter/user/verifiedFollowers and /twitter/list/followers.
type FollowersPageResponse struct {
	BaseEnvelope
	PageInfo
	Followers []User `json:"followers"`
}

// FollowingsPageResponse wraps /twitter/user/followings.
type FollowingsPageResponse struct {
	BaseEnvelope
	PageInfo
	Followings []User `json:"followings"`
}

// UsersPageResponse wraps paginated user list endpoints (user/search, tweet/retweeters).
type UsersPageResponse struct {
	BaseEnvelope
	PageInfo
	Users []User `json:"users"`
}

// MembersPageResponse wraps paginated member endpoints (list/members, community/members).
type MembersPageResponse struct {
	BaseEnvelope
	PageInfo
	Members []User `json:"members"`
}

// ListInfoResponse wraps /twitter/list/info.
type ListInfoResponse struct {
	BaseEnvelope
	Data ListInfo `json:"data"`
}

// CommunityInfoResponse wraps /twitter/community/info.
type CommunityInfoResponse struct {
	BaseEnvelope
	CommunityInfo CommunityInfo `json:"community_info"`
}

// TrendsResponse wraps /twitter/trends.
type TrendsResponse struct {
	BaseEnvelope
	Trends []Trend `json:"trends"`
}

// SpaceDetailResponse wraps /twitter/spaces/detail.
type SpaceDetailResponse struct {
	BaseEnvelope
	Data SpaceInfo `json:"data"`
}

// UserIdentity selects a user by handle (without @) or numeric user ID.
type UserIdentity struct {
	UserName string
	UserID   string
}

// UserTimelineOptions configures timeline queries.
type UserTimelineOptions struct {
	UserName       string
	UserID         string
	IncludeReplies *bool
	SinceTime      int64
	UntilTime      int64
	Cursor         string
	Fresh          bool
}

// FollowersOptions configures follower and following pagination.
type FollowersOptions struct {
	UserName string
	UserID   string
	PageSize int
	Cursor   string
	Fresh    bool
}

// SearchOptions configures /twitter/tweet/advanced_search.
type SearchOptions struct {
	Query     string
	QueryType string // "Latest" or "Top"
	SinceTime int64
	UntilTime int64
	PageSize  int
	Cursor    string
	Fresh     bool
}

// SearchUsersOptions configures /twitter/user/search.
type SearchUsersOptions struct {
	Query  string
	Cursor string
	Fresh  bool
}

// RepliesOptions configures /twitter/tweet/replies.
type RepliesOptions struct {
	TweetID   string
	QueryType string // "Recency", "Relevance", "Latest", or "Likes"
	SinceTime int64
	UntilTime int64
	Cursor    string
	Fresh     bool
}

// ThreadContextOptions configures /twitter/tweet/thread_context.
type ThreadContextOptions struct {
	TweetID     string
	RankingMode string // "Recency", "Relevance", or "Likes"
	Cursor      string
	Fresh       bool
}

// QuotesOptions configures /twitter/tweet/quotes.
type QuotesOptions struct {
	TweetID        string
	IncludeReplies *bool
	SinceTime      int64
	UntilTime      int64
	Cursor         string
	Fresh          bool
}

// RetweetersOptions configures /twitter/tweet/retweeters.
type RetweetersOptions struct {
	TweetID  string
	PageSize int
	Cursor   string
	Fresh    bool
}

// ListTweetsOptions configures /twitter/list/tweets.
type ListTweetsOptions struct {
	ListID         string
	IncludeReplies *bool
	SinceTime      int64
	UntilTime      int64
	Cursor         string
	Fresh          bool
}

// CommunityTweetsOptions configures /twitter/community/tweets.
type CommunityTweetsOptions struct {
	CommunityID string
	SinceTime   int64
	UntilTime   int64
	Cursor      string
	Fresh       bool
}
