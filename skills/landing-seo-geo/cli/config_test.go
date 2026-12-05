package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestConfigFileRoundTripsWithMode0600(t *testing.T) {
	home := isolateConfig(t)
	want := Config{Site: "https://example.com/", BingAPIKey: "b", IndexNowKey: "0123456789", GoogleCredentialsFile: "/k.json", PageSpeedAPIKey: "p"}
	path, err := writeConfigFile(want)
	if err != nil {
		t.Fatal(err)
	}
	if path != filepath.Join(home, ".config", "seo-geo", "credentials") {
		t.Errorf("path = %s", path)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Errorf("mode = %v", info.Mode().Perm())
	}
	got, err := loadConfig()
	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestEnvironmentOverridesTheFile(t *testing.T) {
	isolateConfig(t)
	if _, err := writeConfigFile(Config{Site: "https://file.example/", BingAPIKey: "from-file"}); err != nil {
		t.Fatal(err)
	}
	t.Setenv("BING_WEBMASTER_API_KEY", "from-env")
	got, err := loadConfig()
	if err != nil {
		t.Fatal(err)
	}
	if got.BingAPIKey != "from-env" || got.Site != "https://file.example/" {
		t.Errorf("got %+v", got)
	}
}

func TestMissingConfigFileIsAnEmptyConfig(t *testing.T) {
	isolateConfig(t)
	got, err := loadConfig()
	if err != nil || got != (Config{}) {
		t.Errorf("got %+v, err %v", got, err)
	}
}

func TestUnreadableConfigFileIsAnError(t *testing.T) {
	home := isolateConfig(t)
	path := filepath.Join(home, ".config", "seo-geo", "credentials")
	if err := os.MkdirAll(path, 0o700); err != nil {
		t.Fatal(err)
	}
	if _, err := loadConfig(); err == nil {
		t.Error("a directory in place of the file read as an empty config")
	}
}

func TestMalformedConfigLineIsAnErrorNamingTheLine(t *testing.T) {
	for name, body := range map[string]string{
		"no equals":       "SEO_GEO_SITE=https://example.com/\n# comment\nBING_WEBMASTER_API_KEY secret-value\n",
		"unknown setting": "SEO_GEO_SITE=https://example.com/\n# comment\nBING_KEY=secret-value\n",
	} {
		t.Run(name, func(t *testing.T) {
			home := isolateConfig(t)
			path := filepath.Join(home, ".config", "seo-geo", "credentials")
			if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
				t.Fatal(err)
			}
			_, err := loadConfig()
			if err == nil || !strings.Contains(err.Error(), ":3:") || strings.Contains(err.Error(), "secret-value") {
				t.Errorf("err = %v", err)
			}
		})
	}
}

func TestQuotedSettingsLoseOneMatchingPairOfQuotes(t *testing.T) {
	home := isolateConfig(t)
	path := filepath.Join(home, ".config", "seo-geo", "credentials")
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	body := "PAGESPEED_API_KEY=\"AIza-double\"\n" +
		"BING_WEBMASTER_API_KEY = 'bing-single'\n" +
		"INDEXNOW_KEY=\"mismatched'\n" +
		"SEO_GEO_SITE=\"\"https://example.com/\"\"\n"
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GOOGLE_APPLICATION_CREDENTIALS", `"/keys/search console.json"`)

	got, err := loadConfig()
	if err != nil {
		t.Fatal(err)
	}
	want := Config{
		PageSpeedAPIKey:       "AIza-double",
		BingAPIKey:            "bing-single",
		IndexNowKey:           `"mismatched'`,
		Site:                  `"https://example.com/"`,
		GoogleCredentialsFile: "/keys/search console.json",
	}
	if got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
}
