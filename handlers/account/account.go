// Package account is the page where developers send their plugins and see
// what became of them.
package account

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"regexp"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/site"
)

// A Sent plugin is one of the developer's plugins, as the account page lists it.
type Sent struct {
	Slug      string    `json:"slug"`
	Name      string    `json:"name"`
	Summary   string    `json:"summary"`
	Version   string    `json:"version"`
	Status    string    `json:"status"`
	Repo      string    `json:"repository"`
	CreatedAt time.Time `json:"createdAt"`
}

func Show(r *web.Request) *web.Response {
	settings, err := site.Settings(r)
	if err != nil {
		return web.Fail(err)
	}
	props := inertia.Props{"submissionsOpen": settings.SubmissionsOpen, "plugins": []Sent{}}
	user := models.CurrentUser(r)
	if user == nil {
		return inertia.Render("Account", props)
	}
	list, err := model.Query[models.Plugin]().WhereEq("user_id", user.ID).Latest("created_at").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	sent := make([]Sent, len(list))
	for i, p := range list {
		sent[i] = Sent{p.Slug, p.Name, p.Summary, p.Version, p.Status, p.Repository, p.CreatedAt}
	}
	props["plugins"] = sent
	return inertia.Render("Account", props)
}

// Submission is the form a developer fills in. The rest comes from the
// plugin's larakit.json and README.md in the repository.
type Submission struct {
	Repository string `json:"repository"`
	Folder     string `json:"folder"`
	Summary    string `json:"summary"`
	GoModule   string `json:"go_module"`
	RustCrate  string `json:"rust_crate"`
}

var repoURL = regexp.MustCompile(`^https://github\.com/([A-Za-z0-9-]+)/([A-Za-z0-9._-]+?)(?:\.git)?/?$`)

func (f *Submission) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Repository, rule.Required, rule.Max(200),
			rule.Regex(repoURL.String()).Message("Give the address of a GitHub repository, such as https://github.com/you/larakit-stars.")),
		rule.Field(&f.Folder, rule.Max(120), rule.Regex(`^[A-Za-z0-9._/-]*$`).Message("The folder may only hold letters, digits, dots, dashes and slashes.")),
		rule.Field(&f.Summary, rule.Required, rule.Max(160)),
		rule.Field(&f.GoModule, rule.Max(200)),
		rule.Field(&f.RustCrate, rule.Max(80)),
	)
}

// Manifest is the part of larakit.json the directory reads.
type Manifest struct {
	ID        string   `json:"id"`
	Name      string   `json:"name"`
	Version   string   `json:"version"`
	Languages []string `json:"languages"`
	Columns   []string `json:"columns"`
	Fields    []string `json:"fields"`
	Widgets   []string `json:"widgets"`
	Pages     []string `json:"pages"`
	Bars      []string `json:"bars"`
	AI        any      `json:"ai"`
}

