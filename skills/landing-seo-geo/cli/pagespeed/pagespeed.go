// Package pagespeed measures a page with PageSpeed Insights v5: Lighthouse lab scores plus the
// Chrome UX Report field data PageSpeed embeds when the page or its origin has enough traffic.
package pagespeed

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/http"
	"net/url"
	"sort"
	"time"

	"github.com/diegoclair/harness/skills/landing-seo-geo/cli/internal/googleapi"
	"github.com/diegoclair/harness/skills/landing-seo-geo/cli/internal/redact"
)

const endpoint = "https://www.googleapis.com/pagespeedonline/v5/runPagespeed"

// requestTimeout covers a full Lighthouse run on Google's side, which often takes tens of seconds.
const requestTimeout = 120 * time.Second

const maxOpportunities = 5

// passingScore is Lighthouse's threshold for an audit shown as passed.
const passingScore = 0.9

type Strategy string

const (
	StrategyMobile  Strategy = "mobile"
	StrategyDesktop Strategy = "desktop"
)

var categories = []string{"performance", "seo", "accessibility", "best-practices"}

// coreWebVitals divides CLS because CrUX reports it multiplied by 100.
var coreWebVitals = []struct {
	name    string
	cruxKey string
	unit    string
	divisor float64
}{
	{name: "LCP", cruxKey: "LARGEST_CONTENTFUL_PAINT_MS", unit: "ms", divisor: 1},
	{name: "INP", cruxKey: "INTERACTION_TO_NEXT_PAINT", unit: "ms", divisor: 1},
	{name: "CLS", cruxKey: "CUMULATIVE_LAYOUT_SHIFT_SCORE", unit: "", divisor: 100},
}

type Client struct {
	apiKey     string
	httpClient *http.Client
}

// Without an API key PageSpeed answers from one quota shared by every keyless caller.
func NewClient(httpClient *http.Client, apiKey string) (*Client, error) {
	if httpClient == nil {
		return nil, errors.New("pagespeed: an HTTP client is required")
	}
	measuring := *httpClient
	measuring.Timeout = requestTimeout
	return &Client{apiKey: apiKey, httpClient: &measuring}, nil
}

type Report struct {
	URL           string         `json:"url"`
	Strategy      Strategy       `json:"strategy"`
	Scores        []Score        `json:"scores"`
	Field         *FieldData     `json:"field"`
	Opportunities []Opportunity  `json:"opportunities"`
	FailingAudits []FailingAudit `json:"failing_audits"`
}

// Score is 0 to 100; Value is nil when Lighthouse could not compute the category.
type Score struct {
	Category string `json:"category"`
	Value    *int   `json:"value"`
}

type FieldData struct {
	Scope   string        `json:"scope"`
	Metrics []FieldMetric `json:"metrics"`
}

const (
	FieldScopeURL    = "url"
	FieldScopeOrigin = "origin"
)

type FieldMetric struct {
	Name     string  `json:"name"`
	P75      float64 `json:"p75"`
	Unit     string  `json:"unit"`
	Category string  `json:"category"`
}

type Opportunity struct {
	Title     string `json:"title"`
	Display   string `json:"display"`
	SavingsMs int    `json:"savings_ms"`
}

// An audit referenced by two categories is one FailingAudit per category.
type FailingAudit struct {
	ID        string     `json:"id"`
	Category  string     `json:"category"`
	Title     string     `json:"title"`
	Display   string     `json:"display"`
	Score     float64    `json:"score"`
	Offenders []Offender `json:"offenders"`
}

// A zero saving on an Offender means Lighthouse reported none.
type Offender struct {
	Target      string `json:"target"`
	Explanation string `json:"explanation"`
	WastedBytes int    `json:"wasted_bytes"`
	WastedMs    int    `json:"wasted_ms"`
}

type cruxExperience struct {
	OriginFallback bool `json:"origin_fallback"`
	Metrics        map[string]struct {
		Percentile float64 `json:"percentile"`
		Category   string  `json:"category"`
	} `json:"metrics"`
}

type lighthouseAudit struct {
	Title            string             `json:"title"`
	DisplayValue     string             `json:"displayValue"`
	Score            *float64           `json:"score"`
	ScoreDisplayMode string             `json:"scoreDisplayMode"`
	MetricSavings    map[string]float64 `json:"metricSavings"`
	Details          struct {
		OverallSavingsMs float64 `json:"overallSavingsMs"`
		// Items is an array for tables and lists but an object for a checklist.
		Items any `json:"items"`
	} `json:"details"`
}

// unjudgedDisplayModes are the modes Lighthouse reports without a pass or fail.
var unjudgedDisplayModes = map[string]bool{"notApplicable": true, "informative": true, "manual": true}

func (a lighthouseAudit) fails() bool {
	return a.Score != nil && *a.Score < passingScore && !unjudgedDisplayModes[a.ScoreDisplayMode]
}

type runPagespeedResponse struct {
	LoadingExperience       cruxExperience `json:"loadingExperience"`
	OriginLoadingExperience cruxExperience `json:"originLoadingExperience"`
	LighthouseResult        struct {
		FinalURL   string `json:"finalUrl"`
		Categories map[string]struct {
			Score     *float64 `json:"score"`
			AuditRefs []struct {
				ID string `json:"id"`
			} `json:"auditRefs"`
		} `json:"categories"`
		Audits map[string]lighthouseAudit `json:"audits"`
	} `json:"lighthouseResult"`
}

