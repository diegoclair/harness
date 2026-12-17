package main

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// newGoogleAPI answers Google's token endpoint and fails the test on any route it was not given.
func newGoogleAPI(t *testing.T) *http.ServeMux {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("POST /token", func(w http.ResponseWriter, r *http.Request) {
		writeTestJSON(w, map[string]any{"access_token": "fake-token", "token_type": "Bearer", "expires_in": 3600})
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		t.Errorf("unexpected request %s %s", r.Method, r.URL)
		w.WriteHeader(http.StatusTeapot)
	})
	return mux
}

func serveProperties(mux *http.ServeMux, properties ...string) {
	mux.HandleFunc("GET /webmasters/v3/sites", func(w http.ResponseWriter, r *http.Request) {
		entries := make([]map[string]string, 0, len(properties))
		for _, p := range properties {
			entries = append(entries, map[string]string{"siteUrl": p, "permissionLevel": "siteOwner"})
		}
		writeTestJSON(w, map[string]any{"siteEntry": entries})
	})
}

func writeTestJSON(w http.ResponseWriter, body any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(body)
}

func clientTo(t *testing.T, api http.Handler) *http.Client {
	t.Helper()
	srv := httptest.NewServer(api)
	t.Cleanup(srv.Close)
	target, _ := url.Parse(srv.URL)
	return &http.Client{Transport: allHostsTo{target}}
}

func configureGoogleServiceAccount(t *testing.T) {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("generating key: %v", err)
	}
	encoded, err := json.Marshal(map[string]string{
		"type":         "service_account",
		"private_key":  string(pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(key)})),
		"client_email": "reader@project.iam.gserviceaccount.com",
		"token_uri":    "https://oauth2.googleapis.com/token",
	})
	if err != nil {
		t.Fatalf("encoding service account: %v", err)
	}
	path := filepath.Join(t.TempDir(), "service-account.json")
	if err := os.WriteFile(path, encoded, 0o600); err != nil {
		t.Fatalf("writing service account: %v", err)
	}
	t.Setenv("GOOGLE_APPLICATION_CREDENTIALS", path)
}

func TestQueriesFromGoogleReadTheResolvedPropertyOverTheRequestedDays(t *testing.T) {
	isolateConfig(t)
	t.Setenv("SEO_GEO_SITE", "https://www.example.com")
	configureGoogleServiceAccount(t)
	api := newGoogleAPI(t)
	serveProperties(api, "sc-domain:example.com")
	var gotSite string
	var gotBody struct {
		StartDate string `json:"startDate"`
		EndDate   string `json:"endDate"`
		RowLimit  int    `json:"rowLimit"`
	}
	api.HandleFunc("POST /webmasters/v3/sites/{site}/searchAnalytics/query", func(w http.ResponseWriter, r *http.Request) {
		gotSite = r.PathValue("site")
		_ = json.NewDecoder(r.Body).Decode(&gotBody)
		writeTestJSON(w, map[string]any{"rows": []map[string]any{
			{"keys": []string{"marketplace fees"}, "clicks": 2, "impressions": 90, "ctr": 0.0222, "position": 11.3},
			{"keys": []string{"seller tool"}, "clicks": 5, "impressions": 40, "ctr": 0.125, "position": 4.2},
		}})
	})

	r := runCLI(t, api, "queries", "--engine", "google", "--days", "7", "--limit", "10")

	if r.code != exitOK {
		t.Fatalf("%+v", r)
	}
	if gotSite != "sc-domain:example.com" {
		t.Errorf("property = %q", gotSite)
	}
	end := time.Now().AddDate(0, 0, -searchConsoleLagDays)
	if gotBody.EndDate != end.Format("2006-01-02") || gotBody.StartDate != end.AddDate(0, 0, -7).Format("2006-01-02") || gotBody.RowLimit != 10 {
		t.Errorf("request = %+v", gotBody)
	}
	want := "engine\tquery\tclicks\timpressions\tctr\tposition\n" +
		"google\tseller tool\t5\t40\t0.1250\t4.2\n" +
		"google\tmarketplace fees\t2\t90\t0.0222\t11.3\n"
	if r.stdout != want {
		t.Errorf("stdout =\n%s\nwant\n%s", r.stdout, want)
	}
}

func TestSitemapSubmitToGoogleUsesTheResolvedProperty(t *testing.T) {
	isolateConfig(t)
	t.Setenv("SEO_GEO_SITE", "https://example.com")
	configureGoogleServiceAccount(t)
	api := newGoogleAPI(t)
	serveProperties(api, "https://example.com/")
	var gotSite, gotFeed string
	api.HandleFunc("PUT /webmasters/v3/sites/{site}/sitemaps/{feed}", func(w http.ResponseWriter, r *http.Request) {
		gotSite, gotFeed = r.PathValue("site"), r.PathValue("feed")
		w.WriteHeader(http.StatusNoContent)
	})

	r := runCLI(t, api, "sitemap", "submit", "https://example.com/sitemap.xml", "--engine", "google")

	if r.code != exitOK {
		t.Fatalf("%+v", r)
	}
	if gotSite != "https://example.com/" || gotFeed != "https://example.com/sitemap.xml" {
		t.Errorf("path = %q, %q", gotSite, gotFeed)
	}
	if !strings.Contains(r.stdout, "google\thttps://example.com/sitemap.xml\tsubmitted") {
		t.Errorf("stdout = %s", r.stdout)
	}
}

