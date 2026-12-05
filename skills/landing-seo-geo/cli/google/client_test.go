package google

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"github.com/diegoclair/harness/skills/landing-seo-geo/cli/internal/googleapi"
)

func TestNewClientRejectsCredentialsThatAreNotAServiceAccount(t *testing.T) {
	_, err := NewClient(http.DefaultClient, []byte(`{"type":"authorized_user","client_id":"x","client_secret":"y","refresh_token":"z"}`))
	if err == nil {
		t.Fatal("expected an error for user credentials")
	}
}

func TestNewClientRequiresAnHTTPClient(t *testing.T) {
	if _, err := NewClient(nil, serviceAccountJSON(t)); err == nil {
		t.Fatal("expected an error for a nil HTTP client")
	}
}

func TestAPIErrorCarriesGooglesMessageVerbatim(t *testing.T) {
	f := newFakeGoogle(t)
	const message = "User does not have sufficient permission for site 'sc-domain:example.com'. See also: https://support.google.com/webmasters/answer/2451999."
	f.mux.HandleFunc("GET /webmasters/v3/sites", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusForbidden)
		_, _ = w.Write([]byte(`{"error":{"code":403,"message":"` + message + `","status":"PERMISSION_DENIED"}}`))
	})

	_, err := f.client().Properties(context.Background())

	var apiErr *googleapi.APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *googleapi.APIError, got %v", err)
	}
	if apiErr.Status != http.StatusForbidden || apiErr.Message != message {
		t.Fatalf("got %d %q", apiErr.Status, apiErr.Message)
	}
}

func TestAPIErrorFallsBackToTheRawBody(t *testing.T) {
	f := newFakeGoogle(t)
	f.mux.HandleFunc("GET /webmasters/v3/sites", func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "upstream unavailable", http.StatusBadGateway)
	})

	_, err := f.client().Properties(context.Background())

	var apiErr *googleapi.APIError
	if !errors.As(err, &apiErr) || apiErr.Message != "upstream unavailable" {
		t.Fatalf("got %v", err)
	}
}
