package auth

import (
	"errors"
	"log/slog"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/hash"
	"go.laravel.com/model"
	"go.laravel.com/rate"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type userView struct {
	ID       int64  `json:"id"`
	Username string `json:"username"`
}

type meResponse struct {
	User          *userView `json:"user"`
	SetupRequired bool      `json:"setup_required"`
}

type authResponse struct {
	User userView `json:"user"`
}

type okResponse struct {
	OK bool `json:"ok"`
}

func view(user *models.User) userView {
	return userView{ID: user.ID, Username: user.Username}
}

// Audit failures must never fail an auth action that already succeeded...
func audit(r *web.Request, user, action, target, detail string) {
	if err := actions.Record(r, user, action, target, detail, r.IP()); err != nil {
		slog.ErrorContext(r, "recording audit entry", "action", action, "error", err)
	}
}

func Me(r *web.Request) *web.Response {
	if user := models.CurrentUser(r); user != nil {
		v := view(user)
		return web.JSON(meResponse{User: &v})
	}

	count, err := model.Query[models.User]().Count(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(meResponse{SetupRequired: count == 0})
}

type setupForm struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func (f *setupForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Username, rule.Required, rule.Max(64)),
		rule.Field(&f.Password, rule.Required, rule.Min(8), hash.Password),
	)
}

func Setup(r *web.Request) *web.Response {
	count, err := model.Query[models.User]().Count(r)
	if err != nil {
		return web.Fail(err)
	}
	if count > 0 {
		return web.Abortf(409, "already set up")
	}

	form, err := r.Validate[setupForm]()
	if err != nil {
		return web.Fail(err)
	}

	hashed, err := hash.Make(r, form.Password)
	if err != nil {
		return web.Fail(err)
	}

	user := models.User{Username: form.Username, Password: hashed}
	if err := model.Create(r, &user); err != nil {
		return web.Fail(err)
	}

	if err := auth.Login(r, &user, false); err != nil {
		return web.Fail(err)
	}

	audit(r, user.Username, "setup", user.Username, "first operator account created")

	return web.JSON(authResponse{User: view(&user)})
}

type loginForm struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func (f *loginForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Username, rule.Required, rule.Max(64)),
		rule.Field(&f.Password, rule.Required),
	)
}

func Login(r *web.Request) *web.Response {
	form, err := r.Validate[loginForm]()
	if err != nil {
		return web.Fail(err)
	}

	limit := rate.PerMinute(5)
	key := "login:" + strings.ToLower(form.Username) + "|" + r.IP()

	if _, err := rate.Check(r, key, limit); err != nil {
		if tooMany, ok := errors.AsType[*rate.TooManyAttemptsError](err); ok {
			return web.Fail(tooMany.On("username", "Too many login attempts. Please try again later."))
		}

		return web.Fail(err)
	}

	user, err := auth.Validate[models.User](r, form.Username, form.Password)
	if err != nil {
		return web.Fail(err)
	}
	if user == nil {
		_ = rate.Hit(r, key, limit)
		audit(r, form.Username, "login.failed", form.Username, "bad credentials")

		return web.Invalid("username", "These credentials do not match our records.")
	}

	_ = rate.Clear(r, key)

	if err := auth.Login(r, user, false); err != nil {
		return web.Fail(err)
	}

	now := date.Now(r)
	user.LastLoginAt = &now
	if err := model.Save(r, user); err != nil {
		return web.Fail(err)
	}

	audit(r, user.Username, "login", user.Username, "signed in")

	return web.JSON(authResponse{User: view(user)})
}

func Logout(r *web.Request) *web.Response {
	if err := auth.Logout(r); err != nil {
		return web.Fail(err)
	}

	return web.JSON(okResponse{OK: true})
}

type updatePasswordForm struct {
	Current string `json:"current"`
	Next    string `json:"next"`
}

func (f *updatePasswordForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Current, rule.Required, auth.CurrentPassword),
		rule.Field(&f.Next, rule.Required, rule.Min(8), hash.Password),
	)
}

func UpdatePassword(r *web.Request) *web.Response {
	form, err := r.Validate[updatePasswordForm]()
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.UpdatePassword(r, form.Next); err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	audit(r, user.Username, "password", user.Username, "password changed")

	return web.JSON(okResponse{OK: true})
}
