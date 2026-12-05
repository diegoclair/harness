package pagespeed

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"reflect"
	"strings"
	"testing"

	"github.com/diegoclair/harness/skills/landing-seo-geo/cli/internal/googleapi"
)

const lighthouseFixture = `{
  "loadingExperience": {
    "origin_fallback": false,
    "metrics": {
      "LARGEST_CONTENTFUL_PAINT_MS": {"percentile": 2100, "category": "FAST"},
      "INTERACTION_TO_NEXT_PAINT": {"percentile": 240, "category": "AVERAGE"},
      "CUMULATIVE_LAYOUT_SHIFT_SCORE": {"percentile": 12, "category": "AVERAGE"},
      "FIRST_CONTENTFUL_PAINT_MS": {"percentile": 1500, "category": "FAST"}
    }
  },
  "lighthouseResult": {
    "categories": {
      "performance": {"score": 0.874, "auditRefs": [
        {"id": "unused-javascript"}, {"id": "render-blocking-insight"}, {"id": "uses-long-cache-ttl"},
        {"id": "largest-contentful-paint"}, {"id": "passing-audit"}, {"id": "a1"}, {"id": "a2"}, {"id": "a3"}, {"id": "cls-only"}
      ]},
      "seo": {"score": 1},
      "accessibility": {"score": 0.92},
      "best-practices": {"score": null}
    },
    "audits": {
      "unused-javascript": {"title": "Reduce unused JavaScript", "displayValue": "Est savings of 150 KiB", "score": 0.5, "details": {"overallSavingsMs": 600}},
      "render-blocking-insight": {"title": "Render blocking requests", "displayValue": "Est savings of 900 ms", "score": 0, "metricSavings": {"FCP": 900, "LCP": 850}},
      "uses-long-cache-ttl": {"title": "Use efficient cache lifetimes", "score": 0.5, "details": {}},
      "largest-contentful-paint": {"title": "Largest Contentful Paint", "score": 0.6, "displayValue": "3.1 s"},
      "passing-audit": {"title": "Passing", "score": 1, "details": {"overallSavingsMs": 2000}},
      "a1": {"title": "A1", "score": 0.3, "metricSavings": {"LCP": 300}},
      "a2": {"title": "A2", "score": 0.3, "metricSavings": {"TBT": 200}},
      "a3": {"title": "A3", "score": 0.3, "metricSavings": {"LCP": 100}},
      "cls-only": {"title": "Layout shift culprits", "score": 0, "metricSavings": {"CLS": 0.2}}
    }
  }
}`

func TestMeasureSendsEveryCategoryAndReadsTheReport(t *testing.T) {
	var gotQuery map[string][]string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotQuery = r.URL.Query()
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(lighthouseFixture))
	}))
	t.Cleanup(server.Close)
	client, err := NewClient(redirectedTo(server), "key-123")
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	report, err := client.Measure(context.Background(), "https://example.com/", StrategyDesktop)
	if err != nil {
		t.Fatalf("Measure: %v", err)
	}

	if !reflect.DeepEqual(gotQuery["category"], []string{"performance", "seo", "accessibility", "best-practices"}) {
		t.Errorf("categories = %v", gotQuery["category"])
	}
	if gotQuery["url"][0] != "https://example.com/" || gotQuery["strategy"][0] != "desktop" || gotQuery["key"][0] != "key-123" {
		t.Errorf("query = %v", gotQuery)
	}
	scores := map[string]*int{}
	for _, s := range report.Scores {
		scores[s.Category] = s.Value
	}
	if *scores["performance"] != 87 || *scores["seo"] != 100 || *scores["accessibility"] != 92 || scores["best-practices"] != nil {
		t.Errorf("scores = %+v", report.Scores)
	}
	wantField := &FieldData{Scope: FieldScopeURL, Metrics: []FieldMetric{
		{Name: "LCP", P75: 2100, Unit: "ms", Category: "FAST"},
		{Name: "INP", P75: 240, Unit: "ms", Category: "AVERAGE"},
		{Name: "CLS", P75: 0.12, Unit: "", Category: "AVERAGE"},
	}}
	if !reflect.DeepEqual(report.Field, wantField) {
		t.Errorf("field = %+v", report.Field)
	}
	wantOpportunities := []Opportunity{
		{Title: "Render blocking requests", Display: "Est savings of 900 ms", SavingsMs: 900},
		{Title: "Reduce unused JavaScript", Display: "Est savings of 150 KiB", SavingsMs: 600},
		{Title: "A1", SavingsMs: 300},
		{Title: "A2", SavingsMs: 200},
		{Title: "A3", SavingsMs: 100},
	}
	if !reflect.DeepEqual(report.Opportunities, wantOpportunities) {
		t.Errorf("opportunities = %+v", report.Opportunities)
	}
}

