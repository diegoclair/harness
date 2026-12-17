package main

import (
	"context"
	"fmt"
	"math"
	"net/http"
	"os"
	"time"

	"github.com/diegoclair/harness/skills/landing-seo-geo/cli/google"
)

// searchConsoleLagDays skips the newest days, which Search Console publishes late or partial.
const searchConsoleLagDays = 3

type googleEngine struct {
	client *google.Client
}

func openGoogle(cfg Config, hc *http.Client) (googleEngine, error) {
	if cfg.GoogleCredentialsFile == "" {
		return googleEngine{}, errNotConfigured
	}
	serviceAccountJSON, err := os.ReadFile(cfg.GoogleCredentialsFile)
	if err != nil {
		return googleEngine{}, fmt.Errorf("read the service account file: %w", err)
	}
	client, err := google.NewClient(hc, serviceAccountJSON)
	if err != nil {
		return googleEngine{}, err
	}
	return googleEngine{client: client}, nil
}

func init() {
	queryEngines.add("google", func(cfg Config, hc *http.Client) (queryReader, error) { return openGoogle(cfg, hc) })
	sitemapEngines.add("google", func(cfg Config, hc *http.Client) (sitemapSubmitter, error) { return openGoogle(cfg, hc) })
	siteEngines.add("google", func(cfg Config, hc *http.Client) (siteLister, error) { return openGoogle(cfg, hc) })
	registerCheck("google", checkGoogle)
}

func (e googleEngine) ReadQueries(ctx context.Context, req queryRequest) ([]queryRow, error) {
	property, err := e.client.ResolveProperty(ctx, req.Site)
	if err != nil {
		return nil, err
	}
	end := time.Now().AddDate(0, 0, -searchConsoleLagDays)
	found, err := e.client.Queries(ctx, property, google.QueryFilter{
		From:     end.AddDate(0, 0, -req.Days),
		To:       end,
		Page:     req.Page,
		Contains: req.Contains,
		MinWords: req.MinWords,
		Limit:    req.Limit,
	})
	if err != nil {
		return nil, err
	}
	rows := make([]queryRow, 0, len(found))
	for _, f := range found {
		rows = append(rows, queryRow{
			Query:       f.Query,
			Clicks:      int64(math.Round(f.Clicks)),
			Impressions: int64(math.Round(f.Impressions)),
			CTR:         f.CTR,
			Position:    f.Position,
		})
	}
	return rows, nil
}

func (e googleEngine) SubmitSitemap(ctx context.Context, site, sitemapURL string) error {
	property, err := e.client.ResolveProperty(ctx, site)
	if err != nil {
		return err
	}
	return e.client.SubmitSitemap(ctx, property, sitemapURL)
}

func (e googleEngine) ListSites(ctx context.Context) ([]siteRow, error) {
	properties, err := e.client.Properties(ctx)
	if err != nil {
		return nil, err
	}
	rows := make([]siteRow, 0, len(properties))
	for _, p := range properties {
		rows = append(rows, siteRow{Site: p.SiteURL, Access: p.PermissionLevel})
	}
	return rows, nil
}

func checkGoogle(inv *invocation) checkResult {
	engine, err := openGoogle(inv.cfg, inv.http)
	return siteAccount[google.Property]{
		notConfiguredHint: "set GOOGLE_APPLICATION_CREDENTIALS to a service account JSON file and add its e-mail as a user on the Search Console property",
		sitesNoun:         "Search Console properties",
		foundAs:           "is read through",
		list:              func(ctx context.Context) ([]google.Property, error) { return engine.client.Properties(ctx) },
		match:             google.PropertyCovering,
	}.check(inv, err)
}
