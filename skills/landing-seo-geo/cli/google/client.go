// Package google talks to the Search Console API (search analytics, sitemaps, sites, URL Inspection)
// as a service account. It never calls the Indexing API: that one is only for job and livestream pages.
package google

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/diegoclair/harness/skills/landing-seo-geo/cli/internal/googleapi"
	"golang.org/x/oauth2"
	googleauth "golang.org/x/oauth2/google"
)

const apiRoot = "https://searchconsole.googleapis.com"

const (
	scopeReadOnly = "https://www.googleapis.com/auth/webmasters.readonly"
	scopeFull     = "https://www.googleapis.com/auth/webmasters"
)

// Client holds one token per scope so that only submitting a sitemap asks for write access.
type Client struct {
	reader *http.Client
	writer *http.Client
}

func NewClient(httpClient *http.Client, serviceAccountJSON []byte) (*Client, error) {
	if httpClient == nil {
		return nil, errors.New("google: an HTTP client is required")
	}
	reader, err := authorizedHTTPClient(httpClient, serviceAccountJSON, scopeReadOnly)
	if err != nil {
		return nil, err
	}
	writer, err := authorizedHTTPClient(httpClient, serviceAccountJSON, scopeFull)
	if err != nil {
		return nil, err
	}
	return &Client{reader: reader, writer: writer}, nil
}

func authorizedHTTPClient(base *http.Client, serviceAccountJSON []byte, scope string) (*http.Client, error) {
	conf, err := googleauth.JWTConfigFromJSON(serviceAccountJSON, scope)
	if err != nil {
		return nil, fmt.Errorf("google: service account credentials: %w", err)
	}
	ctx := context.WithValue(context.Background(), oauth2.HTTPClient, base)
	authorized := oauth2.NewClient(ctx, conf.TokenSource(ctx))
	authorized.Timeout = base.Timeout
	return authorized, nil
}

func (c *Client) send(ctx context.Context, httpClient *http.Client, method, path string, payload, result any) error {
	var body io.Reader
	if payload != nil {
		encoded, err := json.Marshal(payload)
		if err != nil {
			return err
		}
		body = bytes.NewReader(encoded)
	}
	req, err := http.NewRequestWithContext(ctx, method, apiRoot+path, body)
	if err != nil {
		return err
	}
	if payload != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return googleapi.ResponseError(resp)
	}
	if result == nil {
		return nil
	}
	return json.NewDecoder(resp.Body).Decode(result)
}

// pathParam escapes a whole value into one path segment; a property URL carries slashes and a colon.
func pathParam(value string) string {
	return strings.ReplaceAll(url.QueryEscape(value), "+", "%20")
}
