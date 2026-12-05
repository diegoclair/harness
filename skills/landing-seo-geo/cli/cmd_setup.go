package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"

	"github.com/diegoclair/harness/skills/landing-seo-geo/cli/indexnow"
)

func init() {
	register(command{
		name:    "setup",
		usage:   "[--site URL] [--bing-key K|-] [--indexnow-key K|-] [--google-credentials PATH] [--pagespeed-key K|-] | --check | --print-config-path",
		summary: "store credentials in the credentials file, or check each engine with one read call",
		run:     runSetup,
	})
}

func runSetup(inv *invocation, args []string) error {
	fs := inv.newFlagSet()
	check := fs.Bool("check", false, "report per engine what is configured and probe it; never prints a secret")
	printPath := fs.Bool("print-config-path", false, "print where the credentials file lives")
	given := Config{Site: inv.siteFromFlag}
	fs.StringVar(&given.BingAPIKey, "bing-key", "", "Bing Webmaster Tools API key (Settings > API Access); - reads it from stdin")
	fs.StringVar(&given.IndexNowKey, "indexnow-key", "", "IndexNow key, generated when none is stored; - reads it from stdin")
	fs.StringVar(&given.GoogleCredentialsFile, "google-credentials", "", "path to a Google service-account JSON key")
	fs.StringVar(&given.PageSpeedAPIKey, "pagespeed-key", "", "PageSpeed Insights API key (optional); - reads it from stdin")
	positional, err := parseArgs(fs, args)
	if err != nil {
		return err
	}
	if len(positional) > 0 {
		return usagef("unexpected argument %q", positional[0])
	}

	switch {
	case *printPath:
		path, err := configPath()
		if err != nil {
			return err
		}
		fmt.Fprintln(inv.out, path)
		return nil
	case *check:
		return runChecks(inv)
	}
	return storeCredentials(inv, given)
}

func validateGivenCredentials(given Config) error {
	if given.Site != "" {
		if _, err := parseAbsoluteURL(given.Site); err != nil {
			return err
		}
	}
	if given.IndexNowKey != "" {
		if err := indexnow.ValidateKey(given.IndexNowKey); err != nil {
			return usageError{err.Error()}
		}
	}
	if given.GoogleCredentialsFile != "" {
		if _, err := os.Stat(given.GoogleCredentialsFile); err != nil {
			return usagef("--google-credentials: %v", err)
		}
	}
	return nil
}

// completeGivenCredentials lets a key reach setup from stdin or the environment instead of the shell history.
func completeGivenCredentials(inv *invocation, given Config) (Config, error) {
	stdin := bufio.NewReader(inv.in)
	for _, k := range configKeys {
		value := k.field(&given)
		switch *value {
		case "-":
			line, err := stdin.ReadString('\n')
			if err != nil && !errors.Is(err, io.EOF) {
				return Config{}, fmt.Errorf("read %s from stdin: %w", k.name, err)
			}
			if *value = strings.TrimSpace(line); *value == "" {
				return Config{}, usagef("%s: - was given but stdin had no line for it", k.name)
			}
		case "":
			*value = os.Getenv(k.name)
		}
	}
	return given, nil
}

func storeCredentials(inv *invocation, given Config) error {
	given, err := completeGivenCredentials(inv, given)
	if err != nil {
		return err
	}
	if err := validateGivenCredentials(given); err != nil {
		return err
	}
	stored, err := readConfigFile()
	if err != nil {
		return err
	}
	for _, k := range configKeys {
		if v := *k.field(&given); v != "" {
			*k.field(&stored) = v
		}
	}
	generated := false
	if stored.IndexNowKey == "" {
		if stored.IndexNowKey, err = indexnow.GenerateKey(); err != nil {
			return err
		}
		generated = true
	}
	path, err := writeConfigFile(stored)
	if err != nil {
		return err
	}

	fmt.Fprintf(inv.out, "Saved %s (mode 0600).\n", path)
	for _, k := range configKeys {
		state := "not set"
		if *k.field(&stored) != "" {
			state = "set"
		}
		fmt.Fprintf(inv.out, "  %-32s %s\n", k.name, state)
	}
	if generated {
		fmt.Fprintln(inv.out, "\nGenerated a new IndexNow key.")
	}
	printKeyFileInstructions(inv, stored)
	fmt.Fprintln(inv.out, "\nNext: seo-geo setup --check")
	return nil
}

// The IndexNow key is public by design: engines fetch it from the site.
func printKeyFileInstructions(inv *invocation, cfg Config) {
	if cfg.IndexNowKey == "" {
		return
	}
	host := "<your-site>"
	if u, err := parseAbsoluteURL(cfg.Site); err == nil {
		host = u.Host
	}
	fmt.Fprintf(inv.out, "\nIndexNow proves you own the site by fetching a key file. Serve a UTF-8 text file at\n  %s\n", indexnow.KeyFileURL(host, cfg.IndexNowKey))
	fmt.Fprintf(inv.out, "whose only content is the key:\n  %s\n", cfg.IndexNowKey)
	fmt.Fprintln(inv.out, "On a static site, put that file in the folder published at the root (often public/).")
}

type checkRow struct {
	Engine string `json:"engine"`
	checkResult
}

func runChecks(inv *invocation) error {
	names := make([]string, 0, len(checks))
	for name := range checks {
		names = append(names, name)
	}
	sort.Strings(names)

	site := checkSite(inv)
	rows := []checkRow{{Engine: "site", checkResult: site}}
	var failed []string
	if site.State == checkFailed {
		failed = append(failed, "site: "+site.Detail)
	}
	enginesOK := 0
	for _, name := range names {
		result := checks[name](inv)
		rows = append(rows, checkRow{Engine: name, checkResult: result})
		switch result.State {
		case checkFailed:
			failed = append(failed, name+": "+result.Detail)
		case checkOK:
			enginesOK++
		}
	}
	if err := printRows(inv, rows, []string{"engine", "state", "detail"}, func(r checkRow) []string {
		return []string{r.Engine, string(r.State), r.Detail}
	}); err != nil {
		return err
	}
	if len(failed) > 0 {
		return errors.New(strings.Join(failed, "\n") + "\nrun `seo-geo setup` to fix the credentials")
	}
	if enginesOK == 0 {
		return errors.New("no search engine is configured; run `seo-geo setup`")
	}
	return nil
}

func checkSite(inv *invocation) checkResult {
	site, err := inv.requireSite()
	if err == nil {
		_, err = parseAbsoluteURL(site)
	}
	if err != nil {
		return checkResult{State: checkFailed, Detail: err.Error()}
	}
	return checkResult{State: checkOK, Detail: site}
}
