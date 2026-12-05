package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"testing"
)

const testIndexNowKey = "0123456789abcdef0123456789abcdef"

type fakeSubmitAPI struct {
	mu            sync.Mutex
	dailyQuota    int
	bingSites     []string
	bingBatches   [][]string
	indexNowHosts []string
	indexNowCode  int
}

func (f *fakeSubmitAPI) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	switch r.URL.Path {
	case "/webmaster/api.svc/json/GetUserSites":
		w.Write([]byte(`{"d":[{"Url":"` + registeredBingSite + `","IsVerified":true}]}`))
	case "/webmaster/api.svc/json/GetUrlSubmissionQuota":
		fmt.Fprintf(w, `{"d":{"DailyQuota":%d,"MonthlyQuota":100}}`, f.dailyQuota)
	case "/webmaster/api.svc/json/SubmitUrlBatch":
		var body struct {
			SiteURL string   `json:"siteUrl"`
			URLList []string `json:"urlList"`
		}
		json.NewDecoder(r.Body).Decode(&body)
		f.bingSites = append(f.bingSites, body.SiteURL)
		f.bingBatches = append(f.bingBatches, body.URLList)
		w.Write([]byte(`{"d":null}`))
	case "/indexnow":
		var body struct {
			Host string `json:"host"`
		}
		json.NewDecoder(r.Body).Decode(&body)
		f.indexNowHosts = append(f.indexNowHosts, body.Host)
		if f.indexNowCode != 0 {
			w.WriteHeader(f.indexNowCode)
		}
	default:
		w.WriteHeader(http.StatusNotFound)
	}
}

func configureSubmitEngines(t *testing.T) {
	t.Helper()
	isolateConfig(t)
	t.Setenv("SEO_GEO_SITE", "https://example.com/")
	t.Setenv("BING_WEBMASTER_API_KEY", "bing-secret")
	t.Setenv("INDEXNOW_KEY", testIndexNowKey)
}

func TestIndexSubmitReachesBingAndIndexNow(t *testing.T) {
	configureSubmitEngines(t)
	api := &fakeSubmitAPI{dailyQuota: 10}
	r := runCLI(t, api, "index", "submit", "https://example.com/a", "https://www.example.com/b")
	if r.code != exitOK {
		t.Fatalf("%+v", r)
	}
	if len(api.bingBatches) != 1 || len(api.bingBatches[0]) != 2 || api.bingSites[0] != registeredBingSite {
		t.Errorf("bing batches = %v for sites %v", api.bingBatches, api.bingSites)
	}
	if strings.Join(api.indexNowHosts, ",") != "example.com,www.example.com" {
		t.Errorf("indexnow hosts = %v", api.indexNowHosts)
	}
	want := "engine\tresult\turls\tdetail\nbing\tsubmitted\t2\t\nindexnow\tsubmitted\t1\texample.com\nindexnow\tsubmitted\t1\twww.example.com\n"
	if r.stdout != want {
		t.Errorf("stdout =\n%s\nwant\n%s", r.stdout, want)
	}
	if strings.Contains(r.stdout+r.stderr, "bing-secret") {
		t.Error("output carries the Bing key")
	}
}

func TestIndexSubmitSendsNothingToBingBeyondTheDailyQuota(t *testing.T) {
	configureSubmitEngines(t)
	api := &fakeSubmitAPI{dailyQuota: 1}
	r := runCLI(t, api, "index", "submit", "https://example.com/a", "https://example.com/b")
	if r.code != exitFailure {
		t.Fatalf("%+v", r)
	}
	if len(api.bingBatches) != 0 {
		t.Errorf("bing received %v beyond its quota", api.bingBatches)
	}
	if !strings.Contains(r.stdout, "bing\tfailed\t2\t2 URLs exceed the 1 left") {
		t.Errorf("stdout = %s", r.stdout)
	}
	if len(api.indexNowHosts) != 1 {
		t.Errorf("IndexNow should still be notified, got %v", api.indexNowHosts)
	}
}

func TestIndexSubmitReportsIndexNowRefusalVerbatim(t *testing.T) {
	configureSubmitEngines(t)
	t.Setenv("BING_WEBMASTER_API_KEY", "")
	api := &fakeSubmitAPI{indexNowCode: http.StatusForbidden}
	r := runCLI(t, api, "--json", "index", "submit", "https://example.com/a")
	if r.code != exitFailure {
		t.Fatalf("%+v", r)
	}
	var rows []urlSubmission
	if err := json.Unmarshal([]byte(r.stdout), &rows); err != nil {
		t.Fatal(err, r.stdout)
	}
	if len(rows) != 2 || rows[0].Result != submissionNotConfigured || rows[1].Result != submissionFailed || !strings.Contains(rows[1].Detail, "HTTP 403") {
		t.Errorf("rows = %+v", rows)
	}
}

func TestIndexSubmitWithNothingConfiguredFails(t *testing.T) {
	isolateConfig(t)
	r := runCLI(t, nil, "index", "submit", "https://example.com/a")
	if r.code != exitFailure || !strings.Contains(r.stderr, "neither Bing nor IndexNow is configured") {
		t.Errorf("%+v", r)
	}
}

func TestIndexSubmitRejectsARelativeURL(t *testing.T) {
	configureSubmitEngines(t)
	if r := runCLI(t, nil, "index", "submit", "/a"); r.code != exitUsage {
		t.Errorf("%+v", r)
	}
	if r := runCLI(t, nil, "index", "submit"); r.code != exitUsage {
		t.Errorf("no URL: %+v", r)
	}
}

func TestIndexSubmitToBingNeedsASite(t *testing.T) {
	configureSubmitEngines(t)
	t.Setenv("SEO_GEO_SITE", "")
	t.Setenv("INDEXNOW_KEY", "")
	r := runCLI(t, nil, "index", "submit", "https://example.com/a")
	if r.code != exitFailure || !strings.Contains(r.stdout, "no site") {
		t.Errorf("%+v", r)
	}
}
