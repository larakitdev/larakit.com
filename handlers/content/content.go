// Package content shows the blog and the pages written in the panel.
package content

import (
	"bytes"
	"net/http"
	"strings"
	"time"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

// Markdown turns what the panel stores into HTML. Raw HTML is escaped.
var markdown = goldmark.New(
	goldmark.WithExtensions(extension.GFM),
	goldmark.WithParserOptions(parser.WithAutoHeadingID()),
)

func render(text string) (string, error) {
	var out bytes.Buffer
	err := markdown.Convert([]byte(text), &out)
	return out.String(), err
}

// A PostCard is what the blog list shows of a post.
type PostCard struct {
	Slug        string    `json:"slug"`
	Title       string    `json:"title"`
	Excerpt     string    `json:"excerpt"`
	PublishedAt time.Time `json:"publishedAt"`
}

func published(r *web.Request) *model.Builder[models.Post] {
	return model.Query[models.Post]().
		WhereEq("status", "published").
		WhereNotNull("published_at").
		Where("published_at", "<=", date.Now(r))
}

func Blog(r *web.Request) *web.Response {
	posts, err := published(r).OrderByDesc("published_at").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	cards := make([]PostCard, len(posts))
	for i, p := range posts {
		cards[i] = PostCard{p.Slug, p.Title, p.Excerpt, *p.PublishedAt}
	}
	return inertia.Render("Blog/Index", inertia.Props{"posts": cards})
}

func Post(r *web.Request) *web.Response {
	p, err := published(r).WhereEq("slug", r.PathValue("post")).First(r)
	if err != nil {
		return web.Fail(err)
	}
	html, err := render(p.Body)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Blog/Show", inertia.Props{
		"post": PostCard{p.Slug, p.Title, p.Excerpt, *p.PublishedAt},
		"html": html,
	})
}

// Page shows a published page at /{page}. It runs after the routes and the
// files in public/, so a page never hides either. Anything else is a 404.
func Page(r *web.Request) *web.Response {
	slug := r.PathValue("fallback")
	if r.Method != http.MethodGet || slug == "" || strings.Contains(slug, "/") {
		return web.Abort(http.StatusNotFound)
	}
	p, err := model.Query[models.Page]().WhereEq("published", true).WhereEq("slug", slug).First(r)
	if err != nil {
		return web.Fail(err)
	}
	html, err := render(p.Body)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Page", inertia.Props{"title": p.Title, "html": html})
}