func TestMeasureWithoutKeySendsNoKeyParameter(t *testing.T) {
	var hasKey bool
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hasKey = r.URL.Query().Has("key")
		_, _ = w.Write([]byte(`{}`))
	}))
	t.Cleanup(server.Close)
	client, _ := NewClient(redirectedTo(server), "")

	report, err := client.Measure(context.Background(), "https://example.com/", StrategyMobile)
	if err != nil {
		t.Fatalf("Measure: %v", err)
	}
	if hasKey {
		t.Error("key parameter sent without a key")
	}
	if report.Field != nil || len(report.Opportunities) != 0 {
		t.Errorf("empty response produced %+v", report)
	}
}

func TestFieldDataFallsBackToTheOrigin(t *testing.T) {
	body := runPagespeedResponse{}
	body.OriginLoadingExperience.Metrics = map[string]struct {
		Percentile float64 `json:"percentile"`
		Category   string  `json:"category"`
	}{"LARGEST_CONTENTFUL_PAINT_MS": {Percentile: 3000, Category: "AVERAGE"}}

	field := toFieldData(body)

	if field == nil || field.Scope != FieldScopeOrigin || len(field.Metrics) != 1 {
		t.Fatalf("field = %+v", field)
	}
}

func TestFieldDataMarksTheOriginFallbackPageSpeedAlreadyApplied(t *testing.T) {
	body := runPagespeedResponse{}
	body.LoadingExperience.OriginFallback = true
	body.LoadingExperience.Metrics = map[string]struct {
		Percentile float64 `json:"percentile"`
		Category   string  `json:"category"`
	}{"INTERACTION_TO_NEXT_PAINT": {Percentile: 180, Category: "FAST"}}

	if field := toFieldData(body); field == nil || field.Scope != FieldScopeOrigin {
		t.Fatalf("field = %+v", field)
	}
}

func TestMeasureReturnsTheAPIMessageVerbatim(t *testing.T) {
	const message = "Quota exceeded for quota metric 'Queries' and limit 'Queries per day'."
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusTooManyRequests)
		_, _ = w.Write([]byte(`{"error":{"code":429,"message":"` + message + `","status":"RESOURCE_EXHAUSTED"}}`))
	}))
	t.Cleanup(server.Close)
	client, _ := NewClient(redirectedTo(server), "")

	_, err := client.Measure(context.Background(), "https://example.com/", StrategyMobile)

	var apiErr *googleapi.APIError
	if !errors.As(err, &apiErr) || apiErr.Message != message || apiErr.Status != http.StatusTooManyRequests {
		t.Fatalf("got %v", err)
	}
}

func TestNewClientRequiresAnHTTPClient(t *testing.T) {
	if _, err := NewClient(nil, "key"); err == nil {
		t.Fatal("expected an error for a nil HTTP client")
	}
}

// redirectedTo refuses any request not addressed to the PageSpeed endpoint and serves the rest from server.
func redirectedTo(server *httptest.Server) *http.Client {
	target, _ := url.Parse(server.URL)
	return &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		if r.URL.Host != "www.googleapis.com" || r.URL.Path != "/pagespeedonline/v5/runPagespeed" {
			return nil, fmt.Errorf("unexpected request to %s", r.URL)
		}
		r = r.Clone(r.Context())
		r.URL.Scheme, r.URL.Host, r.Host = target.Scheme, target.Host, ""
		return http.DefaultTransport.RoundTrip(r)
	})}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestTransportFailureNeverPrintsTheKey(t *testing.T) {
	failing := &http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
		return nil, errors.New("connection refused")
	})}
	client, err := NewClient(failing, "secret-key-123")
	if err != nil {
		t.Fatal(err)
	}
	_, err = client.Measure(context.Background(), "https://example.com/", StrategyMobile)
	if err == nil || strings.Contains(err.Error(), "secret-key-123") || !strings.Contains(err.Error(), "connection refused") {
		t.Errorf("err = %v", err)
	}
}

func TestNewClientKeepsTheBaseClientsRedirectRuleAndJar(t *testing.T) {
	jar, _ := cookiejar.New(nil)
	refuse := func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	client, err := NewClient(&http.Client{CheckRedirect: refuse, Jar: jar}, "")
	if err != nil {
		t.Fatal(err)
	}
	if client.httpClient.Jar != jar || client.httpClient.CheckRedirect == nil || client.httpClient.Timeout != requestTimeout {
		t.Errorf("client = %+v", client.httpClient)
	}
}
