package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/diegoclair/harness/skills/landing-seo-geo/cli/pagespeed"
)

type speedRow struct {
	Kind     string `json:"kind"`
	Name     string `json:"name"`
	Value    string `json:"value"`
	Detail   string `json:"detail"`
	Category string `json:"category"`
}

const maxOffendersPerAudit = 5

// maxFieldRunes keeps a whole contrast explanation and cuts inline data: URLs.
const maxFieldRunes = 240

func init() {
	register(command{
		name:    "speed",
		usage:   "<url> [--strategy mobile|desktop] [--details]",
		summary: "Lighthouse scores, field Core Web Vitals when Chrome has them, the top 5 opportunities and every failing audit",
		run:     runSpeed,
	})
	registerCheck("pagespeed", checkPageSpeed)
}

func runSpeed(inv *invocation, args []string) error {
	fs := inv.newFlagSet()
	strategy := fs.String("strategy", string(pagespeed.StrategyMobile), "mobile|desktop")
	details := fs.Bool("details", false, "list up to 5 offending elements or resources under each failing audit")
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
	rows := toSpeedRows(report)
	for _, audit := range report.FailingAudits {
		rows = append(rows, speedRow{Kind: "audit", Name: audit.ID, Value: audit.Display, Detail: audit.Title, Category: audit.Category})
		if *details {
			rows = append(rows, toOffenderRows(audit)...)
		}
	}
	return printRows(inv, rows, []string{"kind", "name", "value", "detail", "category"}, func(r speedRow) []string {
		return []string{r.Kind, r.Name, r.Value, r.Detail, r.Category}
	})
}

func toSpeedRows(report pagespeed.Report) []speedRow {
	var rows []speedRow
	for _, s := range report.Scores {
		value := "n/a"
		if s.Value != nil {
			value = strconv.Itoa(*s.Value)
		}
		rows = append(rows, speedRow{Kind: "score", Name: s.Category, Value: value, Category: s.Category})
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

func toOffenderRows(audit pagespeed.FailingAudit) []speedRow {
	offenders := audit.Offenders
	if len(offenders) > maxOffendersPerAudit {
		offenders = offenders[:maxOffendersPerAudit]
	}
	rows := make([]speedRow, 0, len(offenders))
	for _, o := range offenders {
		var savings []string
		if o.WastedMs > 0 {
			savings = append(savings, strconv.Itoa(o.WastedMs)+"ms")
		}
		if o.WastedBytes > 0 {
			savings = append(savings, strconv.Itoa(int(math.Round(float64(o.WastedBytes)/1024)))+"KiB")
		}
		detail := shorten(o.Target)
		if o.Explanation != "" {
			detail += " — " + shorten(o.Explanation)
		}
		rows = append(rows, speedRow{Kind: "offender", Name: audit.ID, Value: strings.Join(savings, ", "), Detail: detail, Category: audit.Category})
	}
	return rows
}

func shorten(text string) string {
	oneLine := strings.Join(strings.Fields(text), " ")
	runes := []rune(oneLine)
	if len(runes) <= maxFieldRunes {
		return oneLine
	}
	return string(runes[:maxFieldRunes-1]) + "…"
}

// checkPageSpeed probes nothing: every PageSpeed call runs a full Lighthouse audit.
func checkPageSpeed(inv *invocation) checkResult {
	if inv.cfg.PageSpeedAPIKey == "" {
		return checkResult{State: checkNotConfigured, Detail: "optional; without PAGESPEED_API_KEY `speed` uses a shared quota that often refuses"}
	}
	return checkResult{State: checkOK, Detail: "API key set (not probed)"}
}