var pluginID = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,59}$`)

// Brings says in words what the plugin adds to a panel.
func (m Manifest) Brings() string {
	var parts []string
	for _, kind := range []struct {
		names     []string
		one, many string
	}{
		{m.Columns, "a column", "columns"}, {m.Fields, "a field", "fields"}, {m.Widgets, "a widget", "widgets"},
		{m.Pages, "a page", "pages"}, {m.Bars, "a bar", "bars"},
	} {
		switch len(kind.names) {
		case 0:
		case 1:
			parts = append(parts, kind.one)
		default:
			parts = append(parts, fmt.Sprintf("%d %s", len(kind.names), kind.many))
		}
	}
	return strings.Join(parts, ", ")
}

// Store takes a plugin in. It waits for the team to list it. Sending the same
// plugin again refreshes it from the repository and puts it back in the queue.
func Store(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user == nil {
		return web.Redirect("/account")
	}
	if user.BannedAt != nil {
		return web.Invalid("repository", "This account may not send plugins.")
	}
	settings, err := site.Settings(r)
	if err != nil {
		return web.Fail(err)
	}
	if !settings.SubmissionsOpen {
		return web.Invalid("repository", "The directory takes no new plugins right now.")
	}
	form, err := r.Validate[Submission]()
	if err != nil {
		return web.Fail(err)
	}
	match := repoURL.FindStringSubmatch(strings.TrimSpace(form.Repository))
	owner, repo := match[1], match[2]
	folder := strings.Trim(form.Folder, "/")
	if strings.Contains(folder, "..") {
		return web.Invalid("folder", "The folder may not climb out of the repository.")
	}

	raw, err := fetch(r, owner, repo, folder, "larakit.json")
	if errors.Is(err, errMissing) {
		return web.Invalid("repository", "There is no larakit.json in "+where(owner, repo, folder)+". A plugin needs one.")
	}
	if err != nil {
		return web.Invalid("repository", "GitHub did not answer. Please try again in a minute.")
	}
	var manifest Manifest
	if err := json.Unmarshal(raw, &manifest); err != nil {
		return web.Invalid("repository", "larakit.json is not valid JSON: "+err.Error())
	}
	if !pluginID.MatchString(manifest.ID) || manifest.Name == "" {
		return web.Invalid("repository", "larakit.json needs an id (lowercase letters, digits and dashes) and a name.")
	}
	readme, err := fetch(r, owner, repo, folder, "README.md")
	if err != nil && !errors.Is(err, errMissing) {
		return web.Invalid("repository", "GitHub did not answer. Please try again in a minute.")
	}

	repository := "https://github.com/" + owner + "/" + repo
	if folder != "" {
		repository += "/tree/HEAD/" + folder
	}
	var note *string
	if login := user.Login(); !strings.EqualFold(owner, login) {
		text := fmt.Sprintf("The repository belongs to %s, and was sent by %s.", owner, cmp.Or(login, user.Email))
		note = &text
	}

	err = db.Transaction(r, func(ctx context.Context) error {
		p, err := model.Query[models.Plugin]().WhereEq("slug", manifest.ID).First(ctx)
		switch {
		case db.IsNotFound(err):
			p = models.Plugin{Slug: manifest.ID, UserID: &user.ID}
		case err != nil:
			return err
		case p.UserID == nil || *p.UserID != user.ID:
			return errTaken
		}
		p.Name, p.Summary, p.Description = manifest.Name, form.Summary, string(readme)
		p.Author = cmp.Or(user.Login(), user.Name)
		p.Repository, p.GoModule, p.RustCrate = repository, form.GoModule, form.RustCrate
		p.Brings, p.Version, p.AIReady = manifest.Brings(), manifest.Version, manifest.AI != nil
		p.Manifest, p.Note, p.Status = string(raw), note, "pending"
		if p.ID == 0 {
			return model.Create(ctx, &p)
		}
		return model.Save(ctx, &p)
	})
	if errors.Is(err, errTaken) {
		return web.Invalid("repository", "Another developer already sent a plugin with the id \""+manifest.ID+"\". Choose another id in larakit.json.")
	}
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "status", manifest.Name+" is in. We will look at it soon.")
	return web.Redirect("/account")
}

var (
	errMissing = errors.New("account: file not found")
	errTaken   = errors.New("account: plugin id taken")
)

func where(owner, repo, folder string) string {
	if folder == "" {
		return owner + "/" + repo
	}
	return owner + "/" + repo + "/" + folder
}

var client = &http.Client{Timeout: 10 * time.Second}

// fetch reads a file of the default branch from raw.githubusercontent.com.
// PLUGINS_RAW_BASE points somewhere else in tests.
func fetch(ctx context.Context, owner, repo, folder, name string) ([]byte, error) {
	base := cmp.Or(os.Getenv("PLUGINS_RAW_BASE"), "https://raw.githubusercontent.com")
	path := name
	if folder != "" {
		path = folder + "/" + name
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+"/"+owner+"/"+repo+"/HEAD/"+path, nil)
	if err != nil {
		return nil, err
	}
	res, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode == http.StatusNotFound {
		return nil, errMissing
	}
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("account: %s answered %s", req.URL, res.Status)
	}
	return io.ReadAll(io.LimitReader(res.Body, 512<<10))
}

// Logout signs anyone out and goes home.
func Logout(r *web.Request) *web.Response {
	if err := auth.Logout(r); err != nil {
		return web.Fail(err)
	}
	return web.Redirect("/")
}
