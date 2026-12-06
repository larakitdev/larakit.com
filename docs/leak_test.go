package docs

import (
	"html"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// leaks are what must never show on a page of the other language.
var leaks = map[string][]*regexp.Regexp{
	"go":   {regexp.MustCompile(`(?i)\bcargo\b`), regexp.MustCompile(`Cargo\.toml`), regexp.MustCompile(`larakit::`), regexp.MustCompile(`\w\.rs\b`)},
	"rust": {regexp.MustCompile(`\bgo get\b`), regexp.MustCompile(`\bgo\.mod\b`), regexp.MustCompile(`\bfunc\s`), regexp.MustCompile(`\w\.go\b`)},
}

var tag = regexp.MustCompile(`<[^>]*>`)

// TestTheRealDocsShowOneLanguage renders every page of the Larakit docs (a
// clone next to this one, or LARAKIT_DOCS) in every locale for Go and for
// Rust, and fails when the other language shows.
func TestTheRealDocsShowOneLanguage(t *testing.T) {
	dir := cmpOr(os.Getenv("LARAKIT_DOCS"), filepath.Join("..", "..", "larakit", "docs"))
	files := map[string][]byte{}
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(p, ".md") {
			return err
		}
		body, err := os.ReadFile(p)
		rel, _ := filepath.Rel(dir, p)
		files[filepath.ToSlash(rel)] = body
		return err
	})
	if os.IsNotExist(err) {
		t.Skipf("no docs at %s: set LARAKIT_DOCS", dir)
	}
	if err != nil {
		t.Fatal(err)
	}

	pages := Pages(files)
	for _, p := range pages {
		for _, problem := range CheckMarkers(p.Body) {
			t.Errorf("%s: %s", p.File, problem)
		}
	}
	edition := Edition{Name: "main", Ref: "main"}
	for _, locale := range Locales {
		for _, lang := range Languages {
			other := map[string]string{"go": "rust", "rust": "go"}[lang]
			nav, search, err := Index(pages, edition, locale, lang)
			if err != nil {
				t.Fatal(err)
			}
			check(t, locale+"/"+lang+" menu", lang, string(nav))
			if locale == DefaultLocale || hasLocale(pages, locale) {
				check(t, locale+"/"+lang+" search index", lang, string(search))
			}
			for _, p := range pages {
				if p.Locale != locale {
					// A page shown in place of a missing translation is checked in English.
					continue
				}
				out, err := Render(p.Body, Location{Edition: edition.Name, Ref: edition.Ref, Locale: locale, Lang: lang, File: p.File})
				if err != nil {
					t.Fatal(err)
				}
				where := p.File + " (" + lang + ")"
				if n := strings.Count(out.HTML, `data-for="`+other+`"`); n > 0 {
					t.Errorf("%s: %d %s code blocks", where, n, other)
				}
				check(t, where, lang, p.Title+"\n"+html.UnescapeString(tag.ReplaceAllString(out.HTML, " ")))
			}
		}
	}
}

func check(t *testing.T, where, lang, text string) {
	t.Helper()
	for _, leak := range leaks[lang] {
		for _, loc := range leak.FindAllStringIndex(text, 3) {
			from, to := max(loc[0]-50, 0), min(loc[1]+50, len(text))
			t.Errorf("%s: %q in %q", where, text[loc[0]:loc[1]], strings.Join(strings.Fields(text[from:to]), " "))
		}
	}
}

func hasLocale(pages []SourcePage, locale string) bool {
	for _, p := range pages {
		if p.Locale == locale {
			return true
		}
	}
	return false
}
