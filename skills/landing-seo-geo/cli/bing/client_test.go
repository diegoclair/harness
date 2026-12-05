package bing

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

type toServer struct{ target *url.URL }

func (t toServer) RoundTrip(r *http.Request) (*http.Response, error) {
	r = r.Clone(r.Context())
	r.URL.Scheme, r.URL.Host = t.target.Scheme, t.target.Host
	return http.DefaultTransport.RoundTrip(r)
}

func newTestClient(t *testing.T, handler http.HandlerFunc) *Client {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	target, _ := url.Parse(srv.URL)
	c, err := NewClient("secret-key", &http.Client{Transport: toServer{target}})
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestNewClientRequiresKeyAndHTTPClient(t *testing.T) {
	if _, err := NewClient("", http.DefaultClient); err == nil {
		t.Error("empty key accepted")
	}
	if _, err := NewClient("k", nil); err == nil {
		t.Error("nil HTTP client accepted")
	}
}

func TestSubmitURLBatchPostsSiteAndURLs(t *testing.T) {
	var gotPath, gotKey, gotMethod string
	var body struct {
		SiteURL string   `json:"siteUrl"`
		URLList []string `json:"urlList"`
	}
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotPath, gotKey, gotMethod = r.URL.Path, r.URL.Query().Get("apikey"), r.Method
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Error(err)
		}
		io.WriteString(w, `{"d":null}`)
	})
	err := c.SubmitURLBatch(context.Background(), "https://example.com/", []string{"https://example.com/a", "https://example.com/b"})
	if err != nil {
		t.Fatal(err)
	}
	if gotMethod != http.MethodPost || gotPath != "/webmaster/api.svc/json/SubmitUrlBatch" || gotKey != "secret-key" {
		t.Errorf("request = %s %s apikey=%q", gotMethod, gotPath, gotKey)
	}
	if body.SiteURL != "https://example.com/" || len(body.URLList) != 2 || body.URLList[1] != "https://example.com/b" {
		t.Errorf("body = %+v", body)
	}
}

func TestSubmitURLBatchRefusesMoreThanABatch(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		t.Error("a request was sent")
	})
	if err := c.SubmitURLBatch(context.Background(), "s", make([]string, MaxURLsPerBatch+1)); err == nil {
		t.Error("oversized batch accepted")
	}
}

func TestAPIErrorCarriesBingsBodyVerbatim(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		io.WriteString(w, `{"ErrorCode":2,"Message":"ERROR!!! Quota exceeded"}`)
	})
	err := c.SubmitFeed(context.Background(), "https://example.com/", "https://example.com/sitemap.xml")
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("err = %v, want *APIError", err)
	}
	if apiErr.Status != 400 || apiErr.Body != `{"ErrorCode":2,"Message":"ERROR!!! Quota exceeded"}` || apiErr.Method != "SubmitFeed" {
		t.Errorf("APIError = %+v", apiErr)
	}
}

func TestTransportErrorNeverShowsTheKey(t *testing.T) {
	c, err := NewClient("secret-key", &http.Client{Transport: failingTransport{}})
	if err != nil {
		t.Fatal(err)
	}
	_, err = c.UserSites(context.Background())
	if err == nil || strings.Contains(err.Error(), "secret-key") {
		t.Errorf("err = %v", err)
	}
}

type failingTransport struct{}

func (failingTransport) RoundTrip(*http.Request) (*http.Response, error) {
	return nil, errors.New("connection refused")
}

func TestQueryStatsReadsWCFDates(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/webmaster/api.svc/json/GetQueryStats" || r.URL.Query().Get("siteUrl") != "https://example.com/" {
			t.Errorf("request = %s", r.URL)
		}
		io.WriteString(w, `{"d":[{"__type":"QueryStats:#Microsoft.Bing.Webmaster.Api","AvgClickPosition":18,"AvgImpressionPosition":17,"Clicks":15,"Date":"/Date(1316156400000-0700)/","Impressions":100,"Query":"query"}]}`)
	})
	stats, err := c.QueryStats(context.Background(), "https://example.com/")
	if err != nil {
		t.Fatal(err)
	}
	want := QueryStat{Query: "query", Date: time.UnixMilli(1316156400000).UTC(), Clicks: 15, Impressions: 100, AvgImpressionPosition: 17}
	if len(stats) != 1 || stats[0] != want {
		t.Errorf("stats = %+v, want %+v", stats, want)
	}
}

func TestQueryStatsRejectsAnUnreadableDate(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, `{"d":[{"Date":"yesterday","Query":"q"}]}`)
	})
	if _, err := c.QueryStats(context.Background(), "s"); err == nil {
		t.Error("unreadable date accepted")
	}
}

