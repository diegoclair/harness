package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"
)

func wcfDate(t time.Time) string {
	return fmt.Sprintf("/Date(%d-0700)/", t.UnixMilli())
}

func bingQueryStats(t *testing.T) http.Handler {
	recent := time.Now().AddDate(0, 0, -3)
	older := time.Now().AddDate(0, 0, -10)
	stale := time.Now().AddDate(0, 0, -60)
	body := fmt.Sprintf(`{"d":[
		{"Query":"blue shoes","Date":%q,"Clicks":3,"Impressions":30,"AvgImpressionPosition":2},
		{"Query":"blue shoes","Date":%q,"Clicks":1,"Impressions":10,"AvgImpressionPosition":6},
		{"Query":"red shoes","Date":%q,"Clicks":9,"Impressions":90,"AvgImpressionPosition":1},
		{"Query":"Blue Socks","Date":%q,"Clicks":0,"Impressions":50,"AvgImpressionPosition":12},
		{"Query":"blue hat","Date":%q,"Clicks":99,"Impressions":999,"AvgImpressionPosition":1}
	]}`, wcfDate(recent), wcfDate(older), wcfDate(recent), wcfDate(recent), wcfDate(stale))
	return bingAccount(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/webmaster/api.svc/json/GetQueryStats" {
			t.Errorf("path = %s", r.URL.Path)
		}
		w.Write([]byte(body))
	}))
}

func configureBing(t *testing.T) {
	t.Helper()
	isolateConfig(t)
	t.Setenv("SEO_GEO_SITE", "https://example.com/")
	t.Setenv("BING_WEBMASTER_API_KEY", "bing-secret")
}

func TestBingQueriesSumTheWindowAndWeighPositionByImpressions(t *testing.T) {
	configureBing(t)
	r := runCLI(t, bingQueryStats(t), "--json", "queries", "--engine", "bing", "--days", "28", "--contains", "BLUE")
	if r.code != exitOK {
		t.Fatalf("%+v", r)
	}
	var rows []queryRow
	if err := json.Unmarshal([]byte(r.stdout), &rows); err != nil {
		t.Fatal(err, r.stdout)
	}
	want := []queryRow{
		{Engine: "bing", Query: "blue shoes", Clicks: 4, Impressions: 40, CTR: 0.1, Position: 3},
		{Engine: "bing", Query: "Blue Socks", Clicks: 0, Impressions: 50, CTR: 0, Position: 12},
	}
	if len(rows) != len(want) {
		t.Fatalf("rows = %+v", rows)
	}
	for i := range want {
		if rows[i] != want[i] {
			t.Errorf("row %d = %+v, want %+v", i, rows[i], want[i])
		}
	}
}

func TestBingQueriesHonourDaysAndLimit(t *testing.T) {
	configureBing(t)
	r := runCLI(t, bingQueryStats(t), "queries", "--engine", "bing", "--days", "7", "--limit", "1")
	if r.code != exitOK {
		t.Fatalf("%+v", r)
	}
	want := "engine\tquery\tclicks\timpressions\tctr\tposition\nbing\tred shoes\t9\t90\t0.1000\t1.0\n"
	if r.stdout != want {
		t.Errorf("stdout =\n%s\nwant\n%s", r.stdout, want)
	}
}

func TestBingQueriesForAPageAskThePageEndpoint(t *testing.T) {
	configureBing(t)
	var page string
	r := runCLI(t, bingAccount(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/webmaster/api.svc/json/GetPageQueryStats" {
			t.Errorf("path = %s", r.URL.Path)
		}
		page = r.URL.Query().Get("page")
		if page != "https://example.com/a" {
			w.WriteHeader(http.StatusBadRequest)
			w.Write([]byte(`{"ErrorCode":7,"Message":"ERROR!!! InvalidUrl"}`))
			return
		}
		w.Write([]byte(`{"d":[]}`))
	})), "queries", "--engine", "bing", "--page", "https://example.com/a")
	if r.code != exitOK {
		t.Errorf("%+v page=%q", r, page)
	}
}

