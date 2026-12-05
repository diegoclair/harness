package main

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

type urlSubmission struct {
	Engine string `json:"engine"`
	Result string `json:"result"`
	URLs   int    `json:"urls"`
	Detail string `json:"detail,omitempty"`
}

func init() {
	register(command{
		name:    "index submit",
		usage:   "<url>...",
		summary: "ask Bing (URL Submission API) and every IndexNow engine to crawl these URLs",
		run:     runIndexSubmit,
	})
}

func runIndexSubmit(inv *invocation, args []string) error {
	urls, err := parseArgs(inv.newFlagSet(), args)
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

	rows := []urlSubmission{submitToBing(inv, urls)}
	rows = append(rows, submitToIndexNow(inv, urls)...)
	if err := printRows(inv, rows, []string{"engine", "result", "urls", "detail"}, func(r urlSubmission) []string {
		return []string{r.Engine, r.Result, strconv.Itoa(r.URLs), r.Detail}
	}); err != nil {
		return err
	}

	attempted, failed := 0, 0
	for _, r := range rows {
		if r.Result != submissionNotConfigured {
			attempted++
		}
		if r.Result == submissionFailed {
			failed++
		}
	}
	if attempted == 0 {
		return errors.New("neither Bing nor IndexNow is configured; run `seo-geo setup`")
	}
	if failed > 0 {
		return fmt.Errorf("%d of %d submissions failed", failed, attempted)
	}
	return nil
}

func submitToBing(inv *invocation, urls []string) urlSubmission {
	row := urlSubmission{Engine: "bing", URLs: len(urls)}
	engine, err := openBing(inv.cfg, inv.http)
	if errors.Is(err, errNotConfigured) {
		row.Result, row.Detail = submissionNotConfigured, "BING_WEBMASTER_API_KEY is not set"
		return row
	}
	if err == nil {
		var site string
		if site, err = inv.requireSite(); err == nil {
			err = engine.SubmitURLs(inv.ctx, site, urls)
		}
	}
	if err != nil {
		row.Result, row.Detail = submissionFailed, err.Error()
		return row
	}
	row.Result = submissionSubmitted
	return row
}

// IndexNow takes one host per request.
func submitToIndexNow(inv *invocation, urls []string) []urlSubmission {
	client, err := openIndexNow(inv.cfg, inv.http)
	if errors.Is(err, errNotConfigured) {
		return []urlSubmission{{Engine: "indexnow", Result: submissionNotConfigured, URLs: len(urls), Detail: "INDEXNOW_KEY is not set"}}
	}
	if err != nil {
		return []urlSubmission{{Engine: "indexnow", Result: submissionFailed, URLs: len(urls), Detail: err.Error()}}
	}

	var hosts []string
	byHost := map[string][]string{}
	for _, raw := range urls {
		u, err := parseAbsoluteURL(raw)
		if err != nil {
			return []urlSubmission{{Engine: "indexnow", Result: submissionFailed, URLs: len(urls), Detail: err.Error()}}
		}
		host := strings.ToLower(u.Host)
		if _, seen := byHost[host]; !seen {
			hosts = append(hosts, host)
		}
		byHost[host] = append(byHost[host], raw)
	}

	rows := make([]urlSubmission, 0, len(hosts))
	for _, host := range hosts {
		row := urlSubmission{Engine: "indexnow", URLs: len(byHost[host]), Detail: host}
		outcome, err := client.Submit(inv.ctx, host, byHost[host])
		if err != nil {
			row.Result, row.Detail = submissionFailed, host+": "+err.Error()
		} else {
			row.Result = string(outcome)
		}
		rows = append(rows, row)
	}
	return rows
}
