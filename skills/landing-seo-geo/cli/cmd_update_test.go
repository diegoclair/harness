package main

import (
	"net/http"
	"strings"
	"testing"
)

func releasesAPI(tag string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.URL.Path, "/repos/diegoclair/harness/releases") {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.Write([]byte(`[{"tag_name":"jira-v9.9.9"},{"tag_name":"` + tag + `"}]`))
	}
}

func TestUpdateCheckReportsAnAvailableRelease(t *testing.T) {
	isolateConfig(t)
	r := runCLI(t, releasesAPI("seo-v99.0.0"), "update", "--check")
	if r.code != exitUpdateAvailable || !strings.Contains(r.stdout, "seo-v99.0.0") {
		t.Errorf("%+v", r)
	}
}

func TestUpdateWhenCurrentSaysSo(t *testing.T) {
	isolateConfig(t)
	r := runCLI(t, releasesAPI("seo-"+version), "update")
	if r.code != exitOK || !strings.Contains(r.stdout, "up to date") {
		t.Errorf("%+v", r)
	}
}

func TestUpdateRejectsAnUnknownFlag(t *testing.T) {
	isolateConfig(t)
	if r := runCLI(t, nil, "update", "--frob"); r.code != exitUsage {
		t.Errorf("%+v", r)
	}
}