func TestQueriesNeedASite(t *testing.T) {
	configureBing(t)
	t.Setenv("SEO_GEO_SITE", "")
	if r := runCLI(t, nil, "queries", "--engine", "bing"); r.code != exitUsage {
		t.Errorf("%+v", r)
	}
}

func TestNamedEngineWithoutCredentialsFails(t *testing.T) {
	isolateConfig(t)
	t.Setenv("SEO_GEO_SITE", "https://example.com/")
	r := runCLI(t, nil, "queries", "--engine", "bing")
	if r.code != exitFailure || !strings.Contains(r.stderr, "bing: not configured") {
		t.Errorf("%+v", r)
	}
}

func TestUnknownEngineIsAUsageError(t *testing.T) {
	configureBing(t)
	if r := runCLI(t, nil, "sites", "--engine", "yahoo"); r.code != exitUsage || !strings.Contains(r.stderr, "unknown engine") {
		t.Errorf("%+v", r)
	}
}

func TestBingSitemapFailureIsReportedVerbatim(t *testing.T) {
	configureBing(t)
	r := runCLI(t, bingAccount(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte(`{"ErrorCode":14,"Message":"NotAuthorized"}`))
	})), "sitemap", "submit", "https://example.com/sitemap.xml", "--engine", "bing")
	if r.code != exitFailure {
		t.Fatalf("%+v", r)
	}
	if !strings.Contains(r.stdout, "bing\thttps://example.com/sitemap.xml\tfailed") || !strings.Contains(r.stderr, `{"ErrorCode":14,"Message":"NotAuthorized"}`) {
		t.Errorf("%+v", r)
	}
}

func TestBingSitesShowVerification(t *testing.T) {
	configureBing(t)
	r := runCLI(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"d":[{"Url":"https://example.com/","IsVerified":true},{"Url":"https://b.example/","IsVerified":false}]}`))
	}), "sites", "--engine", "bing")
	want := "engine\tsite\taccess\nbing\thttps://example.com/\tverified\nbing\thttps://b.example/\tunverified\n"
	if r.code != exitOK || r.stdout != want {
		t.Errorf("%+v", r)
	}
}

func TestBingWeekOverlappingTheWindowStartCounts(t *testing.T) {
	configureBing(t)
	r := runCLI(t, bingQueryStats(t), "--json", "queries", "--engine", "bing", "--days", "7", "--contains", "blue shoes")
	var rows []queryRow
	if err := json.Unmarshal([]byte(r.stdout), &rows); err != nil {
		t.Fatal(err, r)
	}
	if len(rows) != 1 || rows[0].Clicks != 4 {
		t.Errorf("rows = %+v, want the week that started 10 days ago counted", rows)
	}
}

func TestBingQueriesKeepLongOnesRankedByImpressions(t *testing.T) {
	configureBing(t)
	r := runCLI(t, bingQueryStats(t), "queries", "--engine", "bing", "--days", "28", "--min-words", "2", "--sort", "impressions", "--limit", "2")
	if r.code != exitOK {
		t.Fatalf("%+v", r)
	}
	want := "engine\tquery\tclicks\timpressions\tctr\tposition\n" +
		"bing\tred shoes\t9\t90\t0.1000\t1.0\n" +
		"bing\tBlue Socks\t0\t50\t0.0000\t12.0\n"
	if r.stdout != want {
		t.Errorf("stdout =\n%s\nwant\n%s", r.stdout, want)
	}
}

func TestQueriesRejectAnUnknownSort(t *testing.T) {
	configureBing(t)
	if r := runCLI(t, nil, "queries", "--engine", "bing", "--sort", "position"); r.code != exitUsage {
		t.Fatalf("%+v", r)
	}
}
