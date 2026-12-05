package main

import (
	"net/http"
	"strings"
	"testing"
)

const pageSpeedResponse = `{
  "loadingExperience": {"metrics": {
    "LARGEST_CONTENTFUL_PAINT_MS": {"percentile": 2300, "category": "FAST"},
    "CUMULATIVE_LAYOUT_SHIFT_SCORE": {"percentile": 57, "category": "SLOW"}
  }},
  "lighthouseResult": {
    "categories": {
      "performance": {"score": 0.71, "auditRefs": [{"id": "unused-javascript"}]},
      "seo": {"score": 1}, "accessibility": {"score": 0.9}, "best-practices": {"score": 0.96}
    },
    "audits": {
      "unused-javascript": {"title": "Reduce unused JavaScript", "displayValue": "Est savings of 120 KiB", "score": 0.4, "details": {"overallSavingsMs": 450}}
    }
  }
}`

func TestSpeedPrintsScoresFieldDataAndOpportunities(t *testing.T) {
	isolateConfig(t)
	t.Setenv("PAGESPEED_API_KEY", "psi-key")
	api := newGoogleAPI(t)
	var gotStrategy, gotKey string
	api.HandleFunc("GET /pagespeedonline/v5/runPagespeed", func(w http.ResponseWriter, r *http.Request) {
		gotStrategy, gotKey = r.URL.Query().Get("strategy"), r.URL.Query().Get("key")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(pageSpeedResponse))
	})

	r := runCLI(t, api, "speed", "https://example.com/", "--strategy", "desktop")

	if r.code != exitOK {
		t.Fatalf("%+v", r)
	}
	if gotStrategy != "desktop" || gotKey != "psi-key" {
		t.Errorf("strategy %q, key %q", gotStrategy, gotKey)
	}
	want := "kind\tname\tvalue\tdetail\n" +
		"score\tperformance\t71\t\n" +
		"score\tseo\t100\t\n" +
		"score\taccessibility\t90\t\n" +
		"score\tbest-practices\t96\t\n" +
		"field\tLCP\t2300ms\tFAST, url data\n" +
		"field\tCLS\t0.57\tSLOW, url data\n" +
		"opportunity\tReduce unused JavaScript\t450ms\tEst savings of 120 KiB\n"
	if r.stdout != want {
		t.Errorf("stdout =\n%s\nwant\n%s", r.stdout, want)
	}
}

func TestSpeedSaysWhenChromeHasNoFieldData(t *testing.T) {
	isolateConfig(t)
	api := newGoogleAPI(t)
	api.HandleFunc("GET /pagespeedonline/v5/runPagespeed", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"lighthouseResult": {"categories": {"performance": {"score": 0.99}}}}`))
	})

	r := runCLI(t, api, "speed", "https://example.com/")

	if r.code != exitOK {
		t.Fatalf("%+v", r)
	}
	stdout := r.stdout
	if !strings.Contains(stdout, "field\tnone\t\tChrome has too little traffic") || !strings.Contains(stdout, "score\tseo\tn/a") {
		t.Errorf("stdout = %s", stdout)
	}
}

func TestSpeedWithoutAKeyExplainsAQuotaRefusal(t *testing.T) {
	isolateConfig(t)
	api := newGoogleAPI(t)
	api.HandleFunc("GET /pagespeedonline/v5/runPagespeed", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusTooManyRequests)
		_, _ = w.Write([]byte(`{"error":{"code":429,"message":"Quota exceeded for quota metric 'Queries' and limit 'Queries per day'."}}`))
	})

	r := runCLI(t, api, "speed", "https://example.com/")

	if r.code != exitFailure {
		t.Fatalf("%+v", r)
	}
	stderr := r.stderr
	if !strings.Contains(stderr, "HTTP 429: Quota exceeded for quota metric 'Queries' and limit 'Queries per day'.") || !strings.Contains(stderr, "no PAGESPEED_API_KEY set") {
		t.Errorf("stderr = %s", stderr)
	}
}

func TestSpeedRejectsAnUnknownStrategy(t *testing.T) {
	isolateConfig(t)

	if r := runCLI(t, nil, "speed", "https://example.com/", "--strategy", "tablet"); r.code != exitUsage {
		t.Fatalf("%+v", r)
	}
}

func TestCheckPageSpeedReportsTheOptionalKey(t *testing.T) {
	if got := checkPageSpeed(&invocation{cfg: Config{}}); got.State != checkNotConfigured {
		t.Errorf("without key: %+v", got)
	}
	if got := checkPageSpeed(&invocation{cfg: Config{PageSpeedAPIKey: "k"}}); got.State != checkOK || strings.Contains(got.Detail, "k ") {
		t.Errorf("with key: %+v", got)
	}
}
