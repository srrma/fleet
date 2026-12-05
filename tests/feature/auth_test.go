package feature_test

import (
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
	"app/tests"
)

func TestGuestSeesSetupRequired(t *testing.T) {
	client := tests.New(t)

	client.GetJSON("/api/auth/me").
		AssertOK().
		AssertJSON(map[string]any{"user": nil, "setup_required": true})
}

func TestSetupCreatesFirstUserAndLogsIn(t *testing.T) {
	client := tests.New(t)

	client.PostJSON("/api/auth/setup", map[string]any{
		"username": "operator",
		"password": "secret-password",
	}).
		AssertOK().
		AssertJSONPath("user.username", "operator").
		AssertJSONPathWhere("user.id", func(id int64) bool { return id > 0 }).
		AssertJSONMissingPath("setup_required")

	client.AssertDatabaseHas("users", db.Values{"username": "operator"})
	client.AssertDatabaseHas("audits", db.Values{"user": "operator", "action": "setup"})

	client.GetJSON("/api/auth/me").
		AssertOK().
		AssertJSONPath("user.username", "operator").
		AssertJSONPath("setup_required", false)

	client.PostJSON("/api/auth/setup", map[string]any{
		"username": "second",
		"password": "secret-password",
	}).AssertStatus(409)
}

func TestUsersCanLogIn(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.PostJSON("/api/auth/login", map[string]any{
		"username": user.Username,
		"password": "password",
	}).
		AssertOK().
		AssertJSONPath("user.username", user.Username).
		AssertAuthenticatedAs(&user)

	client.AssertDatabaseHas("audits", db.Values{"user": user.Username, "action": "login"})

	client.GetJSON("/api/auth/me").
		AssertOK().
		AssertJSONPath("user.username", user.Username).
		AssertJSONPath("setup_required", false)
}

func TestLoginRejectsBadPassword(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.PostJSON("/api/auth/login", map[string]any{
		"username": user.Username,
		"password": "not-the-password",
	}).
		AssertStatus(422).
		AssertGuest()

	client.AssertDatabaseHas("audits", db.Values{"user": user.Username, "action": "login.failed"})
}

func TestLoginRequiresCredentials(t *testing.T) {
	client := tests.New(t)

	client.PostJSON("/api/auth/login", map[string]any{}).
		AssertStatus(422).
		AssertGuest()
}

func TestUsersCanLogOut(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.PostJSON("/api/auth/login", map[string]any{
		"username": user.Username,
		"password": "password",
	}).AssertOK().AssertAuthenticatedAs(&user)

	client.PostJSON("/api/auth/logout", nil).
		AssertOK().
		AssertJSON(map[string]any{"ok": true}).
		AssertGuest()

	client.GetJSON("/api/health").AssertStatus(401)
}

func TestPasswordChangeRequiresAuth(t *testing.T) {
	client := tests.New(t)

	client.PostJSON("/api/auth/password", map[string]any{
		"current": "password",
		"next":    "new-secret-password",
	}).AssertStatus(401)
}

func TestUsersCanChangePassword(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).PostJSON("/api/auth/password", map[string]any{
		"current": "password",
		"next":    "new-secret-password",
	}).AssertOK().AssertJSON(map[string]any{"ok": true})

	client.AssertDatabaseHas("audits", db.Values{"user": user.Username, "action": "password"})

	phone := client.NewBrowser()
	phone.PostJSON("/api/auth/login", map[string]any{
		"username": user.Username,
		"password": "password",
	}).AssertStatus(422).AssertGuest()

	phone.PostJSON("/api/auth/login", map[string]any{
		"username": user.Username,
		"password": "new-secret-password",
	}).AssertOK().AssertAuthenticatedAs(&user)
}

func TestCrossOriginPasswordChangeIsRejected(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).WithHeader("Origin", "https://evil.example").
		PostJSON("/api/auth/password", map[string]any{
			"current": "password",
			"next":    "new-secret-password",
		}).
		AssertStatus(403)
}
