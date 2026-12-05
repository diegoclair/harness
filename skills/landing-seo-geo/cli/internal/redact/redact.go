// Package redact keeps an API key that travels in a request's query string out of error messages.
package redact

import (
	"errors"
	"fmt"
	"net/url"
)

// net/http writes the whole request URL, key included, into the errors it returns.
func RequestURL(err error) error {
	var urlErr *url.Error
	if errors.As(err, &urlErr) {
		return fmt.Errorf("%s: %w", urlErr.Op, urlErr.Err)
	}
	return err
}
