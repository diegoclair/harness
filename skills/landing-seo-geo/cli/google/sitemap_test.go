package google

import (
	"context"
	"net/http"
	"testing"
)

func TestSubmitSitemapPutsWithTheWriteScope(t *testing.T) {
	f := newFakeGoogle(t)
	var gotSite, gotFeed, gotScope string
	f.mux.HandleFunc("PUT /webmasters/v3/sites/{site}/sitemaps/{feed}", func(w http.ResponseWriter, r *http.Request) {
		gotSite, gotFeed, gotScope = r.PathValue("site"), r.PathValue("feed"), f.scopeOf(r)
		w.WriteHeader(http.StatusNoContent)
	})

	err := f.client().SubmitSitemap(context.Background(), "sc-domain:example.com", "https://example.com/sitemap.xml")
	if err != nil {
		t.Fatalf("SubmitSitemap: %v", err)
	}
	if gotSite != "sc-domain:example.com" || gotFeed != "https://example.com/sitemap.xml" {
		t.Errorf("path segments = %q, %q", gotSite, gotFeed)
	}
	if gotScope != scopeFull {
		t.Errorf("scope = %q, want %q", gotScope, scopeFull)
	}
}
