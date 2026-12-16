package xfeedapi

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"
)

var (
	// ErrUnauthorized indicates missing or invalid API credentials (HTTP 401).
	ErrUnauthorized = errors.New("xfeedapi: unauthorized")
	// ErrPaymentRequired indicates insufficient credits or an x402 payment challenge (HTTP 402).
	ErrPaymentRequired = errors.New("xfeedapi: payment required")
	// ErrForbidden indicates account or trial access restriction (HTTP 403).
	ErrForbidden = errors.New("xfeedapi: forbidden")
	// ErrNotFound indicates an unknown endpoint or resource (HTTP 404).
	ErrNotFound = errors.New("xfeedapi: not found")
	// ErrRateLimited indicates QPS or concurrency limits were exceeded (HTTP 429).
	ErrRateLimited = errors.New("xfeedapi: rate limited")
	// ErrServiceUnavailable indicates temporary upstream unavailability (HTTP 503).
	ErrServiceUnavailable = errors.New("xfeedapi: service unavailable")
)

// PaymentRequiredInfo holds decoded x402 PAYMENT-REQUIRED header metadata.
type PaymentRequiredInfo struct {
	Raw     string         `json:"-"`
	Decoded map[string]any `json:"decoded,omitempty"`
}

// APIError represents an error returned by the XFeedAPI gateway.
type APIError struct {
	StatusCode       int
	Code             string
	Message          string
	RequestID        string
	RetryAfter       time.Duration
	CreditsUsed      int
	CreditsRemaining int
	PaymentRequired  *PaymentRequiredInfo
	RawBody          []byte
}

func (e *APIError) Error() string {
	if e.Code != "" {
		return fmt.Sprintf("xfeedapi: HTTP %d (%s): %s", e.StatusCode, e.Code, e.Message)
	}
	return fmt.Sprintf("xfeedapi: HTTP %d: %s", e.StatusCode, e.Message)
}

// Unwrap maps HTTP status codes to sentinel errors for errors.Is checks.
func (e *APIError) Unwrap() error {
	switch e.StatusCode {
	case http.StatusUnauthorized:
		return ErrUnauthorized
	case http.StatusPaymentRequired:
		return ErrPaymentRequired
	case http.StatusForbidden:
		return ErrForbidden
	case http.StatusNotFound:
		return ErrNotFound
	case http.StatusTooManyRequests:
		return ErrRateLimited
	case http.StatusServiceUnavailable:
		return ErrServiceUnavailable
	default:
		return nil
	}
}

func decodePaymentRequiredHeader(raw string) *PaymentRequiredInfo {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return nil
	}
	info := &PaymentRequiredInfo{Raw: trimmed}
	decoded, err := base64.StdEncoding.DecodeString(trimmed)
	if err != nil {
		decoded, err = base64.RawStdEncoding.DecodeString(trimmed)
	}
	if err == nil {
		var payload map[string]any
		if jsonErr := json.Unmarshal(decoded, &payload); jsonErr == nil {
			info.Decoded = payload
		}
	}
	return info
}
