package indexnow

import (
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

type toServer struct{ target *url.URL }

func (t toServer) RoundTrip(r *http.Request) (*http.Response, error) {
	r = r.Clone(r.Context())
	r.URL.Scheme, r.URL.Host = t.target.Scheme, t.target.Host
	return http.DefaultTransport.RoundTrip(r)
}

const testKey = "0123456789abcdef0123456789abcdef"

func newTestClient(t *testing.T, handler http.HandlerFunc) *Client {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	target, _ := url.Parse(srv.URL)
	c, err := NewClient(testKey, &http.Client{Transport: toServer{target}})
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestValidateKey(t *testing.T) {
	for key, valid := range map[string]bool{
		testKey:                  true,
		"abc-DEF-123":            true,
		"short":                  false,
		"has space 12345":        false,
		"under_score1234":        false,
		strings.Repeat("a", 129): false,
	} {
		if got := ValidateKey(key) == nil; got != valid {
			t.Errorf("ValidateKey(%q) valid = %v, want %v", key, got, valid)
		}
	}
}

func TestGenerateKeyIsValidAndFresh(t *testing.T) {
	a, err := GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	b, _ := GenerateKey()
	if ValidateKey(a) != nil || a == b {
		t.Errorf("keys %q %q", a, b)
	}
}

func TestNewClientValidatesItsDependencies(t *testing.T) {
	if _, err := NewClient("bad key", http.DefaultClient); err == nil {
		t.Error("invalid key accepted")
	}
	if _, err := NewClient(testKey, nil); err == nil {
		t.Error("nil HTTP client accepted")
	}
}

func TestSubmitSendsHostKeyLocationAndURLs(t *testing.T) {
	var body struct {
		Host        string   `json:"host"`
		Key         string   `json:"key"`
		KeyLocation string   `json:"keyLocation"`
		URLList     []string `json:"urlList"`
	}
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/indexnow" {
			t.Errorf("request = %s %s", r.Method, r.URL.Path)
		}
		json.NewDecoder(r.Body).Decode(&body)
	})
	outcome, err := c.Submit(context.Background(), "example.com", []string{"https://example.com/a"})
	if err != nil {
		t.Fatal(err)
	}
	if outcome != Submitted {
		t.Errorf("outcome = %q", outcome)
	}
	if body.Host != "example.com" || body.Key != testKey || body.KeyLocation != "https://example.com/"+testKey+".txt" || len(body.URLList) != 1 {
		t.Errorf("body = %+v", body)
	}
}

func TestSubmitReportsAcceptedAsPendingKeyValidation(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusAccepted) })
	outcome, err := c.Submit(context.Background(), "example.com", []string{"https://example.com/a"})
	if err != nil || outcome != PendingKeyValidation {
		t.Errorf("outcome = %q, err = %v", outcome, err)
	}
}

func TestSubmitFailureCarriesStatusMeaningAndBody(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusForbidden)
		io.WriteString(w, "UserForbiddedToAccessSite")
	})
	_, err := c.Submit(context.Background(), "example.com", []string{"https://example.com/a"})
	var apiErr *APIError
	if !errors.As(err, &apiErr) || apiErr.Status != 403 || apiErr.Body != "UserForbiddedToAccessSite" || apiErr.Meaning == "" {
		t.Fatalf("err = %#v", err)
	}
}

func TestCheckKeyFile(t *testing.T) {
	cases := map[string]struct {
		status  int
		body    string
		wantErr bool
	}{
		"served":          {200, testKey + "\n", false},
		"served with BOM": {200, "\uFEFF" + testKey, false},
		"other key":       {200, "something-else", true},
		"missing":         {404, "", true},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != "/"+testKey+".txt" {
					t.Errorf("path = %s", r.URL.Path)
				}
				w.WriteHeader(tc.status)
				io.WriteString(w, tc.body)
			})
			err := c.CheckKeyFile(context.Background(), "example.com")
			if (err != nil) != tc.wantErr {
				t.Errorf("err = %v, wantErr %v", err, tc.wantErr)
			}
		})
	}
}
