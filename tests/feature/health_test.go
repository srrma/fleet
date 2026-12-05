package feature_test

import (
	"testing"

	"app/database/factories"
	"app/tests"
)

func TestHealthRequiresAuth(t *testing.T) {
	client := tests.New(t)

	client.GetJSON("/api/health").AssertStatus(401)
}

func TestHealthReportsVersionAndEngine(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).GetJSON("/api/health").
		AssertOK().
		AssertJSON(map[string]any{
			"ok":      true,
			"version": "0.1.0",
			"engine": map[string]any{
				"collecting": false,
				"checking":   false,
			},
		}).
		AssertJSONPathWhere("uptime", func(uptime int64) bool { return uptime >= 0 })
}
