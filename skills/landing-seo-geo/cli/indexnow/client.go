// Package indexnow notifies IndexNow search engines of changed URLs.
package indexnow

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
)

// endpoint is the shared IndexNow endpoint; every participating engine receives what it gets.
const endpoint = "https://api.indexnow.org/indexnow"

// MaxURLsPerPost is the protocol's ceiling per request.
const MaxURLsPerPost = 10000

var keyFormat = regexp.MustCompile(`^[a-zA-Z0-9-]{8,128}$`)

func ValidateKey(key string) error {
	if !keyFormat.MatchString(key) {
		return errors.New("indexnow: a key is 8 to 128 characters of a-z, A-Z, 0-9 and '-'")
	}
	return nil
}

func GenerateKey() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("indexnow: generate key: %w", err)
	}
	return hex.EncodeToString(b), nil
}

// KeyFileURL is the protocol's default place for the key file, at the site root.
func KeyFileURL(host, key string) string {
	return "https://" + host + "/" + key + ".txt"
}

type Client struct {
	key  string
	http *http.Client
}

func NewClient(key string, hc *http.Client) (*Client, error) {
	if err := ValidateKey(key); err != nil {
		return nil, err
	}
	if hc == nil {
		return nil, errors.New("indexnow: HTTP client is required")
	}
	return &Client{key: key, http: hc}, nil
}

type Outcome string

const (
	Submitted Outcome = "submitted"
	// PendingKeyValidation is HTTP 202: the URLs were received and the key file is not checked yet.
	PendingKeyValidation Outcome = "pending key validation"
)

// APIError carries the response verbatim, plus the protocol's documented meaning of the status.
type APIError struct {
	Status  int
	Body    string
	Meaning string
}

func (e *APIError) Error() string {
	msg := fmt.Sprintf("indexnow: HTTP %d", e.Status)
	if e.Meaning != "" {
		msg += " (" + e.Meaning + ")"
	}
	if e.Body != "" {
		msg += ": " + e.Body
	}
	return msg
}

var statusMeaning = map[int]string{
	http.StatusBadRequest:          "invalid format",
	http.StatusForbidden:           "key not valid: key file not found, or the key is not in it",
	http.StatusUnprocessableEntity: "URLs do not belong to the host, or the key does not match the protocol",
	http.StatusTooManyRequests:     "too many requests, potential spam",
}

// Submit sends URLs that all live on host.
func (c *Client) Submit(ctx context.Context, host string, urls []string) (Outcome, error) {
	if len(urls) > MaxURLsPerPost {
		return "", fmt.Errorf("indexnow: %d URLs exceed the %d allowed per request", len(urls), MaxURLsPerPost)
	}
	body, err := json.Marshal(map[string]any{
		"host":        host,
		"key":         c.key,
		"keyLocation": KeyFileURL(host, c.key),
		"urlList":     urls,
	})
	if err != nil {
		return "", fmt.Errorf("indexnow: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return "", fmt.Errorf("indexnow: %w", err)
	}
	req.Header.Set("Content-Type", "application/json; charset=utf-8")
	resp, err := c.http.Do(req)
	if err != nil {
		return "", fmt.Errorf("indexnow: %w", err)
	}
	defer resp.Body.Close()
	switch resp.StatusCode {
	case http.StatusOK:
		return Submitted, nil
	case http.StatusAccepted:
		return PendingKeyValidation, nil
	}
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 64<<10))
	if err != nil {
		return "", fmt.Errorf("indexnow: HTTP %d, and its body could not be read: %w", resp.StatusCode, err)
	}
	return "", &APIError{Status: resp.StatusCode, Body: strings.TrimSpace(string(raw)), Meaning: statusMeaning[resp.StatusCode]}
}

func (c *Client) CheckKeyFile(ctx context.Context, host string) error {
	keyURL := KeyFileURL(host, c.key)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, keyURL, nil)
	if err != nil {
		return fmt.Errorf("indexnow: %w", err)
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("indexnow: key file %s unreachable: %w", keyURL, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("indexnow: key file %s answered HTTP %d", keyURL, resp.StatusCode)
	}
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 4<<10))
	if err != nil {
		return fmt.Errorf("indexnow: read key file %s: %w", keyURL, err)
	}
	if strings.TrimSpace(strings.TrimPrefix(string(raw), "\uFEFF")) != c.key {
		return fmt.Errorf("indexnow: key file %s does not contain the configured key", keyURL)
	}
	return nil
}
