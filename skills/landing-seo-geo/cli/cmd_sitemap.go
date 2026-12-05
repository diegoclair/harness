package main

import (
	"context"
)

type sitemapSubmitter interface {
	SubmitSitemap(ctx context.Context, site, sitemapURL string) error
}

var sitemapEngines = newEngineSet[sitemapSubmitter]()

type sitemapSubmission struct {
	Engine  string `json:"engine"`
	Sitemap string `json:"sitemap"`
	Result  string `json:"result"`
}

func init() {
	register(command{
		name:    "sitemap submit",
		usage:   "<sitemap-url> [--engine E]",
		summary: "submit a sitemap to each search engine",
		run:     runSitemapSubmit,
	})
}

func runSitemapSubmit(inv *invocation, args []string) error {
	fs := inv.newFlagSet()
	engine := fs.String("engine", engineAll, "search engine: "+sitemapEngines.choices())
	positional, err := parseArgs(fs, args)
	if err != nil {
		return err
	}
	if len(positional) != 1 {
		return usagef("want exactly one sitemap URL")
	}
	sitemap := positional[0]
	if _, err := parseAbsoluteURL(sitemap); err != nil {
		return err
	}
	site, err := inv.requireSite()
	if err != nil {
		return err
	}
	chosen, err := sitemapEngines.choose(*engine)
	if err != nil {
		return err
	}

	var rows []sitemapSubmission
	runErr := forEachEngine(inv, sitemapEngines, chosen, func(name string, submitter sitemapSubmitter) error {
		if err := submitter.SubmitSitemap(inv.ctx, site, sitemap); err != nil {
			rows = append(rows, sitemapSubmission{Engine: name, Sitemap: sitemap, Result: submissionFailed})
			return err
		}
		rows = append(rows, sitemapSubmission{Engine: name, Sitemap: sitemap, Result: submissionSubmitted})
		return nil
	})
	if err := printRows(inv, rows, []string{"engine", "sitemap", "result"}, func(r sitemapSubmission) []string {
		return []string{r.Engine, r.Sitemap, r.Result}
	}); err != nil {
		return err
	}
	return runErr
}
