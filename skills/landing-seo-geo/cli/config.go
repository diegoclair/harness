package main

import (
	"bufio"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

type Config struct {
	Site                  string
	BingAPIKey            string
	IndexNowKey           string
	GoogleCredentialsFile string
	PageSpeedAPIKey       string
}

// configKeys name each setting the same in the credentials file and in the environment.
var configKeys = []struct {
	name  string
	field func(*Config) *string
}{
	{"SEO_GEO_SITE", func(c *Config) *string { return &c.Site }},
	{"BING_WEBMASTER_API_KEY", func(c *Config) *string { return &c.BingAPIKey }},
	{"INDEXNOW_KEY", func(c *Config) *string { return &c.IndexNowKey }},
	{"GOOGLE_APPLICATION_CREDENTIALS", func(c *Config) *string { return &c.GoogleCredentialsFile }},
	{"PAGESPEED_API_KEY", func(c *Config) *string { return &c.PageSpeedAPIKey }},
}

func configField(cfg *Config, name string) *string {
	for _, k := range configKeys {
		if k.name == name {
			return k.field(cfg)
		}
	}
	return nil
}

func configPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("locate home directory: %w", err)
	}
	return filepath.Join(home, ".config", "seo-geo", "credentials"), nil
}

func loadConfig() (Config, error) {
	cfg, err := readConfigFile()
	if err != nil {
		return Config{}, err
	}
	for _, k := range configKeys {
		if v := unquotedSetting(os.Getenv(k.name)); v != "" {
			*k.field(&cfg) = v
		}
	}
	return cfg, nil
}

func readConfigFile() (Config, error) {
	path, err := configPath()
	if err != nil {
		return Config{}, err
	}
	f, err := os.Open(path)
	if errors.Is(err, fs.ErrNotExist) {
		return Config{}, nil
	}
	if err != nil {
		return Config{}, fmt.Errorf("read %s: %w", path, err)
	}
	defer f.Close()

	var cfg Config
	scanner := bufio.NewScanner(f)
	for lineNumber := 1; scanner.Scan(); lineNumber++ {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		name, value, ok := strings.Cut(line, "=")
		if !ok {
			return Config{}, fmt.Errorf("%s:%d: want NAME=value", path, lineNumber)
		}
		field := configField(&cfg, strings.TrimSpace(name))
		if field == nil {
			return Config{}, fmt.Errorf("%s:%d: unknown setting %q", path, lineNumber, strings.TrimSpace(name))
		}
		*field = unquotedSetting(value)
	}
	if err := scanner.Err(); err != nil {
		return Config{}, fmt.Errorf("read %s: %w", path, err)
	}
	return cfg, nil
}

// A value may be quoted as in a .env file; an API key sent with its quotes is refused as invalid.
func unquotedSetting(raw string) string {
	value := strings.TrimSpace(raw)
	if len(value) >= 2 && (value[0] == '"' || value[0] == '\'') && value[len(value)-1] == value[0] {
		return value[1 : len(value)-1]
	}
	return value
}

// Mode 0600: the file holds API keys.
func writeConfigFile(cfg Config) (string, error) {
	path, err := configPath()
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return "", fmt.Errorf("create %s: %w", filepath.Dir(path), err)
	}
	var b strings.Builder
	for _, k := range configKeys {
		if v := *k.field(&cfg); v != "" {
			fmt.Fprintf(&b, "%s=%s\n", k.name, v)
		}
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".credentials-*")
	if err != nil {
		return "", fmt.Errorf("write %s: %w", path, err)
	}
	defer os.Remove(tmp.Name())
	if err := tmp.Chmod(0o600); err != nil {
		tmp.Close()
		return "", fmt.Errorf("write %s: %w", path, err)
	}
	if _, err := tmp.WriteString(b.String()); err != nil {
		tmp.Close()
		return "", fmt.Errorf("write %s: %w", path, err)
	}
	if err := tmp.Close(); err != nil {
		return "", fmt.Errorf("write %s: %w", path, err)
	}
	if err := os.Rename(tmp.Name(), path); err != nil {
		return "", fmt.Errorf("write %s: %w", path, err)
	}
	return path, nil
}
