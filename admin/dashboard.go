package admin

import (
	"context"
	"fmt"
	"time"

	larakit "github.com/larakitdev/larakit-go"
	"go.laravel.com/model"

	"app/models"
	"app/site"
)

// Dashboard is the panel's first page: what waits for the team, and how the
// directory grows.
func Dashboard() []*larakit.Widget {
	return []*larakit.Widget{
		larakit.Stats("overview", "Overview", overview),
		larakit.ColumnChart("sent", "Plugins sent, last 8 weeks", sentPerWeek).Link("All plugins", "catalog"),
		larakit.List("waiting", "Waiting for review", 6,
			func(_ context.Context, q *model.Builder[models.Plugin]) *model.Builder[models.Plugin] {
				return q.WhereEq("status", "pending").OrderBy("created_at")
			},
			larakit.TextColumn("name").Label("Plugin").Description("summary").Limit(50),
			larakit.TextColumn("author").Label("Developer"),
			larakit.TextColumn("created_at").Label("Sent").Since(),
		).Screen("catalog").Empty("Nothing waits for review."),
		larakit.List("newest", "Newest developers", 6,
			func(_ context.Context, q *model.Builder[models.User]) *model.Builder[models.User] {
				return q.WhereNotNull("provider_id").OrderByDesc("created_at")
			},
			larakit.ImageColumn("avatar").Label("").Round().Size(28),
			larakit.TextColumn("name").Label("Developer").Description("github_login"),
			larakit.TextColumn("created_at").Label("Joined").Since(),
		).Screen("developers").Empty("Nobody has signed in with GitHub yet."),
	}
}

func overview(ctx context.Context) ([]larakit.Stat, error) {
	var failed error
	count := func(q interface {
		Count(context.Context) (int, error)
	}) int {
		n, err := q.Count(ctx)
		if err != nil {
			failed = err
		}
		return n
	}
	weekAgo := time.Now().AddDate(0, 0, -7)
	waiting := count(model.Query[models.Plugin]().WhereEq("status", "pending"))
	listed := count(model.Query[models.Plugin]().WhereEq("status", "approved"))
	aiReady := count(model.Query[models.Plugin]().WhereEq("status", "approved").WhereEq("ai_ready", true))
	developers := count(model.Query[models.User]().WhereNotNull("provider_id"))
	joined := count(model.Query[models.User]().WhereNotNull("provider_id").Where("created_at", ">=", weekAgo))
	posts := count(model.Query[models.Post]().WhereEq("status", "published"))
	version, err := site.Version(ctx)
	if err != nil {
		return nil, err
	}
	if failed != nil {
		return nil, failed
	}

	waitingNote, waitingColor := "Nothing to review", "success"
	if waiting > 0 {
		waitingNote, waitingColor = "Open the queue", "warning"
	}
	return []larakit.Stat{
		{Label: "Waiting for review", Value: waiting, Note: waitingNote, Color: waitingColor, Icon: "clock", Href: "catalog?tab=pending"},
		{Label: "Listed plugins", Value: listed, Note: fmt.Sprintf("%d AI-ready", aiReady), Icon: "package", Screen: "catalog"},
		{Label: "Developers", Value: developers, Note: fmt.Sprintf("%d joined this week", joined), Color: "info", Icon: "users", Screen: "developers"},
		{Label: "Blog posts", Value: posts, Note: "Larakit v" + version, Icon: "file", Screen: "posts"},
	}, nil
}

func sentPerWeek(ctx context.Context) ([]larakit.Point, error) {
	const weeks = 8
	start := time.Now().Truncate(24*time.Hour).AddDate(0, 0, -7*weeks)
	plugins, err := model.Query[models.Plugin]().Where("created_at", ">=", start).Get(ctx)
	if err != nil {
		return nil, err
	}
	points := make([]larakit.Point, weeks)
	for i := range points {
		points[i].Label = start.AddDate(0, 0, 7*i).Format("Jan 2")
	}
	for _, p := range plugins {
		if i := int(p.CreatedAt.Sub(start).Hours() / (24 * 7)); i >= 0 && i < weeks {
			points[i].Value++
		}
	}
	return points, nil
}
