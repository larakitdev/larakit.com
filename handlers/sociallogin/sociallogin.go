// Package sociallogin signs developers in with GitHub.
package sociallogin

import (
	"cmp"
	"context"
	"errors"

	"go.laravel.com/auth"
	"go.laravel.com/auth/social"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Redirect(r *web.Request) *web.Response {
	return social.Redirect(r, social.GitHub)
}

func Callback(r *web.Request) *web.Response {
	profile, err := social.User(r, social.GitHub)
	if errors.Is(err, social.ErrDenied) {
		return web.Redirect("/plugins")
	}
	if err != nil {
		return web.Fail(err)
	}
	user, err := developer(r, profile)
	if err != nil {
		return web.Fail(err)
	}
	if user.BannedAt != nil {
		inertia.Flash(r, "status", "This account may not send plugins.")
		return web.Redirect("/plugins")
	}
	if err := auth.Login(r, user, true); err != nil {
		return web.Fail(err)
	}
	return auth.RedirectIntended("/account")
}

// developer finds the user of a GitHub account by its ID, which stays the
// same when they rename the account, or creates one. Their name, username and
// picture are refreshed on every sign-in.
func developer(ctx context.Context, profile *social.Profile) (*models.User, error) {
	values := db.Values{
		"name":         cmp.Or(profile.Name, profile.Nickname),
		"github_login": profile.Nickname,
		"avatar":       profile.Avatar,
	}
	user, err := model.Query[models.User]().
		WhereEq("provider", profile.Provider).
		WhereEq("provider_id", profile.ID).
		First(ctx)
	if err == nil {
		return &user, model.Update(ctx, &user, values)
	}
	if !db.IsNotFound(err) {
		return nil, err
	}
	now := date.Now(ctx)
	login, avatar := profile.Nickname, profile.Avatar
	user = models.User{
		Name:        cmp.Or(profile.Name, profile.Nickname),
		Email:       cmp.Or(profile.VerifiedEmail(), profile.Nickname+"@users.noreply.github.com"),
		Provider:    &profile.Provider,
		ProviderID:  &profile.ID,
		GitHubLogin: &login,
		Avatar:      &avatar,
	}
	if profile.VerifiedEmail() != "" {
		user.EmailVerifiedAt = &now
	}
	return &user, model.Create(ctx, &user)
}
