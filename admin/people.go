package admin

import (
	"context"

	larakit "github.com/larakitdev/larakit-go"
	"github.com/larakitdev/larakit-go/action"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// Developers are the people who signed in with GitHub to send plugins.
func Developers() *larakit.Resource[models.User] {
	return larakit.For[models.User]("developers", "Developers").Icon("users").Group("Plugins").
		Query(func(_ context.Context, q *model.Builder[models.User]) *model.Builder[models.User] {
			return q.WhereNotNull("provider_id")
		}).
		Columns(
			larakit.Image("avatar", "").Round().Size(32),
			larakit.Text("name", "Developer").Sortable().Searchable().Description("github_login"),
			larakit.Text("email", "Email").Searchable().Copyable(),
			larakit.Bool("is_admin", "Team"),
			larakit.Text("banned_at", "Banned").Since().Placeholder("—"),
			larakit.Text("created_at", "Joined").Since().Sortable(),
		).
		DefaultSort("-created_at").
		Filters(
			larakit.ToggleFilter("banned", "Banned", func(_ context.Context, q *model.Builder[models.User]) *model.Builder[models.User] {
				return q.WhereNotNull("banned_at")
			}),
		).
		Actions(
			action.New("ban", "Ban", ban).Icon("lock").Danger().
				Confirm("They can no longer sign in or send plugins, and their plugins leave the site.").
				Authorize(func(ctx context.Context, u *models.User) bool { return u.BannedAt == nil && !isSelf(ctx, u) }),
			action.New("unban", "Let back in", func(ctx context.Context, u *models.User) (string, error) {
				return "They can sign in again. Their plugins wait for review.", model.Update(ctx, u, db.Values{"banned_at": nil})
			}).Icon("check").
				Authorize(func(_ context.Context, u *models.User) bool { return u.BannedAt != nil }),
			action.New("admin", "Add to team", func(ctx context.Context, u *models.User) (string, error) {
				return u.Name + " can open the panel now.", model.Update(ctx, u, db.Values{"is_admin": true})
			}).Icon("shield").InMenu().
				Confirm("They will be able to open this panel and change everything in it.").
				Authorize(func(_ context.Context, u *models.User) bool { return !u.IsAdmin && u.BannedAt == nil }),
		)
}

// ban shuts a developer out. Their listed plugins go back to waiting, so the
// team can look at them again.
func ban(ctx context.Context, u *models.User) (string, error) {
	err := db.Transaction(ctx, func(ctx context.Context) error {
		now := date.Now(ctx)
		if err := model.Update(ctx, u, db.Values{"banned_at": now, "is_admin": false}); err != nil {
			return err
		}
		_, err := db.Table("plugins").WhereEq("user_id", u.ID).WhereEq("status", "approved").
			Update(ctx, db.Values{"status": "pending", "updated_at": now})
		return err
	})
	return u.Name + " is banned.", err
}

// Team are the people who may open the panel. New members are added from
// Developers, or with the user:create command.
func Team() *larakit.Resource[models.User] {
	return larakit.For[models.User]("team", "Team").Icon("shield").Group("Settings").
		Query(func(_ context.Context, q *model.Builder[models.User]) *model.Builder[models.User] {
			return q.WhereEq("is_admin", true)
		}).
		Columns(
			larakit.Image("avatar", "").Round().Size(32),
			larakit.Text("name", "Name").Sortable().Searchable(),
			larakit.Text("email", "Email").Searchable().Copyable(),
			larakit.Text("created_at", "Since").Date().Sortable(),
		).
		DefaultSort("name").
		Actions(
			action.New("remove", "Remove from team", func(ctx context.Context, u *models.User) (string, error) {
				return u.Name + " can no longer open the panel.", model.Update(ctx, u, db.Values{"is_admin": false})
			}).Icon("x").Danger().Confirm("They will no longer be able to open this panel.").
				Authorize(func(ctx context.Context, u *models.User) bool { return !isSelf(ctx, u) }),
		)
}

func isSelf(ctx context.Context, u *models.User) bool {
	me := models.CurrentUser(ctx)
	return me != nil && me.ID == u.ID
}

