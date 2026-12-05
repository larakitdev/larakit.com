package migrations

import (
	"context"

	"go.laravel.com/db"
)

// Before developers, every user was made with user:create to run the panel.
// Only those have a password, so they stay on the team.
func keepTheTeamInThePanel(ctx context.Context) error {
	_, err := db.Table("users").WhereNotNull("password").Update(ctx, db.Values{"is_admin": true})
	return err
}
