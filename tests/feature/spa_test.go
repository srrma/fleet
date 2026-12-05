package feature_test

import (
	"testing"

	"app/tests"
)

func TestSPAShellServesAtRoot(t *testing.T) {
	client := tests.New(t)

	client.Get("/").
		AssertOK().
		AssertSee(`<div id="root">`).
		AssertSee("<title>Fleet</title>")
}

func TestSPAShellServesClientRoutes(t *testing.T) {
	client := tests.New(t)

	for _, path := range []string{"/hosts", "/hosts/3", "/monitors", "/alerts", "/settings"} {
		client.Get(path).
			AssertOK().
			AssertSee(`<div id="root">`)
	}
}

func TestUnknownAPIPathStill404sJSON(t *testing.T) {
	client := tests.New(t)

	client.GetJSON("/api/does-not-exist").AssertStatus(404)
}
