package main

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/diegoclair/harness/skills/landing-seo-geo/cli/indexnow"
)

func TestSetupStoresGivenValuesAndGeneratesAnIndexNowKey(t *testing.T) {
	home := isolateConfig(t)
	r := runCLI(t, nil, "setup", "--site", "https://example.com/", "--bing-key", "bing-secret")
	if r.code != exitOK {
		t.Fatalf("%+v", r)
	}
	if strings.Contains(r.stdout, "bing-secret") {
		t.Error("setup printed the Bing key")
	}
	cfg, err := readConfigFile()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Site != "https://example.com/" || cfg.BingAPIKey != "bing-secret" || indexnow.ValidateKey(cfg.IndexNowKey) != nil {
		t.Errorf("stored %+v", cfg)
	}
	if !strings.Contains(r.stdout, "https://example.com/"+cfg.IndexNowKey+".txt") {
		t.Errorf("no key-file instructions in\n%s", r.stdout)
	}
	info, err := os.Stat(filepath.Join(home, ".config", "seo-geo", "credentials"))
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Errorf("credentials file: %v %v", info, err)
	}

	r = runCLI(t, nil, "setup", "--pagespeed-key", "psi")
	if r.code != exitOK {
		t.Fatalf("%+v", r)
	}
	again, _ := readConfigFile()
	if again.BingAPIKey != "bing-secret" || again.IndexNowKey != cfg.IndexNowKey || again.PageSpeedAPIKey != "psi" {
		t.Errorf("a second setup lost earlier values: %+v", again)
	}
}

func TestSetupRejectsBadValues(t *testing.T) {
	isolateConfig(t)
	for _, args := range [][]string{
		{"setup", "--site", "example.com"},
		{"setup", "--indexnow-key", "bad key"},
		{"setup", "--google-credentials", "/does/not/exist.json"},
	} {
		if r := runCLI(t, nil, args...); r.code != exitUsage {
			t.Errorf("%v: %+v", args, r)
		}
	}
}

func TestSetupPrintConfigPath(t *testing.T) {
	home := isolateConfig(t)
	r := runCLI(t, nil, "setup", "--print-config-path")
	if r.code != exitOK || strings.TrimSpace(r.stdout) != filepath.Join(home, ".config", "seo-geo", "credentials") {
		t.Errorf("%+v", r)
	}
}

func setupCheckAPI(keyFile string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/webmaster/api.svc/json/GetUserSites":
			w.Write([]byte(`{"d":[{"Url":"https://example.com/","IsVerified":true}]}`))
		case "/" + testIndexNowKey + ".txt":
			if keyFile == "" {
				w.WriteHeader(http.StatusNotFound)
				return
			}
			w.Write([]byte(keyFile))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}
}

func checkRowOf(t *testing.T, stdout, engine string) string {
	t.Helper()
	for _, line := range strings.Split(stdout, "\n") {
		if strings.HasPrefix(line, engine+"\t") {
			return line
		}
	}
	t.Fatalf("no %s row in\n%s", engine, stdout)
	return ""
}

func TestSetupCheckProbesEachEngineWithoutPrintingSecrets(t *testing.T) {
	configureSubmitEngines(t)
	r := runCLI(t, setupCheckAPI(testIndexNowKey), "setup", "--check")
	if strings.Contains(r.stdout+r.stderr, "bing-secret") {
		t.Error("setup --check printed the Bing key")
	}
	if got := checkRowOf(t, r.stdout, "site"); !strings.HasPrefix(got, "site\tok") {
		t.Errorf("site row = %q", got)
	}
	if got := checkRowOf(t, r.stdout, "bing"); got != "bing\tok\t1 sites visible; https://example.com/ is registered as https://example.com/" {
		t.Errorf("bing row = %q", got)
	}
	if got := checkRowOf(t, r.stdout, "indexnow"); !strings.HasPrefix(got, "indexnow\tok\tkey file served at https://example.com/") {
		t.Errorf("indexnow row = %q", got)
	}
}

func TestSetupCheckFailsWhenTheKeyFileIsNotServed(t *testing.T) {
	configureSubmitEngines(t)
	r := runCLI(t, setupCheckAPI(""), "setup", "--check")
	if r.code == exitOK {
		t.Fatalf("%+v", r)
	}
	if got := checkRowOf(t, r.stdout, "indexnow"); !strings.Contains(got, "failed") || !strings.Contains(got, "HTTP 404") {
		t.Errorf("indexnow row = %q", got)
	}
	if !strings.Contains(r.stderr, "indexnow:") {
		t.Errorf("stderr does not explain the failure: %s", r.stderr)
	}
}

func TestSetupCheckFailsWhenTheSiteIsNotInTheBingAccount(t *testing.T) {
	configureBing(t)
	t.Setenv("SEO_GEO_SITE", "https://elsewhere.example/")
	r := runCLI(t, setupCheckAPI(""), "setup", "--check")
	if r.code == exitOK || !strings.Contains(checkRowOf(t, r.stdout, "bing"), "no site in this Bing account matches") {
		t.Errorf("%+v", r)
	}
}

func TestSetupCheckWithNothingConfiguredFails(t *testing.T) {
	isolateConfig(t)
	r := runCLI(t, nil, "setup", "--check")
	if r.code == exitOK || !strings.Contains(r.stderr, "seo-geo setup") {
		t.Errorf("%+v", r)
	}
	if got := checkRowOf(t, r.stdout, "bing"); !strings.HasPrefix(got, "bing\tnot configured") {
		t.Errorf("bing row = %q", got)
	}
}

func TestSetupCheckWithASiteButNoEngineFails(t *testing.T) {
	isolateConfig(t)
	t.Setenv("SEO_GEO_SITE", "https://example.com/")
	r := runCLI(t, nil, "setup", "--check")
	if r.code == exitOK || !strings.Contains(r.stderr, "no search engine is configured") {
		t.Errorf("%+v", r)
	}
}

func TestSetupReadsKeysFromStdinAndTheEnvironment(t *testing.T) {
	isolateConfig(t)
	t.Setenv("PAGESPEED_API_KEY", "psi-from-env")
	r := runCLIWithStdin(t, nil, "bing-from-stdin\nindexnow-from-stdin-1\n", "setup", "--site", "https://example.com/", "--bing-key", "-", "--indexnow-key", "-")
	if r.code != exitOK {
		t.Fatalf("%+v", r)
	}
	cfg, _ := readConfigFile()
	if cfg.BingAPIKey != "bing-from-stdin" || cfg.IndexNowKey != "indexnow-from-stdin-1" || cfg.PageSpeedAPIKey != "psi-from-env" {
		t.Errorf("stored %+v", cfg)
	}
	if strings.Contains(r.stdout, "bing-from-stdin") || strings.Contains(r.stdout, "psi-from-env") {
		t.Errorf("setup echoed a secret: %s", r.stdout)
	}
}

func TestSetupDashWithEmptyStdinIsAUsageError(t *testing.T) {
	isolateConfig(t)
	if r := runCLIWithStdin(t, nil, "", "setup", "--bing-key", "-"); r.code != exitUsage {
		t.Errorf("%+v", r)
	}
}
