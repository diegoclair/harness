package google

import (
	"context"
	"fmt"
	"net/url"
	"slices"
	"strings"
)

const domainPropertyPrefix = "sc-domain:"

// permissionUnverified is the level Search Console gives an account that cannot read the property.
const permissionUnverified = "siteUnverifiedUser"

type Property struct {
	SiteURL         string `json:"site_url"`
	PermissionLevel string `json:"permission_level"`
}

func (c *Client) Properties(ctx context.Context) ([]Property, error) {
	var resp struct {
		SiteEntry []struct {
			SiteURL         string `json:"siteUrl"`
			PermissionLevel string `json:"permissionLevel"`
		} `json:"siteEntry"`
	}
	if err := c.send(ctx, c.reader, "GET", "/webmasters/v3/sites", nil, &resp); err != nil {
		return nil, err
	}
	properties := make([]Property, 0, len(resp.SiteEntry))
	for _, entry := range resp.SiteEntry {
		properties = append(properties, Property{SiteURL: entry.SiteURL, PermissionLevel: entry.PermissionLevel})
	}
	return properties, nil
}

func (c *Client) ResolveProperty(ctx context.Context, site string) (string, error) {
	properties, err := c.Properties(ctx)
	if err != nil {
		return "", err
	}
	return PropertyCovering(properties, site)
}

// A domain property wins over a URL-prefix one because it holds every protocol and subdomain.
func PropertyCovering(properties []Property, site string) (string, error) {
	readable := readableSites(properties)
	if slices.Contains(readable, site) {
		return site, nil
	}
	parsed, err := url.Parse(site)
	if err != nil || parsed.Host == "" {
		return "", fmt.Errorf("site %q is neither a Search Console property nor an absolute URL", site)
	}
	if property, ok := domainPropertyCovering(readable, strings.ToLower(parsed.Hostname())); ok {
		return property, nil
	}
	if parsed.Path == "" {
		site += "/"
	}
	if property, ok := longestPrefixCovering(readable, site); ok {
		return property, nil
	}
	listed := "none"
	if len(readable) > 0 {
		listed = strings.Join(readable, ", ")
	}
	return "", fmt.Errorf("no Search Console property this service account can read covers %s (readable: %s); add the service account's e-mail as a user on the property",
		site, listed)
}

func readableSites(properties []Property) []string {
	readable := make([]string, 0, len(properties))
	for _, p := range properties {
		if p.PermissionLevel != permissionUnverified {
			readable = append(readable, p.SiteURL)
		}
	}
	return readable
}

func domainPropertyCovering(sites []string, host string) (string, bool) {
	for _, site := range sites {
		domain, ok := strings.CutPrefix(site, domainPropertyPrefix)
		if ok && (host == domain || strings.HasSuffix(host, "."+domain)) {
			return site, true
		}
	}
	return "", false
}

func longestPrefixCovering(sites []string, pageURL string) (string, bool) {
	best := ""
	for _, site := range sites {
		if !strings.HasPrefix(site, domainPropertyPrefix) && strings.HasPrefix(pageURL, site) && len(site) > len(best) {
			best = site
		}
	}
	return best, best != ""
}
