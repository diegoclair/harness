package main

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
)

func serveInspections(api *http.ServeMux, results map[string]map[string]any, gotProperties *[]string) {
	api.HandleFunc("POST /v1/urlInspection/index:inspect", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			InspectionURL string `json:"inspectionUrl"`
			SiteURL       string `json:"siteUrl"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		*gotProperties = append(*gotProperties, body.SiteURL)
		result, ok := results[body.InspectionURL]
		if !ok {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusForbidden)
			_, _ = w.Write([]byte(`{"error":{"code":403,"message":"You do not own this site, or the inspected URL is not part of this property.","status":"PERMISSION_DENIED"}}`))
			return
		}
		writeTestJSON(w, map[string]any{"inspectionResult": result})
	})
}

func TestIndexStatusListsTheURLsThatNeedTheManualClick(t *testing.T) {
	isolateConfig(t)
	t.Setenv("SEO_GEO_SITE", "https://example.com")
	configureGoogleServiceAccount(t)
	api := newGoogleAPI(t)
	serveProperties(api, "sc-domain:example.com")
	var gotProperties []string
	serveInspections(api, map[string]map[string]any{
		"https://example.com/": {
			"inspectionResultLink": "https://search.google.com/search-console/inspect?id=home",
			"indexStatusResult": map[string]any{
				"verdict": "PASS", "coverageState": "Submitted and indexed", "robotsTxtState": "ALLOWED",
				"indexingState": "INDEXING_ALLOWED", "pageFetchState": "SUCCESSFUL",
				"lastCrawlTime": "2026-12-01T10:00:00Z", "googleCanonical": "https://example.com/",
			},
		},
		"https://example.com/new/": {
			"inspectionResultLink": "https://search.google.com/search-console/inspect?id=new",
			"indexStatusResult":    map[string]any{"verdict": "NEUTRAL", "coverageState": "URL is unknown to Google"},
		},
		"https://example.com/draft/": {
			"inspectionResultLink": "https://search.google.com/search-console/inspect?id=draft",
			"indexStatusResult": map[string]any{
				"verdict": "FAIL", "coverageState": "Excluded by 'noindex' tag", "robotsTxtState": "ALLOWED",
				"indexingState": "BLOCKED_BY_META_TAG", "pageFetchState": "SUCCESSFUL",
			},
		},
	}, &gotProperties)

	r := runCLI(t, api, "index", "status", "https://example.com/", "https://example.com/new/", "https://example.com/draft/")

	if r.code != exitOK {
		t.Fatalf("%+v", r)
	}
	stdout, stderr := r.stdout, r.stderr
	want := "url\tnext_step\tverdict\tcoverage\tlast_crawl\tgoogle_canonical\n" +
		"https://example.com/\tindexed\tPASS\tSubmitted and indexed\t2026-12-01T10:00:00Z\thttps://example.com/\n" +
		"https://example.com/new/\trequest-indexing\tNEUTRAL\tURL is unknown to Google\t\t\n" +
		"https://example.com/draft/\tfix-page\tFAIL\tExcluded by 'noindex' tag\t\t\n"
	if stdout != want {
		t.Errorf("stdout =\n%s\nwant\n%s", stdout, want)
	}
	if !strings.Contains(stderr, `open https://search.google.com/search-console/inspect?id=new and click "Request indexing" (https://example.com/new/)`) {
		t.Errorf("manual step missing from stderr: %s", stderr)
	}
	if !strings.Contains(stderr, "fix before requesting indexing: https://example.com/draft/") {
		t.Errorf("fix step missing from stderr: %s", stderr)
	}
	if strings.Contains(stderr, "id=home") {
		t.Errorf("an indexed URL was sent to the manual click: %s", stderr)
	}
	for _, p := range gotProperties {
		if p != "sc-domain:example.com" {
			t.Errorf("inspected under property %q", p)
		}
	}
}

func TestIndexStatusKeepsGoingAfterAURLFailsAndReturnsGooglesMessage(t *testing.T) {
	isolateConfig(t)
	t.Setenv("SEO_GEO_SITE", "https://example.com")
	configureGoogleServiceAccount(t)
	api := newGoogleAPI(t)
	serveProperties(api, "sc-domain:example.com")
	var gotProperties []string
	serveInspections(api, map[string]map[string]any{
		"https://example.com/ok/": {"indexStatusResult": map[string]any{"verdict": "PASS"}},
	}, &gotProperties)

	r := runCLI(t, api, "--json", "index", "status", "https://example.com/elsewhere/", "https://example.com/ok/")

	if r.code != exitFailure {
		t.Fatalf("exit %d, want %d", r.code, exitFailure)
	}
	stdout, stderr := r.stdout, r.stderr
	if !strings.Contains(stderr, "https://example.com/elsewhere/: HTTP 403: You do not own this site, or the inspected URL is not part of this property.") {
		t.Errorf("stderr = %s", stderr)
	}
	var rows []map[string]any
	if err := json.Unmarshal([]byte(stdout), &rows); err != nil || len(rows) != 1 || rows[0]["next_step"] != "indexed" {
		t.Errorf("stdout = %s (%v)", stdout, err)
	}
}

func TestIndexStatusWithoutGoogleCredentialsSaysWhatToSet(t *testing.T) {
	isolateConfig(t)
	t.Setenv("SEO_GEO_SITE", "https://example.com")

	r := runCLI(t, nil, "index", "status", "https://example.com/")

	if r.code != exitFailure || !strings.Contains(r.stderr, "GOOGLE_APPLICATION_CREDENTIALS") {
		t.Fatalf("%+v", r)
	}
}

func TestIndexStatusRejectsARelativeURL(t *testing.T) {
	isolateConfig(t)
	t.Setenv("SEO_GEO_SITE", "https://example.com")

	if r := runCLI(t, nil, "index", "status", "/pricing"); r.code != exitUsage {
		t.Fatalf("%+v", r)
	}
}
