// Package bing calls the Bing Webmaster Tools JSON API with a user's API key.
package bing

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/diegoclair/harness/skills/landing-seo-geo/cli/internal/redact"
)

const endpoint = "https://ssl.bing.com/webmaster/api.svc/json/"

// MaxURLsPerBatch is SubmitUrlBatch's documented ceiling per call.
const MaxURLsPerBatch = 500

type Client struct {
	apiKey string
	http   *http.Client
}

func NewClient(apiKey string, hc *http.Client) (*Client, error) {
	if apiKey == "" {
		return nil, errors.New("bing: API key is required")
	}
	if hc == nil {
		return nil, errors.New("bing: HTTP client is required")
	}
	return &Client{apiKey: apiKey, http: hc}, nil
}

// APIError carries Bing's answer verbatim.
type APIError struct {
	Method string
	Status int
	Body   string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("bing %s: HTTP %d: %s", e.Method, e.Status, e.Body)
}

type Quota struct {
	Daily   int
	Monthly int
}

type QueryStat struct {
	Query                 string
	Date                  time.Time
	Clicks                int64
	Impressions           int64
	AvgImpressionPosition float64
}

type Site struct {
	URL      string
	Verified bool
}

func (c *Client) SubmitURLBatch(ctx context.Context, siteURL string, urls []string) error {
	if len(urls) > MaxURLsPerBatch {
		return fmt.Errorf("bing SubmitUrlBatch: %d URLs exceed the %d allowed per batch", len(urls), MaxURLsPerBatch)
	}
	body := map[string]any{"siteUrl": siteURL, "urlList": urls}
	return c.call(ctx, http.MethodPost, "SubmitUrlBatch", nil, body, nil)
}

func (c *Client) URLSubmissionQuota(ctx context.Context, siteURL string) (Quota, error) {
	var out struct {
		D struct {
			DailyQuota   int
			MonthlyQuota int
		} `json:"d"`
	}
	if err := c.call(ctx, http.MethodGet, "GetUrlSubmissionQuota", url.Values{"siteUrl": {siteURL}}, nil, &out); err != nil {
		return Quota{}, err
	}
	return Quota{Daily: out.D.DailyQuota, Monthly: out.D.MonthlyQuota}, nil
}

func (c *Client) QueryStats(ctx context.Context, siteURL string) ([]QueryStat, error) {
	return c.queryStats(ctx, "GetQueryStats", url.Values{"siteUrl": {siteURL}})
}

// PageQueryStats takes the page as a JSON string literal with escaped slashes, as Bing's own sample sends it.
func (c *Client) PageQueryStats(ctx context.Context, siteURL, pageURL string) ([]QueryStat, error) {
	page := `"` + strings.ReplaceAll(pageURL, "/", `\/`) + `"`
	return c.queryStats(ctx, "GetPageQueryStats", url.Values{"siteUrl": {siteURL}, "page": {page}})
}

func (c *Client) queryStats(ctx context.Context, method string, params url.Values) ([]QueryStat, error) {
	var out struct {
		D []struct {
			Query                 string
			Date                  string
			Clicks                int64
			Impressions           int64
			AvgImpressionPosition float64
		} `json:"d"`
	}
	if err := c.call(ctx, http.MethodGet, method, params, nil, &out); err != nil {
		return nil, err
	}
	stats := make([]QueryStat, 0, len(out.D))
	for _, s := range out.D {
		date, err := parseDate(s.Date)
		if err != nil {
			return nil, fmt.Errorf("bing %s: %w", method, err)
		}
		stats = append(stats, QueryStat{
			Query: s.Query, Date: date, Clicks: s.Clicks, Impressions: s.Impressions,
			AvgImpressionPosition: s.AvgImpressionPosition,
		})
	}
	return stats, nil
}

