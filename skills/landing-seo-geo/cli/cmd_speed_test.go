package main

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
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

func TestSpeedPrintsScoresFieldDataOpportunitiesAndFailingAudits(t *testing.T) {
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
	want := "kind\tname\tvalue\tdetail\tcategory\n" +
		"score\tperformance\t71\t\tperformance\n" +
		"score\tseo\t100\t\tseo\n" +
		"score\taccessibility\t90\t\taccessibility\n" +
		"score\tbest-practices\t96\t\tbest-practices\n" +
		"field\tLCP\t2300ms\tFAST, url data\t\n" +
		"field\tCLS\t0.57\tSLOW, url data\t\n" +
		"opportunity\tReduce unused JavaScript\t450ms\tEst savings of 120 KiB\t\n" +
		"audit\tunused-javascript\tEst savings of 120 KiB\tReduce unused JavaScript\tperformance\n"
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

func serveHomeFixture(t *testing.T) *http.ServeMux {
	t.Helper()
	fixture, err := os.ReadFile(filepath.Join("pagespeed", "testdata", "psi-home-mobile.json"))
	if err != nil {
		t.Fatal(err)
	}
	api := newGoogleAPI(t)
	api.HandleFunc("GET /pagespeedonline/v5/runPagespeed", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(fixture)
	})
	return api
}

func linesOfKind(stdout string, kinds ...string) []string {
	var lines []string
	for _, line := range strings.Split(strings.TrimSuffix(stdout, "\n"), "\n") {
		for _, kind := range kinds {
			if strings.HasPrefix(line, kind+"\t") {
				lines = append(lines, line)
			}
		}
	}
	return lines
}

func TestSpeedListsEveryFailingAuditOfARealPage(t *testing.T) {
	isolateConfig(t)

	r := runCLI(t, serveHomeFixture(t), "speed", "https://example.com/")

	if r.code != exitOK {
		t.Fatalf("%+v", r)
	}
	want := []string{
		"audit\tforced-reflow-insight\t\tForced reflow\tperformance",
		"audit\tnetwork-dependency-tree-insight\t\tNetwork dependency tree\tperformance",
		"audit\trender-blocking-insight\tEst savings of 480\u00a0ms\tRender-blocking requests\tperformance",
		"audit\tcache-insight\tEst savings of 4\u00a0KiB\tUse efficient cache lifetimes\tperformance",
		"audit\timage-delivery-insight\tEst savings of 529\u00a0KiB\tImprove image delivery\tperformance",
		"audit\tlegacy-javascript-insight\tEst savings of 22\u00a0KiB\tLegacy JavaScript\tperformance",
		"audit\tunused-css-rules\tEst savings of 11\u00a0KiB\tReduce unused CSS\tperformance",
		"audit\tunsized-images\t\tImage elements do not have explicit `width` and `height`\tperformance",
		"audit\tspeed-index\t5.5\u00a0s\tSpeed Index\tperformance",
		"audit\tinteractive\t4.1\u00a0s\tTime to Interactive\tperformance",
		"audit\taria-prohibited-attr\t\tElements use prohibited ARIA attributes\taccessibility",
		"audit\tcolor-contrast\t\tBackground and foreground colors do not have a sufficient contrast ratio.\taccessibility",
	}
	if got := linesOfKind(r.stdout, "audit", "offender"); strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("audit rows =\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

func TestSpeedDetailsListsUpToFiveOffendersUnderEachAudit(t *testing.T) {
	isolateConfig(t)

	r := runCLI(t, serveHomeFixture(t), "speed", "https://example.com/", "--details")

	if r.code != exitOK {
		t.Fatalf("%+v", r)
	}
	rows := linesOfKind(r.stdout, "audit", "offender")
	var imageRows []string
	for i, row := range rows {
		if row == "audit\timage-delivery-insight\tEst savings of 529\u00a0KiB\tImprove image delivery\tperformance" {
			for _, next := range rows[i+1:] {
				if !strings.HasPrefix(next, "offender\timage-delivery-insight\t") {
					break
				}
				imageRows = append(imageRows, next)
			}
		}
	}
	if len(imageRows) != 5 || imageRows[0] != "offender\timage-delivery-insight\t257KiB\thttps://example.com/home/media/hero.jpg\tperformance" {
		t.Errorf("image-delivery offenders = %q", imageRows)
	}
	wantContrast := "offender\tcolor-contrast\t\taside.receipt > ul.sum > li.total > span — Fix any of the following: Element has insufficient color contrast of 3.56 (foreground color: #ffffff, background color: #f05028, font size: 11.4pt (15.2px), font weight: bold). Expected contrast ratio of 4.5:1\taccessibility"
	if !strings.Contains(r.stdout, wantContrast+"\n") {
		t.Errorf("no color-contrast offender row in\n%s", r.stdout)
	}
	if !strings.Contains(r.stdout, "offender\trender-blocking-insight\t322ms\thttps://example.com/_next/static/css/da89347b6693c7d2.css\tperformance\n") {
		t.Errorf("no render-blocking offender row in\n%s", r.stdout)
	}
}

func TestSpeedJSONCarriesTheCategoryOfEachOffender(t *testing.T) {
	isolateConfig(t)

	r := runCLI(t, serveHomeFixture(t), "--json", "speed", "https://example.com/", "--details")

	if r.code != exitOK {
		t.Fatalf("%+v", r)
	}
	var rows []speedRow
	if err := json.Unmarshal([]byte(r.stdout), &rows); err != nil {
		t.Fatal(err)
	}
	for _, row := range rows {
		if row.Kind == "offender" && row.Name == "aria-prohibited-attr" {
			if row.Category != "accessibility" || !strings.HasPrefix(row.Detail, "thead > tr > th.c-bling > label.vs-swap — Fix all of the following:") {
				t.Errorf("row = %+v", row)
			}
			return
		}
	}
	t.Errorf("no aria-prohibited-attr offender in %s", r.stdout)
}

func TestShortenKeepsOneLineUnderTheLimit(t *testing.T) {
	if got := shorten("Fix any of the following:\n  Element"); got != "Fix any of the following: Element" {
		t.Errorf("got %q", got)
	}
	long := "data:image/png;base64," + strings.Repeat("Á", 300)
	got := []rune(shorten(long))
	if len(got) != maxFieldRunes || got[len(got)-1] != '…' || !strings.HasPrefix(string(got), "data:image/png;base64,ÁÁ") {
		t.Errorf("got %d runes: %q", len(got), string(got))
	}
}
