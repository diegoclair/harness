package main

import (
	"errors"
	"fmt"

	"github.com/diegoclair/harness/skills/landing-seo-geo/cli/google"
)

func init() {
	register(command{
		name:    "index status",
		usage:   "<url>...",
		summary: "Google index state per URL, and which ones still need \"Request indexing\" in Search Console",
		run:     runIndexStatus,
	})
}

func runIndexStatus(inv *invocation, args []string) error {
	fs := inv.newFlagSet()
	urls, err := parseArgs(fs, args)
	if err != nil {
		return err
	}
	if len(urls) == 0 {
		return usagef("want at least one URL")
	}
	for _, u := range urls {
		if _, err := parseAbsoluteURL(u); err != nil {
			return err
		}
	}
	site, err := inv.requireSite()
	if err != nil {
		return err
	}
	engine, err := openGoogle(inv.cfg, inv.http)
	if errors.Is(err, errNotConfigured) {
		return fmt.Errorf("google %w: set GOOGLE_APPLICATION_CREDENTIALS to a service account JSON file", err)
	}
	if err != nil {
		return err
	}
	property, err := engine.client.ResolveProperty(inv.ctx, site)
	if err != nil {
		return err
	}

	var statuses []google.IndexStatus
	var failures []error
	for _, u := range urls {
		status, err := engine.client.InspectURL(inv.ctx, property, u)
		if err != nil {
			failures = append(failures, fmt.Errorf("%s: %w", u, err))
			continue
		}
		statuses = append(statuses, status)
	}
	header := []string{"url", "next_step", "verdict", "coverage", "last_crawl", "google_canonical"}
	if err := printRows(inv, statuses, header, func(s google.IndexStatus) []string {
		return []string{s.URL, string(s.NextStep), s.Verdict, s.CoverageState, s.LastCrawlTime, s.GoogleCanonical}
	}); err != nil {
		return err
	}
	printManualSteps(inv, statuses)
	return errors.Join(failures...)
}

// Google offers no API to request indexing of an ordinary page, so these steps are a person's.
func printManualSteps(inv *invocation, statuses []google.IndexStatus) {
	for _, s := range statuses {
		switch s.NextStep {
		case google.NextStepRequestIndexing:
			fmt.Fprintf(inv.errOut, "# request indexing by hand: open %s and click \"Request indexing\" (%s)\n", s.InspectionLink, s.URL)
		case google.NextStepFixPage:
			fmt.Fprintf(inv.errOut, "# fix before requesting indexing: %s (%s)\n", s.URL, s.CoverageState)
		}
	}
}