// SubmitFeed is Bing's sitemap submission; it also takes RSS, Atom and text files.
func (c *Client) SubmitFeed(ctx context.Context, siteURL, feedURL string) error {
	body := map[string]any{"siteUrl": siteURL, "feedUrl": feedURL}
	return c.call(ctx, http.MethodPost, "SubmitFeed", nil, body, nil)
}

func (c *Client) UserSites(ctx context.Context) ([]Site, error) {
	var out struct {
		D []struct {
			URL        string `json:"Url"`
			IsVerified bool
		} `json:"d"`
	}
	if err := c.call(ctx, http.MethodGet, "GetUserSites", nil, nil, &out); err != nil {
		return nil, err
	}
	sites := make([]Site, 0, len(out.D))
	for _, s := range out.D {
		sites = append(sites, Site{URL: s.URL, Verified: s.IsVerified})
	}
	return sites, nil
}

func (c *Client) call(ctx context.Context, httpMethod, method string, params url.Values, body, out any) error {
	if params == nil {
		params = url.Values{}
	}
	params.Set("apikey", c.apiKey)

	var payload io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("bing %s: %w", method, err)
		}
		payload = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, httpMethod, endpoint+method+"?"+params.Encode(), payload)
	if err != nil {
		return fmt.Errorf("bing %s: %w", method, redact.RequestURL(err))
	}
	req.Header.Set("Content-Type", "application/json; charset=utf-8")

	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("bing %s: %w", method, redact.RequestURL(err))
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("bing %s: read response: %w", method, err)
	}
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return &APIError{Method: method, Status: resp.StatusCode, Body: strings.TrimSpace(string(raw))}
	}
	if out == nil {
		return nil
	}
	if len(bytes.TrimSpace(raw)) == 0 {
		return fmt.Errorf("bing %s: HTTP %d with an empty body where a result was expected", method, resp.StatusCode)
	}
	if err := json.Unmarshal(raw, out); err != nil {
		return fmt.Errorf("bing %s: unexpected response: %w", method, err)
	}
	return nil
}

var wcfDate = regexp.MustCompile(`^/Date\((-?\d+)([+-]\d{4})?\)/$`)

// parseDate reads WCF's "/Date(<ms since epoch><offset>)/"; the offset does not move the instant.
func parseDate(s string) (time.Time, error) {
	m := wcfDate.FindStringSubmatch(s)
	if m == nil {
		return time.Time{}, fmt.Errorf("unexpected date %q", s)
	}
	ms, err := strconv.ParseInt(m[1], 10, 64)
	if err != nil {
		return time.Time{}, fmt.Errorf("unexpected date %q", s)
	}
	return time.UnixMilli(ms).UTC(), nil
}

func (c *Client) ResolveSite(ctx context.Context, site string) (string, error) {
	sites, err := c.UserSites(ctx)
	if err != nil {
		return "", err
	}
	return SiteMatching(sites, site)
}

// SiteMatching ignores a trailing slash and the case of scheme and host; an unverified site does not match.
func SiteMatching(sites []Site, site string) (string, error) {
	want := comparableSite(site)
	registered := make([]string, 0, len(sites))
	for _, s := range sites {
		registered = append(registered, s.URL)
		if comparableSite(s.URL) != want {
			continue
		}
		if !s.Verified {
			return "", fmt.Errorf("%s is in this Bing account but not verified; verify it in Bing Webmaster Tools", s.URL)
		}
		return s.URL, nil
	}
	listed := "none"
	if len(registered) > 0 {
		listed = strings.Join(registered, ", ")
	}
	return "", fmt.Errorf("no site in this Bing account matches %s (registered: %s); add it in Bing Webmaster Tools", site, listed)
}

func comparableSite(site string) string {
	u, err := url.Parse(site)
	if err != nil || u.Host == "" {
		return strings.TrimSuffix(strings.ToLower(site), "/")
	}
	return strings.ToLower(u.Scheme) + "://" + strings.ToLower(u.Host) + strings.TrimSuffix(u.EscapedPath(), "/")
}
