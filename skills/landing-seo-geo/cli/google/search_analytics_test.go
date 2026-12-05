package google

import (
	"context"
	"encoding/json"
	"net/http"
	"reflect"
	"testing"
	"time"
)

func TestQueriesSendsTheFiltersAndMapsTheRows(t *testing.T) {
	f := newFakeGoogle(t)
	var gotSite string
	var gotBody searchAnalyticsRequest
	f.mux.HandleFunc("POST /webmasters/v3/sites/{site}/searchAnalytics/query", func(w http.ResponseWriter, r *http.Request) {
		if scope := f.scopeOf(r); scope != scopeReadOnly {
			http.Error(w, "wrong scope "+scope, http.StatusForbidden)
			return
		}
		gotSite = r.PathValue("site")
		if err := json.NewDecoder(r.Body).Decode(&gotBody); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		writeJSON(w, map[string]any{"rows": []map[string]any{
			{"keys": []string{"seo tool"}, "clicks": 3, "impressions": 120, "ctr": 0.025, "position": 7.4},
		}})
	})

	rows, err := f.client().Queries(context.Background(), "https://example.com/", QueryFilter{
		From:     time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC),
		To:       time.Date(2026, 11, 28, 0, 0, 0, 0, time.UTC),
		Page:     "https://example.com/pricing/",
		Contains: "tool",
		Limit:    50,
	})
	if err != nil {
		t.Fatalf("Queries: %v", err)
	}

	if gotSite != "https://example.com/" {
		t.Errorf("site path segment = %q", gotSite)
	}
	want := searchAnalyticsRequest{
		StartDate:  "2026-11-01",
		EndDate:    "2026-11-28",
		Dimensions: []string{"query"},
		RowLimit:   50,
		DimensionFilterGroups: []dimensionFilterGroup{{Filters: []dimensionFilter{
			{Dimension: "page", Operator: "equals", Expression: "https://example.com/pricing/"},
			{Dimension: "query", Operator: "contains", Expression: "tool"},
		}}},
	}
	if !reflect.DeepEqual(gotBody, want) {
		t.Errorf("request body = %+v, want %+v", gotBody, want)
	}
	wantRows := []QueryRow{{Query: "seo tool", Clicks: 3, Impressions: 120, CTR: 0.025, Position: 7.4}}
	if !reflect.DeepEqual(rows, wantRows) {
		t.Errorf("rows = %+v, want %+v", rows, wantRows)
	}
}

func TestQueriesWithoutFiltersSendsNoFilterGroupAndCapsTheLimit(t *testing.T) {
	f := newFakeGoogle(t)
	var gotBody map[string]any
	f.mux.HandleFunc("POST /webmasters/v3/sites/{site}/searchAnalytics/query", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewDecoder(r.Body).Decode(&gotBody)
		writeJSON(w, map[string]any{})
	})

	rows, err := f.client().Queries(context.Background(), "sc-domain:example.com", QueryFilter{
		From: time.Now(), To: time.Now(), Limit: 100000,
	})
	if err != nil || len(rows) != 0 {
		t.Fatalf("got %v, %v", rows, err)
	}
	if _, ok := gotBody["dimensionFilterGroups"]; ok {
		t.Errorf("filter groups sent without filters: %v", gotBody)
	}
	if gotBody["rowLimit"] != float64(maxRowLimit) {
		t.Errorf("rowLimit = %v", gotBody["rowLimit"])
	}
}
