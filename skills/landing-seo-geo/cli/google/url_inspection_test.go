package google

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
)

func TestInspectURLSendsThePropertyAndMapsTheResult(t *testing.T) {
	f := newFakeGoogle(t)
	var gotBody map[string]string
	f.mux.HandleFunc("POST /v1/urlInspection/index:inspect", func(w http.ResponseWriter, r *http.Request) {
		if scope := f.scopeOf(r); scope != scopeReadOnly {
			http.Error(w, "wrong scope "+scope, http.StatusForbidden)
			return
		}
		_ = json.NewDecoder(r.Body).Decode(&gotBody)
		writeJSON(w, map[string]any{"inspectionResult": map[string]any{
			"inspectionResultLink": "https://search.google.com/search-console/inspect?resource_id=x&id=y",
			"indexStatusResult": map[string]any{
				"verdict":         "NEUTRAL",
				"coverageState":   "Discovered - currently not indexed",
				"robotsTxtState":  "ALLOWED",
				"indexingState":   "INDEXING_ALLOWED",
				"pageFetchState":  "PAGE_FETCH_STATE_UNSPECIFIED",
				"googleCanonical": "",
				"userCanonical":   "https://example.com/new/",
			},
		}})
	})

	status, err := f.client().InspectURL(context.Background(), "sc-domain:example.com", "https://example.com/new/")
	if err != nil {
		t.Fatalf("InspectURL: %v", err)
	}
	if gotBody["inspectionUrl"] != "https://example.com/new/" || gotBody["siteUrl"] != "sc-domain:example.com" {
		t.Errorf("request body = %v", gotBody)
	}
	want := IndexStatus{
		URL:            "https://example.com/new/",
		Verdict:        "NEUTRAL",
		CoverageState:  "Discovered - currently not indexed",
		RobotsTxtState: "ALLOWED",
		IndexingState:  "INDEXING_ALLOWED",
		PageFetchState: "PAGE_FETCH_STATE_UNSPECIFIED",
		UserCanonical:  "https://example.com/new/",
		InspectionLink: "https://search.google.com/search-console/inspect?resource_id=x&id=y",
		NextStep:       NextStepRequestIndexing,
	}
	if status != want {
		t.Errorf("status = %+v\nwant     %+v", status, want)
	}
}

func TestNextStep(t *testing.T) {
	cases := []struct {
		name   string
		status IndexStatus
		want   NextStep
	}{
		{"indexed page", IndexStatus{Verdict: "PASS", RobotsTxtState: "ALLOWED", IndexingState: "INDEXING_ALLOWED", PageFetchState: "SUCCESSFUL"}, NextStepIndexed},
		{"unknown to Google", IndexStatus{Verdict: "NEUTRAL", CoverageState: "URL is unknown to Google"}, NextStepRequestIndexing},
		{"crawled, not indexed", IndexStatus{Verdict: "NEUTRAL", RobotsTxtState: "ALLOWED", IndexingState: "INDEXING_ALLOWED", PageFetchState: "SUCCESSFUL"}, NextStepRequestIndexing},
		{"blocked by robots.txt", IndexStatus{Verdict: "FAIL", RobotsTxtState: "DISALLOWED"}, NextStepFixPage},
		{"noindex tag", IndexStatus{Verdict: "FAIL", RobotsTxtState: "ALLOWED", IndexingState: "BLOCKED_BY_META_TAG", PageFetchState: "SUCCESSFUL"}, NextStepFixPage},
		{"noindex header", IndexStatus{Verdict: "FAIL", IndexingState: "BLOCKED_BY_HTTP_HEADER"}, NextStepFixPage},
		{"not found", IndexStatus{Verdict: "FAIL", RobotsTxtState: "ALLOWED", IndexingState: "INDEXING_ALLOWED", PageFetchState: "NOT_FOUND"}, NextStepFixPage},
		{"soft 404", IndexStatus{Verdict: "FAIL", PageFetchState: "SOFT_404"}, NextStepFixPage},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := nextStep(tc.status); got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}
