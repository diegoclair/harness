module github.com/diegoclair/harness/skills/landing-seo-geo/cli

go 1.26.3

require github.com/diegoclair/harness/pkg/release v0.0.0-00010101000000-000000000000

require (
	cloud.google.com/go/compute/metadata v0.3.0 // indirect
	golang.org/x/oauth2 v0.38.0
)

replace github.com/diegoclair/harness/pkg/release => ../../../pkg/release
