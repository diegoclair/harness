package google

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
)

const fakeAccessTokenPrefix = "token-for-"

// fakeGoogle serves both the OAuth token endpoint and the API, and issues one token per scope so a
// test can see which scope each call carried.
type fakeGoogle struct {
	t      *testing.T
	server *httptest.Server
	mux    *http.ServeMux
	mu     sync.Mutex
	scopes map[string]string
}

func newFakeGoogle(t *testing.T) *fakeGoogle {
	t.Helper()
	f := &fakeGoogle{t: t, mux: http.NewServeMux(), scopes: map[string]string{}}
	f.mux.HandleFunc("POST /token", f.issueToken)
	f.server = httptest.NewServer(f.mux)
	t.Cleanup(f.server.Close)
	return f
}

func (f *fakeGoogle) issueToken(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	parts := strings.Split(r.PostForm.Get("assertion"), ".")
	if len(parts) != 3 {
		http.Error(w, "bad assertion", http.StatusBadRequest)
		return
	}
	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	var claims struct {
		Scope string `json:"scope"`
	}
	if err := json.Unmarshal(payload, &claims); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	token := fakeAccessTokenPrefix + strings.TrimPrefix(claims.Scope, "https://www.googleapis.com/auth/")
	f.mu.Lock()
	f.scopes[token] = claims.Scope
	f.mu.Unlock()
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"access_token": token, "token_type": "Bearer", "expires_in": 3600})
}

// scopeOf returns the OAuth scope behind the request's bearer token, or "" for an unknown token.
func (f *fakeGoogle) scopeOf(r *http.Request) string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.scopes[strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")]
}

func (f *fakeGoogle) client() *Client {
	f.t.Helper()
	c, err := NewClient(f.httpClient(), serviceAccountJSON(f.t))
	if err != nil {
		f.t.Fatalf("NewClient: %v", err)
	}
	return c
}

// httpClient sends every request, whatever its host, to the fake server.
func (f *fakeGoogle) httpClient() *http.Client {
	target, _ := url.Parse(f.server.URL)
	return &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		r = r.Clone(r.Context())
		r.URL.Scheme, r.URL.Host, r.Host = target.Scheme, target.Host, ""
		return http.DefaultTransport.RoundTrip(r)
	})}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func serviceAccountJSON(t *testing.T) []byte {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("generating key: %v", err)
	}
	keyPEM := pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(key)})
	encoded, err := json.Marshal(map[string]string{
		"type":           "service_account",
		"project_id":     "test-project",
		"private_key_id": "key-1",
		"private_key":    string(keyPEM),
		"client_email":   "reader@test-project.iam.gserviceaccount.com",
		"client_id":      "1",
		"token_uri":      "https://oauth2.googleapis.com/token",
	})
	if err != nil {
		t.Fatalf("encoding service account: %v", err)
	}
	return encoded
}

func writeJSON(w http.ResponseWriter, body any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(body)
}