// bingPageEndpoint answers like the live API: anything but a plain absolute URL in page is InvalidUrl.
func bingPageEndpoint(t *testing.T) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		page, err := url.Parse(r.URL.Query().Get("page"))
		if err != nil || page.Scheme != "https" || page.Host == "" {
			w.WriteHeader(http.StatusBadRequest)
			io.WriteString(w, `{"ErrorCode":7,"Message":"ERROR!!! InvalidUrl"}`)
			return
		}
		io.WriteString(w, `{"d":[{"Query":"q","Date":"/Date(1790294400000)/","Clicks":1,"Impressions":7,"AvgImpressionPosition":7}]}`)
	}
}

func TestPageQueryStatsSendsThePlainPageURL(t *testing.T) {
	c := newTestClient(t, bingPageEndpoint(t))
	stats, err := c.PageQueryStats(context.Background(), "https://example.com/", "https://example.com/calculadora/")
	if err != nil {
		t.Fatal(err)
	}
	if len(stats) != 1 || stats[0].Query != "q" {
		t.Errorf("stats = %+v", stats)
	}
}

func TestBingPageEndpointFakeRejectsTheQuotedLiteral(t *testing.T) {
	c := newTestClient(t, bingPageEndpoint(t))
	_, err := c.queryStats(context.Background(), "GetPageQueryStats", url.Values{"page": {`"https:\/\/example.com\/a"`}})
	if err == nil || !strings.Contains(err.Error(), "InvalidUrl") {
		t.Errorf("err = %v", err)
	}
}

func TestURLSubmissionQuota(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, `{"d":{"__type":"UrlSubmissionQuota:#Microsoft.Bing.Webmaster.Api","DailyQuota":5,"MonthlyQuota":24}}`)
	})
	q, err := c.URLSubmissionQuota(context.Background(), "s")
	if err != nil {
		t.Fatal(err)
	}
	if q != (Quota{Daily: 5, Monthly: 24}) {
		t.Errorf("quota = %+v", q)
	}
}

func TestUserSites(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, `{"d":[{"__type":"Site:#Microsoft.Bing.Webmaster.Api","AuthenticationCode":"X","IsVerified":true,"Url":"https://example.com/"},{"IsVerified":false,"Url":"https://other.example/"}]}`)
	})
	sites, err := c.UserSites(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(sites) != 2 || sites[0] != (Site{URL: "https://example.com/", Verified: true}) || sites[1].Verified {
		t.Errorf("sites = %+v", sites)
	}
}

func TestSubmitFeedPostsTheSitemap(t *testing.T) {
	var body map[string]string
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/webmaster/api.svc/json/SubmitFeed" {
			t.Errorf("path = %s", r.URL.Path)
		}
		json.NewDecoder(r.Body).Decode(&body)
		io.WriteString(w, `{"d":null}`)
	})
	if err := c.SubmitFeed(context.Background(), "https://example.com/", "https://example.com/sitemap.xml"); err != nil {
		t.Fatal(err)
	}
	if body["siteUrl"] != "https://example.com/" || body["feedUrl"] != "https://example.com/sitemap.xml" {
		t.Errorf("body = %v", body)
	}
}

func TestEmptyBodyWhereAResultIsExpectedIsAnError(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {})
	if q, err := c.URLSubmissionQuota(context.Background(), "s"); err == nil {
		t.Errorf("an empty answer read as quota %+v", q)
	}
}

func TestSiteMatchingReturnsBingsOwnSpelling(t *testing.T) {
	sites := []Site{
		{URL: "https://Example.com/", Verified: true},
		{URL: "https://shop.example.com/store/", Verified: true},
		{URL: "https://pending.example/", Verified: false},
	}
	for site, want := range map[string]string{
		"https://example.com":            "https://Example.com/",
		"HTTPS://EXAMPLE.COM/":           "https://Example.com/",
		"https://shop.example.com/store": "https://shop.example.com/store/",
	} {
		got, err := SiteMatching(sites, site)
		if err != nil || got != want {
			t.Errorf("SiteMatching(%q) = %q, %v; want %q", site, got, err, want)
		}
	}
	if _, err := SiteMatching(sites, "https://pending.example"); err == nil || !strings.Contains(err.Error(), "not verified") {
		t.Errorf("unverified site: %v", err)
	}
	if _, err := SiteMatching(sites, "https://www.example.com/"); err == nil || !strings.Contains(err.Error(), "registered: https://Example.com/") {
		t.Errorf("unknown site: %v", err)
	}
}
