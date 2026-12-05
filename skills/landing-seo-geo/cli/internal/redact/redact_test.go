package redact

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"
)

type failingTransport struct{}

func (failingTransport) RoundTrip(*http.Request) (*http.Response, error) {
	return nil, errors.New("connection refused")
}

func TestRequestURLKeepsTheCauseAndDropsTheKey(t *testing.T) {
	req, _ := http.NewRequestWithContext(context.Background(), http.MethodGet, "https://api.example/x?key=secret-key", nil)
	_, err := (&http.Client{Transport: failingTransport{}}).Do(req)
	if !strings.Contains(err.Error(), "secret-key") {
		t.Fatalf("precondition: net/http no longer puts the URL in its error: %v", err)
	}
	got := RequestURL(err)
	if strings.Contains(got.Error(), "secret-key") || !strings.Contains(got.Error(), "connection refused") {
		t.Errorf("RequestURL = %v", got)
	}
}

func TestRequestURLLeavesOtherErrorsAlone(t *testing.T) {
	err := errors.New("plain")
	if RequestURL(err) != err {
		t.Error("a non-URL error was rewritten")
	}
}
