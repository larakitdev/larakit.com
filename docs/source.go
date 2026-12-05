package docs

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path"
	"strings"
)

// Repository is where the docs come from.
const Repository = "larakitdev/larakit"

// A Source gives the repository's tags and the docs/ folder at a ref.
type Source interface {
	Tags(ctx context.Context) ([]string, error)
	// Files returns the files under docs/ at ref, keyed by their path inside
	// docs/, such as "getting-started/installation.md".
	Files(ctx context.Context, ref string) (map[string][]byte, error)
}

// GitHub reads the repository over GitHub's API. GITHUB_TOKEN, when set, lifts
// the limit of 60 requests an hour for callers without one.
type GitHub struct {
	API      string // https://api.github.com
	Codeload string // https://codeload.github.com
	Token    string
	Client   *http.Client
}

func NewGitHub() *GitHub {
	return &GitHub{
		API:      env("DOCS_GITHUB_API", "https://api.github.com"),
		Codeload: env("DOCS_GITHUB_CODELOAD", "https://codeload.github.com"),
		Token:    os.Getenv("GITHUB_TOKEN"),
		Client:   http.DefaultClient,
	}
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func (g *GitHub) get(ctx context.Context, url string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "larakit.com docs")
	if g.Token != "" {
		req.Header.Set("Authorization", "Bearer "+g.Token)
	}
	res, err := g.Client.Do(req)
	if err != nil {
		return nil, err
	}
	if res.StatusCode != http.StatusOK {
		res.Body.Close()
		return nil, fmt.Errorf("docs: GET %s: %s", url, res.Status)
	}
	return res, nil
}

func (g *GitHub) Tags(ctx context.Context) ([]string, error) {
	var tags []string
	for page := 1; page <= 10; page++ {
		res, err := g.get(ctx, fmt.Sprintf("%s/repos/%s/tags?per_page=100&page=%d", g.API, Repository, page))
		if err != nil {
			return nil, err
		}
		var list []struct {
			Name string `json:"name"`
		}
		err = json.NewDecoder(res.Body).Decode(&list)
		res.Body.Close()
		if err != nil {
			return nil, err
		}
		for _, t := range list {
			tags = append(tags, t.Name)
		}
		if len(list) < 100 {
			break
		}
	}
	return tags, nil
}

func (g *GitHub) Files(ctx context.Context, ref string) (map[string][]byte, error) {
	res, err := g.get(ctx, fmt.Sprintf("%s/%s/tar.gz/%s", g.Codeload, Repository, ref))
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	return docsFromTarball(res.Body)
}

// docsFromTarball keeps the files under docs/ of a GitHub tarball, whose
// paths all start with one folder named after the repository and commit.
func docsFromTarball(r io.Reader) (map[string][]byte, error) {
	gz, err := gzip.NewReader(r)
	if err != nil {
		return nil, err
	}
	files := map[string][]byte{}
	tr := tar.NewReader(gz)
	for {
		h, err := tr.Next()
		if err == io.EOF {
			return files, nil
		}
		if err != nil {
			return nil, err
		}
		if h.Typeflag != tar.TypeReg {
			continue
		}
		_, rest, ok := strings.Cut(h.Name, "/")
		if !ok || !strings.HasPrefix(rest, "docs/") || !strings.HasSuffix(rest, ".md") {
			continue
		}
		name := path.Clean(strings.TrimPrefix(rest, "docs/"))
		if strings.HasPrefix(name, "..") {
			continue
		}
		body, err := io.ReadAll(io.LimitReader(tr, 2<<20))
		if err != nil {
			return nil, err
		}
		files[name] = body
	}
}

// Local reads a clone of the repository on this machine with git, for working
// on the site without GitHub: docs:sync --from=../larakit.
type Local struct {
	Dir string
}

func (l Local) Tags(ctx context.Context) ([]string, error) {
	out, err := exec.CommandContext(ctx, "git", "-C", l.Dir, "tag").Output()
	if err != nil {
		return nil, err
	}
	return strings.Fields(string(out)), nil
}

func (l Local) Files(ctx context.Context, ref string) (map[string][]byte, error) {
	if ref == "main" {
		ref = "HEAD"
	}
	archive := exec.CommandContext(ctx, "git", "-C", l.Dir, "archive", "--format=tar.gz", "--prefix=larakit/", ref, "docs")
	out, err := archive.Output()
	if err != nil {
		return nil, fmt.Errorf("git archive %s: %w", ref, err)
	}
	return docsFromTarball(bytes.NewReader(out))
}
