package login

import (
	"errors"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/rate"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

func Show(r *web.Request) *web.Response {
	return inertia.Render("Login")
}

type Credentials struct {
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
	Remember bool   `json:"remember"`
}

func (f *Credentials) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.Password, rule.Required),
	)
}

// Store signs in. Five wrong tries in a minute wait for the next minute.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Credentials]()
	if err != nil {
		return web.Fail(err)
	}
	limit := rate.PerMinute(5)
	key := "login:" + strings.ToLower(form.Email) + "|" + r.IPNetwork()
	if _, err := rate.Check(r, key, limit); err != nil {
		if tooMany, ok := errors.AsType[*rate.TooManyAttemptsError](err); ok {
			return web.Fail(tooMany.On("email", "Too many tries. Please wait a minute."))
		}
		return web.Fail(err)
	}
	if err := auth.Attempt(r, form.Email, form.Password, form.Remember); err != nil {
		_ = rate.Hit(r, key, limit)
		return web.Fail(err)
	}
	_ = rate.Clear(r, key)
	// The password form is for the team. Developers sign in with GitHub.
	if u := models.CurrentUser(r); u == nil || !u.IsAdmin || u.BannedAt != nil {
		_ = auth.Logout(r)
		return web.Invalid("email", "This account cannot open the panel.")
	}
	// The panel is not an Inertia page, so the browser loads it in full.
	return inertia.Location("/admin")
}
