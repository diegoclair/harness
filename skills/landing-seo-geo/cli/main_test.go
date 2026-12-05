package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

// allHostsTo sends every request, whatever its host, to one fake server, so a test
// routes Bing, IndexNow and the site's key file by path.
type allHostsTo struct{ target *url.URL }

func (t allHostsTo) RoundTrip(r *http.Request) (*http.Response, error) {
	r = r.Clone(r.Context())
	r.URL.Scheme, r.URL.Host = t.target.Scheme, t.target.Host
	return http.DefaultTransport.RoundTrip(r)
}

// isolateConfig points HOME at an empty directory and clears every credential variable.
func isolateConfig(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	for _, k := range configKeys {
		t.Setenv(k.name, "")
	}
	return home
}

type cliResult struct {
	code   int
	stdout string
	stderr string
}

func runCLI(t *testing.T, api http.Handler, args ...string) cliResult {
	t.Helper()
	return runCLIWithStdin(t, api, "", args...)
}

func runCLIWithStdin(t *testing.T, api http.Handler, stdin string, args ...string) cliResult {
	t.Helper()
	if api == nil {
		api = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			t.Errorf("unexpected request %s %s", r.Method, r.URL)
			w.WriteHeader(http.StatusTeapot)
		})
	}
	srv := httptest.NewServer(api)
	t.Cleanup(srv.Close)
	target, _ := url.Parse(srv.URL)
	var stdout, stderr bytes.Buffer
	code := run(context.Background(), args, &http.Client{Transport: allHostsTo{target}}, strings.NewReader(stdin), &stdout, &stderr)
	return cliResult{code: code, stdout: stdout.String(), stderr: stderr.String()}
}

// registeredBingSite is spelled unlike the configured site, so a call that skips resolution shows.
const registeredBingSite = "https://Example.com/"

func bingAccount(t *testing.T, next http.Handler) http.Handler {
	t.Helper()
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/webmaster/api.svc/json/GetUserSites" {
			w.Write([]byte(`{"d":[{"Url":"` + registeredBingSite + `","IsVerified":true}]}`))
			return
		}
		site := r.URL.Query().Get("siteUrl")
		if r.Method == http.MethodPost {
			body, _ := io.ReadAll(r.Body)
			var payload struct {
				SiteURL string `json:"siteUrl"`
			}
			json.Unmarshal(body, &payload)
			site = payload.SiteURL
			r.Body = io.NopCloser(bytes.NewReader(body))
		}
		if site != registeredBingSite {
			t.Errorf("%s got siteUrl %q, want Bing's spelling %q", r.URL.Path, site, registeredBingSite)
		}
		next.ServeHTTP(w, r)
	})
}

func TestVersionAndHelp(t *testing.T) {
	isolateConfig(t)
	if r := runCLI(t, nil, "--version"); r.code != exitOK || !strings.Contains(r.stdout, version) {
		t.Errorf("--version: %+v", r)
	}
	r := runCLI(t, nil, "--help")
	if r.code != exitOK {
		t.Fatalf("--help: %+v", r)
	}
	for _, name := range []string{"index submit", "queries", "sitemap submit", "sites", "setup", "update"} {
		if !strings.Contains(r.stdout, "seo-geo "+name) {
			t.Errorf("help does not list %q", name)
		}
	}
}

func TestUnknownCommandIsAUsageError(t *testing.T) {
	isolateConfig(t)
	if r := runCLI(t, nil, "frobnicate"); r.code != exitUsage || !strings.Contains(r.stderr, "unknown command") {
		t.Errorf("%+v", r)
	}
	if r := runCLI(t, nil); r.code != exitUsage {
		t.Errorf("no args: %+v", r)
	}
}

func TestGlobalFlagsAreTakenFromAnyPosition(t *testing.T) {
	rest, g, err := takeGlobalFlags([]string{"queries", "--site", "https://a.example", "--limit", "3", "--json"})
	if err != nil {
		t.Fatal(err)
	}
	if !g.json || g.site != "https://a.example" || strings.Join(rest, " ") != "queries --limit 3" {
		t.Errorf("rest=%v globals=%+v", rest, g)
	}
	if _, _, err := takeGlobalFlags([]string{"sites", "--site"}); err == nil {
		t.Error("--site without a value accepted")
	}
}

func TestFlagsAndArgumentsMixInAnyOrder(t *testing.T) {
	isolateConfig(t)
	t.Setenv("SEO_GEO_SITE", "https://example.com/")
	t.Setenv("BING_WEBMASTER_API_KEY", "bing-secret")
	r := runCLI(t, bingAccount(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"d":null}`))
	})), "sitemap", "submit", "--engine", "bing", "https://example.com/sitemap.xml")
	if r.code != exitOK {
		t.Fatalf("%+v", r)
	}
	r = runCLI(t, bingAccount(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"d":null}`))
	})), "sitemap", "submit", "https://example.com/sitemap.xml", "--engine", "bing")
	if r.code != exitOK {
		t.Fatalf("%+v", r)
	}
}

type unreachableNetwork struct{}

func (unreachableNetwork) RoundTrip(*http.Request) (*http.Response, error) {
	return nil, errors.New("connection refused")
}

func TestATransportFailureNeverPrintsAKey(t *testing.T) {
	isolateConfig(t)
	t.Setenv("SEO_GEO_SITE", "https://example.com/")
	t.Setenv("BING_WEBMASTER_API_KEY", "bing-secret-key")
	t.Setenv("PAGESPEED_API_KEY", "psi-secret-key")
	for _, args := range [][]string{
		{"speed", "https://example.com/"},
		{"queries", "--engine", "bing"},
		{"sites", "--engine", "bing"},
		{"setup", "--check"},
	} {
		var stdout, stderr bytes.Buffer
		code := run(context.Background(), args, &http.Client{Transport: unreachableNetwork{}}, strings.NewReader(""), &stdout, &stderr)
		out := stdout.String() + stderr.String()
		if code == exitOK || !strings.Contains(out, "connection refused") {
			t.Errorf("%v: code %d, output %s", args, code, out)
		}
		if strings.Contains(out, "bing-secret-key") || strings.Contains(out, "psi-secret-key") {
			t.Errorf("%v printed a key:\n%s", args, out)
		}
	}
}
