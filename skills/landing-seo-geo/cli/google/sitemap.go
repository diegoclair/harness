package google

import "context"

func (c *Client) SubmitSitemap(ctx context.Context, property, sitemapURL string) error {
	path := "/webmasters/v3/sites/" + pathParam(property) + "/sitemaps/" + pathParam(sitemapURL)
	return c.send(ctx, c.writer, "PUT", path, nil, nil)
}
