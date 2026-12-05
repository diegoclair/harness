package google

import (
	"context"
	"net/http"
	"strings"
	"testing"
)

func TestPropertyCovering(t *testing.T) {
	properties := []Property{
		{SiteURL: "https://example.com/", PermissionLevel: "siteFullUser"},
		{SiteURL: "https://example.com/blog/", PermissionLevel: "siteOwner"},
		{SiteURL: "sc-domain:example.com", PermissionLevel: "siteOwner"},
		{SiteURL: "https://other.test/", PermissionLevel: "siteRestrictedUser"},
		{SiteURL: "sc-domain:locked.test", PermissionLevel: "siteUnverifiedUser"},
	}
	cases := []struct {
		name string
		site string
		want string
	}{
		{"exact URL-prefix property wins", "https://example.com/blog/", "https://example.com/blog/"},
		{"exact domain property wins", "sc-domain:example.com", "sc-domain:example.com"},
		{"domain property covers the bare host", "https://example.com", "sc-domain:example.com"},
		{"domain property covers a subdomain", "https://www.example.com/page", "sc-domain:example.com"},
		{"root URL gets its slash before matching a prefix", "https://other.test", "https://other.test/"},
		{"longest prefix covers a deep page", "https://other.test/a/b", "https://other.test/"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := PropertyCovering(properties, tc.site)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestPropertyCoveringPrefersTheLongestURLPrefix(t *testing.T) {
	properties := []Property{
		{SiteURL: "https://example.com/blog/", PermissionLevel: "siteOwner"},
		{SiteURL: "https://example.com/", PermissionLevel: "siteOwner"},
	}
	got, err := PropertyCovering(properties, "https://example.com/blog/post")
	if err != nil || got != "https://example.com/blog/" {
		t.Fatalf("got %q, %v", got, err)
	}
}

func TestPropertyCoveringPrefersADomainPropertyOverAMoreSpecificPrefix(t *testing.T) {
	properties := []Property{
		{SiteURL: "sc-domain:example.com", PermissionLevel: "siteOwner"},
		{SiteURL: "https://example.com/blog/", PermissionLevel: "siteOwner"},
	}
	got, err := PropertyCovering(properties, "https://example.com/blog/post")
	if err != nil || got != "sc-domain:example.com" {
		t.Fatalf("got %q, %v", got, err)
	}
}

func TestPropertyCoveringIgnoresUnverifiedProperties(t *testing.T) {
	properties := []Property{{SiteURL: "sc-domain:locked.test", PermissionLevel: "siteUnverifiedUser"}}
	_, err := PropertyCovering(properties, "https://locked.test")
	if err == nil || !strings.Contains(err.Error(), "add the service account") {
		t.Fatalf("expected a not-covered error, got %v", err)
	}
}

func TestPropertyCoveringRejectsALookalikeHost(t *testing.T) {
	properties := []Property{{SiteURL: "sc-domain:example.com", PermissionLevel: "siteOwner"}}
	if got, err := PropertyCovering(properties, "https://notexample.com"); err == nil {
		t.Fatalf("expected an error, got %q", got)
	}
}

func TestResolvePropertyReadsTheSitesListWithTheReadOnlyScope(t *testing.T) {
	f := newFakeGoogle(t)
	f.mux.HandleFunc("GET /webmasters/v3/sites", func(w http.ResponseWriter, r *http.Request) {
		if scope := f.scopeOf(r); scope != scopeReadOnly {
			http.Error(w, "wrong scope "+scope, http.StatusForbidden)
			return
		}
		writeJSON(w, map[string]any{"siteEntry": []map[string]string{
			{"siteUrl": "sc-domain:example.com", "permissionLevel": "siteOwner"},
		}})
	})

	got, err := f.client().ResolveProperty(context.Background(), "https://www.example.com")
	if err != nil || got != "sc-domain:example.com" {
		t.Fatalf("got %q, %v", got, err)
	}
}
