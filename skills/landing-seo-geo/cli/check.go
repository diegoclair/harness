package main

import (
	"context"
	"errors"
	"fmt"
)

type checkState string

const (
	checkOK            checkState = "ok"
	checkNotConfigured checkState = "not configured"
	checkFailed        checkState = "failed"
)

type checkResult struct {
	State  checkState `json:"state"`
	Detail string     `json:"detail"`
}

// A check's Detail is printed, so it never carries a secret.
var checks = map[string]func(inv *invocation) checkResult{}

func registerCheck(name string, run func(inv *invocation) checkResult) {
	if _, taken := checks[name]; taken {
		panic("seo-geo: check registered twice: " + name)
	}
	checks[name] = run
}

// siteAccount is the check of an engine whose credentials see a list of sites: one listing call,
// then the configured site found in that list.
type siteAccount[S any] struct {
	notConfiguredHint string
	sitesNoun         string
	foundAs           string
	list              func(ctx context.Context) ([]S, error)
	match             func(sites []S, site string) (string, error)
}

func (a siteAccount[S]) check(inv *invocation, openErr error) checkResult {
	if errors.Is(openErr, errNotConfigured) {
		return checkResult{State: checkNotConfigured, Detail: a.notConfiguredHint}
	}
	if openErr != nil {
		return checkResult{State: checkFailed, Detail: openErr.Error()}
	}
	sites, err := a.list(inv.ctx)
	if err != nil {
		return checkResult{State: checkFailed, Detail: err.Error()}
	}
	detail := fmt.Sprintf("%d %s visible", len(sites), a.sitesNoun)
	if inv.cfg.Site == "" {
		return checkResult{State: checkOK, Detail: detail}
	}
	found, err := a.match(sites, inv.cfg.Site)
	if err != nil {
		return checkResult{State: checkFailed, Detail: fmt.Sprintf("%s; %v", detail, err)}
	}
	return checkResult{State: checkOK, Detail: fmt.Sprintf("%s; %s %s %s", detail, inv.cfg.Site, a.foundAs, found)}
}
