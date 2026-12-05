package main

import (
	"fmt"
	"strconv"

	"github.com/diegoclair/harness/skills/landing-seo-geo/cli/pagespeed"
)

type speedRow struct {
	Kind   string `json:"kind"`
	Name   string `json:"name"`
	Value  string `json:"value"`
	Detail string `json:"detail"`
}

func init() {
	register(command{
		name:    "speed",
		usage:   "<url> [--strategy mobile|desktop]",
		summary: "Lighthouse scores, field Core Web Vitals when Chrome has them, and the top 5 opportunities",
		run:     runSpeed,
	})
	registerCheck("pagespeed", checkPageSpeed)
}

func runSpeed(inv *invocation, args []string) error {
	fs := inv.newFlagSet()
	strategy := fs.String("strategy", string(pagespeed.StrategyMobile), "mobile|desktop")
	positional, err := parseArgs(fs, args)
	if err != nil {
		return err
	}
	if len(positional) != 1 {
		return usagef("want exactly one URL")
	}
	pageURL := positional[0]
	if _, err := parseAbsoluteURL(pageURL); err != nil {
		return err
	}
	chosen := pagespeed.Strategy(*strategy)
	if chosen != pagespeed.StrategyMobile && chosen != pagespeed.StrategyDesktop {
		return usagef("--strategy must be mobile or desktop")
	}
	client, err := pagespeed.NewClient(inv.http, inv.cfg.PageSpeedAPIKey)
	if err != nil {
		return err
	}
	report, err := client.Measure(inv.ctx, pageURL, chosen)
	if err != nil && inv.cfg.PageSpeedAPIKey == "" {
		return fmt.Errorf("%w (no PAGESPEED_API_KEY set: keyless calls share one quota with every other keyless caller)", err)
	}
	if err != nil {
		return err
	}
	return printRows(inv, toSpeedRows(report), []string{"kind", "name", "value", "detail"}, func(r speedRow) []string {
		return []string{r.Kind, r.Name, r.Value, r.Detail}
	})
}

func toSpeedRows(report pagespeed.Report) []speedRow {
	var rows []speedRow
	for _, s := range report.Scores {
		value := "n/a"
		if s.Value != nil {
			value = strconv.Itoa(*s.Value)
		}
		rows = append(rows, speedRow{Kind: "score", Name: s.Category, Value: value})
	}
	if report.Field == nil {
		rows = append(rows, speedRow{Kind: "field", Name: "none", Detail: "Chrome has too little traffic for this URL and its origin"})
	} else {
		for _, m := range report.Field.Metrics {
			rows = append(rows, speedRow{Kind: "field", Name: m.Name, Value: strconv.FormatFloat(m.P75, 'f', -1, 64) + m.Unit, Detail: m.Category + ", " + report.Field.Scope + " data"})
		}
	}
	for _, o := range report.Opportunities {
		rows = append(rows, speedRow{Kind: "opportunity", Name: o.Title, Value: strconv.Itoa(o.SavingsMs) + "ms", Detail: o.Display})
	}
	return rows
}

// checkPageSpeed probes nothing: every PageSpeed call runs a full Lighthouse audit.
func checkPageSpeed(inv *invocation) checkResult {
	if inv.cfg.PageSpeedAPIKey == "" {
		return checkResult{State: checkNotConfigured, Detail: "optional; without PAGESPEED_API_KEY `speed` uses a shared quota that often refuses"}
	}
	return checkResult{State: checkOK, Detail: "API key set (not probed)"}
}