func TestSitesFromGoogleListEachPropertyWithItsAccess(t *testing.T) {
	isolateConfig(t)
	configureGoogleServiceAccount(t)
	api := newGoogleAPI(t)
	serveProperties(api, "sc-domain:example.com", "https://shop.example.org/")

	r := runCLI(t, api, "sites", "--engine", "google")

	if r.code != exitOK {
		t.Fatalf("%+v", r)
	}
	want := "engine\tsite\taccess\ngoogle\tsc-domain:example.com\tsiteOwner\ngoogle\thttps://shop.example.org/\tsiteOwner\n"
	if r.stdout != want {
		t.Errorf("stdout =\n%s", r.stdout)
	}
}

func TestGoogleNamedWithoutCredentialsFailsWithoutCallingIt(t *testing.T) {
	isolateConfig(t)

	r := runCLI(t, nil, "sites", "--engine", "google")

	if r.code == exitOK || !strings.Contains(r.stderr, "not configured") {
		t.Fatalf("%+v", r)
	}
}

func checkGoogleWithProperties(t *testing.T, properties ...string) checkResult {
	t.Helper()
	isolateConfig(t)
	t.Setenv("SEO_GEO_SITE", "https://example.com")
	configureGoogleServiceAccount(t)
	api := newGoogleAPI(t)
	serveProperties(api, properties...)
	cfg, err := loadConfig()
	if err != nil {
		t.Fatalf("loadConfig: %v", err)
	}
	return checkGoogle(&invocation{ctx: context.Background(), cfg: cfg, http: clientTo(t, api)})
}

func TestCheckGoogleNamesThePropertyTheSiteIsReadThrough(t *testing.T) {
	result := checkGoogleWithProperties(t, "sc-domain:example.com")

	if result.State != checkOK || !strings.Contains(result.Detail, "read through sc-domain:example.com") {
		t.Fatalf("result = %+v", result)
	}
}

func TestCheckGoogleFailsWhenNoPropertyCoversTheSite(t *testing.T) {
	result := checkGoogleWithProperties(t, "sc-domain:other.test")

	if result.State != checkFailed || !strings.Contains(result.Detail, "add the service account") {
		t.Fatalf("result = %+v", result)
	}
}

func TestCheckGoogleWithoutCredentialsSaysWhatToSet(t *testing.T) {
	isolateConfig(t)

	result := checkGoogle(&invocation{ctx: context.Background(), cfg: Config{}, http: http.DefaultClient})

	if result.State != checkNotConfigured || !strings.Contains(result.Detail, "GOOGLE_APPLICATION_CREDENTIALS") {
		t.Fatalf("result = %+v", result)
	}
}

func TestGoogleQueriesFilterWordCountOnTheServerAndFetchEveryRowToRankByImpressions(t *testing.T) {
	isolateConfig(t)
	t.Setenv("SEO_GEO_SITE", "https://example.com/")
	configureGoogleServiceAccount(t)
	api := newGoogleAPI(t)
	serveProperties(api, "https://example.com/")
	var gotBody struct {
		RowLimit              int `json:"rowLimit"`
		DimensionFilterGroups []struct {
			Filters []struct{ Dimension, Operator, Expression string } `json:"filters"`
		} `json:"dimensionFilterGroups"`
	}
	api.HandleFunc("POST /webmasters/v3/sites/{site}/searchAnalytics/query", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewDecoder(r.Body).Decode(&gotBody)
		writeTestJSON(w, map[string]any{"rows": []map[string]any{
			{"keys": []string{"how do i connect my store to the marketplace api"}, "clicks": 3, "impressions": 10, "ctr": 0.3, "position": 4},
			{"keys": []string{"what fee does the marketplace charge per item sold"}, "clicks": 0, "impressions": 40, "ctr": 0, "position": 9},
		}})
	})

	r := runCLI(t, api, "queries", "--engine", "google", "--min-words", "8", "--sort", "impressions", "--limit", "1")

	if r.code != exitOK {
		t.Fatalf("%+v", r)
	}
	if gotBody.RowLimit != 25000 {
		t.Errorf("rowLimit = %d", gotBody.RowLimit)
	}
	if len(gotBody.DimensionFilterGroups) != 1 || len(gotBody.DimensionFilterGroups[0].Filters) != 1 ||
		gotBody.DimensionFilterGroups[0].Filters[0].Operator != "includingRegex" ||
		gotBody.DimensionFilterGroups[0].Filters[0].Expression != `^(?:\S+\s+){7,}\S+$` {
		t.Errorf("filters = %+v", gotBody.DimensionFilterGroups)
	}
	want := "engine\tquery\tclicks\timpressions\tctr\tposition\n" +
		"google\twhat fee does the marketplace charge per item sold\t0\t40\t0.0000\t9.0\n"
	if r.stdout != want {
		t.Errorf("stdout =\n%s\nwant\n%s", r.stdout, want)
	}
}
