package admin

import (
	"context"
	"strings"

	larakit "github.com/larakitdev/larakit-go"
	"github.com/larakitdev/larakit-go/action"
	"go.laravel.com/model"

	"app/docs"
	"app/models"
)

// Editions are the versions of the docs, read from the Larakit repository's
// tags. They update on their own every ten minutes; Sync now does it at once.
func Editions() *larakit.Resource[models.DocEdition] {
	return larakit.For[models.DocEdition]("editions", "Docs").Icon("book").Group("Content").
		Columns(
			larakit.TextColumn("name").Label("Edition"),
			larakit.TextColumn("ref").Label("Read from").Badge().Colors(map[string]string{"main": "warning"}),
			larakit.TextColumn("updated_at").Label("Read").Since(),
		).
		Query(func(_ context.Context, q *model.Builder[models.DocEdition]) *model.Builder[models.DocEdition] {
			return q.OrderBy("position")
		}).
		Empty("No docs yet", "Sync now reads them from GitHub.").
		HeaderActions(
			action.New("sync", "Sync now", func(ctx context.Context, _ *larakit.None) (string, error) {
				done, err := docs.Sync(ctx, docs.NewGitHub())
				if err != nil {
					return "", err
				}
				if len(done) == 0 {
					return "The docs were already up to date.", nil
				}
				return "Read " + strings.Join(done, ", ") + ".", nil
			}).Icon("refresh").Color("primary"),
		)
}
