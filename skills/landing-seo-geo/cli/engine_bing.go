package main

import (
	"context"
	"fmt"
	"net/http"
	"sort"
	"time"

	"github.com/diegoclair/harness/skills/landing-seo-geo/cli/bing"
)

type bingEngine struct {
	client *bing.Client
}

func openBing(cfg Config, hc *http.Client) (bingEngine, error) {
	if cfg.BingAPIKey == "" {
		return bingEngine{}, errNotConfigured
	}
	client, err := bing.NewClient(cfg.BingAPIKey, hc)
	if err != nil {
		return bingEngine{}, err
	}
	return bingEngine{client: client}, nil
}

func init() {
	queryEngines.add("bing", func(cfg Config, hc *http.Client) (queryReader, error) { return openBing(cfg, hc) })
	sitemapEngines.add("bing", func(cfg Config, hc *http.Client) (sitemapSubmitter, error) { return openBing(cfg, hc) })
	siteEngines.add("bing", func(cfg Config, hc *http.Client) (siteLister, error) { return openBing(cfg, hc) })
	registerCheck("bing", checkBing)
}

// Bing reports one row per query per week, each with its own average position.
func (e bingEngine) ReadQueries(ctx context.Context, req queryRequest) ([]queryRow, error) {
	site, err := e.client.ResolveSite(ctx, req.Site)
	if err != nil {
		return nil, err
	}
	var stats []bing.QueryStat
	if req.Page != "" {
		stats, err = e.client.PageQueryStats(ctx, site, req.Page)
	} else {
		stats, err = e.client.QueryStats(ctx, site)
	}
	if err != nil {
		return nil, err
	}

	since := time.Now().AddDate(0, 0, -req.Days)
	const week = 7 * 24 * time.Hour
	type total struct {
		clicks, impressions int64
		weightedPosition    float64
	}
	totals := map[string]*total{}
	for _, s := range stats {
		// A week that overlaps the window counts whole: Bing gives no daily split.
		if !s.Date.Add(week).After(since) {
			continue
		}
		t := totals[s.Query]
		if t == nil {
			t = &total{}
			totals[s.Query] = t
		}
		t.clicks += s.Clicks
		t.impressions += s.Impressions
		t.weightedPosition += s.AvgImpressionPosition * float64(s.Impressions)
	}

	rows := make([]queryRow, 0, len(totals))
	for query, t := range totals {
		row := queryRow{Query: query, Clicks: t.clicks, Impressions: t.impressions}
		if t.impressions > 0 {
			row.CTR = float64(t.clicks) / float64(t.impressions)
			row.Position = t.weightedPosition / float64(t.impressions)
		}
		rows = append(rows, row)
	}
	sort.Slice(rows, func(i, j int) bool { return rows[i].Query < rows[j].Query })
	return rows, nil
}

func (e bingEngine) SubmitSitemap(ctx context.Context, site, sitemapURL string) error {
	registered, err := e.client.ResolveSite(ctx, site)
	if err != nil {
		return err
	}
	return e.client.SubmitFeed(ctx, registered, sitemapURL)
}

func (e bingEngine) ListSites(ctx context.Context) ([]siteRow, error) {
	sites, err := e.client.UserSites(ctx)
	if err != nil {
		return nil, err
	}
	rows := make([]siteRow, 0, len(sites))
	for _, s := range sites {
		access := "unverified"
		if s.Verified {
			access = "verified"
		}
		rows = append(rows, siteRow{Site: s.URL, Access: access})
	}
	return rows, nil
}

func checkBing(inv *invocation) checkResult {
	engine, err := openBing(inv.cfg, inv.http)
	return siteAccount[bing.Site]{
		notConfiguredHint: "set BING_WEBMASTER_API_KEY or run `seo-geo setup --bing-key KEY`",
		sitesNoun:         "sites",
		foundAs:           "is registered as",
		list:              func(ctx context.Context) ([]bing.Site, error) { return engine.client.UserSites(ctx) },
		match:             bing.SiteMatching,
	}.check(inv, err)
}

// A batch over the day's remaining Bing quota is refused whole, never sent in part.
func (e bingEngine) SubmitURLs(ctx context.Context, site string, urls []string) error {
	registered, err := e.client.ResolveSite(ctx, site)
	if err != nil {
		return err
	}
	quota, err := e.client.URLSubmissionQuota(ctx, registered)
	if err != nil {
		return err
	}
	if len(urls) > quota.Daily {
		return fmt.Errorf("%d URLs exceed the %d left in today's Bing quota for %s; nothing sent", len(urls), quota.Daily, registered)
	}
	return e.client.SubmitURLBatch(ctx, registered, urls)
}
