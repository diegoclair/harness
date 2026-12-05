package main

import (
	"errors"
	"net/http"
	"net/url"
	"strings"

	"github.com/diegoclair/harness/skills/landing-seo-geo/cli/indexnow"
)

func openIndexNow(cfg Config, hc *http.Client) (*indexnow.Client, error) {
	if cfg.IndexNowKey == "" {
		return nil, errNotConfigured
	}
	return indexnow.NewClient(cfg.IndexNowKey, hc)
}

func init() {
	registerCheck("indexnow", checkIndexNow)
}

func checkIndexNow(inv *invocation) checkResult {
	client, err := openIndexNow(inv.cfg, inv.http)
	if errors.Is(err, errNotConfigured) {
		return checkResult{State: checkNotConfigured, Detail: "run `seo-geo setup` to generate a key, then serve its key file at the site root"}
	}
	if err != nil {
		return checkResult{State: checkFailed, Detail: err.Error()}
	}
	site, err := inv.requireSite()
	var siteURL *url.URL
	if err == nil {
		siteURL, err = parseAbsoluteURL(site)
	}
	if err != nil {
		return checkResult{State: checkFailed, Detail: "the key file is looked up on the site: " + err.Error()}
	}
	host := strings.ToLower(siteURL.Host)
	if err := client.CheckKeyFile(inv.ctx, host); err != nil {
		return checkResult{State: checkFailed, Detail: err.Error()}
	}
	return checkResult{State: checkOK, Detail: "key file served at " + indexnow.KeyFileURL(host, inv.cfg.IndexNowKey)}
}