func (c *Client) Measure(ctx context.Context, pageURL string, strategy Strategy) (Report, error) {
	query := url.Values{}
	query.Set("url", pageURL)
	query.Set("strategy", string(strategy))
	for _, category := range categories {
		query.Add("category", category)
	}
	if c.apiKey != "" {
		query.Set("key", c.apiKey)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint+"?"+query.Encode(), nil)
	if err != nil {
		return Report{}, fmt.Errorf("pagespeed: %w", redact.RequestURL(err))
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return Report{}, fmt.Errorf("pagespeed: %w", redact.RequestURL(err))
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return Report{}, googleapi.ResponseError(resp)
	}
	var body runPagespeedResponse
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return Report{}, fmt.Errorf("pagespeed: decoding response: %w", err)
	}
	return toReport(pageURL, strategy, body), nil
}

func toReport(pageURL string, strategy Strategy, body runPagespeedResponse) Report {
	report := Report{URL: pageURL, Strategy: strategy, Field: toFieldData(body)}
	for _, category := range categories {
		score := Score{Category: category}
		if value := body.LighthouseResult.Categories[category].Score; value != nil {
			rounded := int(math.Round(*value * 100))
			score.Value = &rounded
		}
		report.Scores = append(report.Scores, score)
	}
	report.Opportunities = rankOpportunities(body)
	report.FailingAudits = toFailingAudits(body)
	return report
}

func toFieldData(body runPagespeedResponse) *FieldData {
	experience, scope := body.LoadingExperience, FieldScopeURL
	if experience.OriginFallback {
		scope = FieldScopeOrigin
	}
	if len(experience.Metrics) == 0 {
		experience, scope = body.OriginLoadingExperience, FieldScopeOrigin
	}
	field := &FieldData{Scope: scope}
	for _, vital := range coreWebVitals {
		metric, ok := experience.Metrics[vital.cruxKey]
		if !ok {
			continue
		}
		field.Metrics = append(field.Metrics, FieldMetric{
			Name:     vital.name,
			P75:      metric.Percentile / vital.divisor,
			Unit:     vital.unit,
			Category: metric.Category,
		})
	}
	if len(field.Metrics) == 0 {
		return nil
	}
	return field
}

func rankOpportunities(body runPagespeedResponse) []Opportunity {
	var opportunities []Opportunity
	for _, ref := range body.LighthouseResult.Categories["performance"].AuditRefs {
		audit, ok := body.LighthouseResult.Audits[ref.ID]
		if !ok || !audit.fails() {
			continue
		}
		savings := estimatedSavingsMs(audit)
		if savings <= 0 {
			continue
		}
		opportunities = append(opportunities, Opportunity{Title: audit.Title, Display: audit.DisplayValue, SavingsMs: savings})
	}
	sort.SliceStable(opportunities, func(i, j int) bool { return opportunities[i].SavingsMs > opportunities[j].SavingsMs })
	if len(opportunities) > maxOpportunities {
		opportunities = opportunities[:maxOpportunities]
	}
	return opportunities
}

// Newer Lighthouse versions report per-metric savings in place of overallSavingsMs; CLS savings have no unit.
func estimatedSavingsMs(audit lighthouseAudit) int {
	savings := audit.Details.OverallSavingsMs
	for metric, value := range audit.MetricSavings {
		if metric != "CLS" && value > savings {
			savings = value
		}
	}
	return int(math.Round(savings))
}

func toFailingAudits(body runPagespeedResponse) []FailingAudit {
	var failing []FailingAudit
	for _, category := range categories {
		var inCategory []FailingAudit
		for _, ref := range body.LighthouseResult.Categories[category].AuditRefs {
			audit, ok := body.LighthouseResult.Audits[ref.ID]
			if !ok || !audit.fails() {
				continue
			}
			inCategory = append(inCategory, FailingAudit{
				ID:        ref.ID,
				Category:  category,
				Title:     audit.Title,
				Display:   audit.DisplayValue,
				Score:     *audit.Score,
				Offenders: audit.offenders(),
			})
		}
		sort.SliceStable(inCategory, func(i, j int) bool { return inCategory[i].Score < inCategory[j].Score })
		failing = append(failing, inCategory...)
	}
	return failing
}

// Insights nest their tables inside a list, one level deep.
func (a lighthouseAudit) offenders() []Offender {
	items, _ := a.Details.Items.([]any)
	var offenders []Offender
	for _, item := range items {
		row, _ := item.(map[string]any)
		rows := []any{row}
		if nested, isTable := row["items"].([]any); isTable && row["type"] == "table" {
			rows = nested
		}
		for _, r := range rows {
			if offender, ok := toOffender(r); ok {
				offenders = append(offenders, offender)
			}
		}
	}
	return offenders
}

func toOffender(item any) (Offender, bool) {
	row, _ := item.(map[string]any)
	node, _ := row["node"].(map[string]any)
	source, _ := row["source"].(map[string]any)
	target := firstString(row["url"], source["url"], node["selector"])
	if target == "" {
		return Offender{}, false
	}
	explanation, _ := node["explanation"].(string)
	wastedBytes, _ := row["wastedBytes"].(float64)
	wastedMs, _ := row["wastedMs"].(float64)
	return Offender{
		Target:      target,
		Explanation: explanation,
		WastedBytes: int(math.Round(wastedBytes)),
		WastedMs:    int(math.Round(wastedMs)),
	}, true
}

func firstString(values ...any) string {
	for _, v := range values {
		if s, ok := v.(string); ok && s != "" {
			return s
		}
	}
	return ""
}
