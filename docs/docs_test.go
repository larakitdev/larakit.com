package docs

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestEditionsKeepTheNewestPatchOfEachMinor(t *testing.T) {
	got := Editions([]string{"v0.1.0", "v0.1.2", "v0.1.0-beta.1", "go/v0.1.0", "v0.2.0", "v0.10.1"})
	want := []Edition{{"0.10", "v0.10.1"}, {"0.2", "v0.2.0"}, {"0.1", "v0.1.2"}, {"main", "main"}}
	if len(got) != len(want) {
		t.Fatalf("got %v", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("got %v, want %v", got, want)
		}
	}
}

const page = "# Title\n\nIntro.\n\n## Setup\n\n```go\nfunc Go() {}\n```\n\n```rust\nfn rust() {}\n```\n\n```bash\nnpx larakit install\n```\n\nSee [tables](../resources/tables.md#sorting) and [protocol](../../protocol/README.md).\n"

func TestAPageShowsOneLanguage(t *testing.T) {
	p, err := Render(page, Location{Edition: "0.2", Ref: "v0.2.0", Locale: "en", Lang: "go", File: "getting-started/first-screen.md"})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(p.HTML, "Go") || strings.Contains(p.HTML, "rust()") || !strings.Contains(p.HTML, "npx") {
		t.Fatalf("wrong blocks in %s", p.HTML)
	}
	if strings.Contains(p.HTML, "<h1") {
		t.Fatal("the title should be left out")
	}
	if !strings.Contains(p.HTML, `href="/docs/0.2/go/resources/tables#sorting"`) {
		t.Fatalf("page link not rewritten: %s", p.HTML)
	}
	if !strings.Contains(p.HTML, `href="https://github.com/larakitdev/larakit/blob/v0.2.0/protocol/README.md"`) {
		t.Fatalf("outside link not rewritten: %s", p.HTML)
	}
	if len(p.Headings) != 1 || p.Headings[0].ID != "setup" {
		t.Fatalf("headings %v", p.Headings)
	}
}

func TestNavReadsTheReadme(t *testing.T) {
	nav := Nav("# Docs\n\n## Getting started\n\n- [Introduction](getting-started/introduction.md): what.\n- [Protocol](../protocol/README.md): json.\n", Location{Edition: "main", Ref: "main", Locale: "en", Lang: "go", File: "README.md"})
	if len(nav) != 1 || nav[0].Items[0].Page != "getting-started/introduction" || !strings.HasSuffix(nav[0].Items[1].Href, "/blob/main/protocol/README.md") {
		t.Fatalf("nav %+v", nav)
	}
}

func TestNavNestsSubPagesUnderTheirPage(t *testing.T) {
	readme := "# Docs\n\n## Tables\n\n" +
		"- [Overview](tables/overview.md): what.\n" +
		"- [Columns](tables/columns/overview.md): what.\n" +
		"  - [Text](tables/columns/text.md): what.\n" +
		"  - [Badge](tables/columns/badge.md): what.\n" +
		"      - [Deeper](tables/columns/deeper.md): what.\n" +
		"- [Filters](tables/filters.md): what.\n\n" +
		"## More\n\n" +
		"  - [Indented](more/indented.md): a list that starts indented.\n" +
		"  - [Protocol](../protocol/README.md): json.\n" +
		"\t- [Tabbed](more/tabbed.md): a sub-page.\n"
	nav := Nav(readme, Location{Edition: "main", Ref: "main", Locale: "en", Lang: "go", File: "README.md"})
	if len(nav) != 2 {
		t.Fatalf("groups %+v", nav)
	}
	tables := nav[0].Items
	if len(tables) != 3 || tables[0].Items != nil || tables[2].Page != "tables/filters" {
		t.Fatalf("tables %+v", tables)
	}
	columns := tables[1]
	if columns.Page != "tables/columns/overview" || len(columns.Items) != 3 ||
		columns.Items[0].Page != "tables/columns/text" || columns.Items[2].Page != "tables/columns/deeper" {
		t.Fatalf("columns %+v", columns)
	}
	more := nav[1].Items
	if len(more) != 2 || more[0].Page != "more/indented" || !strings.HasSuffix(more[1].Href, "/blob/main/protocol/README.md") ||
		len(more[1].Items) != 1 || more[1].Items[0].Page != "more/tabbed" {
		t.Fatalf("more %+v", more)
	}
}

func TestAFlatNavHasNoSubPages(t *testing.T) {
	readme := "## Getting started\n\n- [Introduction](getting-started/introduction.md)\n- [Installation](getting-started/installation.md)\n\n## Links\n\n- [GitHub](https://github.com/larakitdev/larakit)\n"
	nav := Nav(readme, Location{Edition: "v0.4.0", Ref: "v0.4.0", Locale: "tr", Lang: "rust", File: "tr/README.md"})
	if len(nav) != 2 || len(nav[0].Items) != 2 || nav[0].Items[1].Page != "getting-started/installation" {
		t.Fatalf("nav %+v", nav)
	}
	for _, g := range nav {
		for _, item := range g.Items {
			if item.Items != nil {
				t.Fatalf("%s has sub-pages %+v", item.Title, item.Items)
			}
		}
	}
	if nav[1].Items[0].Href != "https://github.com/larakitdev/larakit" {
		t.Fatalf("link out %+v", nav[1].Items[0])
	}
	if b, _ := json.Marshal(nav[0].Items[0]); strings.Contains(string(b), "items") {
		t.Fatalf("json %s", b)
	}
}

func TestNavSubPagesFollowTheLanguage(t *testing.T) {
	readme := "## Tables\n\n- [Columns](tables/columns.md)\n<!-- go -->\n  - [Go only](tables/go.md)\n<!-- /go -->\n<!-- rust -->\n  - [Rust only](tables/rust.md)\n<!-- /rust -->\n"
	for lang, want := range map[string]string{"go": "tables/go", "rust": "tables/rust"} {
		nav := Nav(readme, Location{Edition: "main", Ref: "main", Locale: "en", Lang: lang, File: "README.md"})
		if items := nav[0].Items[0].Items; len(items) != 1 || items[0].Page != want {
			t.Fatalf("%s: %+v", lang, nav)
		}
	}
}

const marked = "Intro.\n\n<!-- go -->\nIn `admin/admin.go`.\n\n| Go | table |\n<!-- /go -->\n<!-- rust -->\nIn `src/admin.rs`.\n<!-- /rust -->\n\nUse <!-- go -->`Panel()`<!-- /go --><!-- rust -->`panel()`<!-- /rust --> in a test.\n\n```bash\n<!-- go -->\ngo get x\n<!-- /go -->\n<!-- rust -->\ncargo add x\n<!-- /rust -->\n```\n"

func TestMarkedProseShowsOneLanguage(t *testing.T) {
	cases := map[string]string{
		"go":   "Intro.\n\nIn `admin/admin.go`.\n\n| Go | table |\n\nUse `Panel()` in a test.\n\n```bash\ngo get x\n```\n",
		"rust": "Intro.\n\nIn `src/admin.rs`.\n\nUse `panel()` in a test.\n\n```bash\ncargo add x\n```\n",
	}
	for lang, want := range cases {
		if got := ForLanguage(marked, lang); got != want {
			t.Errorf("%s:\n%q\nwant\n%q", lang, got, want)
		}
	}
}

func TestTheOtherLanguageNeverShows(t *testing.T) {
	cases := map[string]string{
		"a mark across lines":        "Use <!-- rust -->`cargo`\nand more<!-- /rust --> here.\n",
		"marks in any case":          "<!--RUST-->\ncargo\n<!-- /Rust -->\nhere\n",
		"a fence with more info":     "```rust,ignore\ncargo\n```\nhere\n",
		"a fence naming a language":  "```bash rust\ncargo add larakit\n```\nhere\n",
		"a longer fence":             "````rust\n```\ncargo\n```\n````\nhere\n",
		"a fence inside a mark":      "<!-- rust -->\n```toml\n<!-- go -->\ncargo\n```\n<!-- /rust -->\nhere\n",
		"a mark inside another mark": "<!-- rust -->\n<!-- rust -->\ncargo\n<!-- /rust -->\ncargo\n<!-- /rust -->\nhere\n",
		"a mark left open":           "here\n<!-- rust -->\ncargo\n",
	}
	for name, markdown := range cases {
		got := ForLanguage(markdown, "go")
		if strings.Contains(got, "cargo") || !strings.Contains(got, "here") {
			t.Errorf("%s: %q", name, got)
		}
	}
}

func TestCheckMarkersFindsMarksLeftOpen(t *testing.T) {
	got := CheckMarkers("<!-- go -->\nx\n<!-- /rust -->\n```bash\n<!-- rust -->\n```\n")
	if len(got) != 3 {
		t.Fatalf("got %q", got)
	}
}

func TestATranslatedPageLinksToItsLocale(t *testing.T) {
	markdown := "# Tablolar\n\nBkz. [formlar](forms.md#alanlar), [protokol](../../../protocol/README.md) ve ![x](../../images/a.png).\n\n## Sıralama\n\nBir `Text` sütunu.\n"
	p, err := Render(markdown, Location{Edition: "0.5", Ref: "v0.5.0", Locale: "tr", Lang: "rust", File: "tr/resources/tables.md"})
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`href="/tr/docs/0.5/rust/resources/forms#alanlar"`,
		`href="https://github.com/larakitdev/larakit/blob/v0.5.0/protocol/README.md"`,
		`src="https://raw.githubusercontent.com/larakitdev/larakit/v0.5.0/docs/images/a.png"`,
	} {
		if !strings.Contains(p.HTML, want) {
			t.Errorf("no %s in %s", want, p.HTML)
		}
	}
	if len(p.Sections) != 2 || p.Sections[1].Heading != "Sıralama" || p.Sections[1].Anchor != "sralama" || p.Sections[1].Text != "Bir Text sütunu." {
		t.Fatalf("sections %+v", p.Sections)
	}
}

func TestPagesKeepTheLocaleAndLeaveOutReadmeTranslations(t *testing.T) {
	pages := Pages(map[string][]byte{
		"README.md":             []byte("# Docs\n\n## Start\n\n- [Install](install.md)\n"),
		"install.md":            []byte("# Install\n"),
		"tr/install.md":         []byte("# Kurulum\n"),
		"readme/README.de.md":   []byte("# Larakit\n"),
		"tr/readme/README.x.md": []byte("# Larakit\n"),
	})
	var got []string
	for _, p := range pages {
		got = append(got, p.Locale+":"+p.Path+":"+p.Title)
	}
	if strings.Join(got, ",") != "en::Docs,en:install:Install,tr:install:Kurulum" {
		t.Fatalf("pages %v", got)
	}
	nav, search, err := Index(pages, Edition{Name: "0.5", Ref: "v0.5.0"}, "tr", "go")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(nav), `"page":"install"`) || !strings.Contains(string(search), `"t":"Kurulum"`) || !strings.Contains(string(search), `"t":"Docs"`) {
		t.Fatalf("nav %s\nsearch %s", nav, search)
	}
}

func TestGitHubAlertsBecomeBoxes(t *testing.T) {
	md := "# T\n\n> [!NOTE]\n> Larakit is in **beta**.\n\n> [!warning]\n>\n> Back up first.\n\n> [!NOTE] not an alert\n\n> Just a quote.\n"
	p, err := Render(md, Location{Edition: "main", Ref: "main", Locale: "tr", Lang: "go", File: "tr/a.md"})
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`<blockquote class="alert alert-note"><p class="alert-title">Not</p>` + "\n<p>Larakit is in <strong>beta</strong>.</p>",
		`<blockquote class="alert alert-warning"><p class="alert-title">Uyarı</p>` + "\n<p>Back up first.</p>",
		"<blockquote>\n<p>[!NOTE] not an alert</p>",
		"<blockquote>\n<p>Just a quote.</p>",
	} {
		if !strings.Contains(p.HTML, want) {
			t.Fatalf("missing %q in\n%s", want, p.HTML)
		}
	}
	if !strings.Contains(p.Sections[0].Text, "Not Larakit is in beta.") {
		t.Fatalf("search text: %q", p.Sections[0].Text)
	}
}

func TestTerminalBlocksShowEachPackageManager(t *testing.T) {
	code := "cd app\nnpx larakit@latest install --yes\nnpm install\nnpm install -g larakit\nnpm run build"
	md := "# T\n\n```bash\n" + code + "\n```\n\n```bash\ngo test ./...\n```\n"
	p, err := Render(md, Location{Edition: "main", Ref: "main", Locale: "en", Lang: "go", File: "a.md"})
	if err != nil {
		t.Fatal(err)
	}
	for m, want := range map[string]string{
		"npm":  "cd app\nnpx larakit@latest install --yes\nnpm install\nnpm install -g larakit\nnpm run build",
		"pnpm": "cd app\npnpm dlx larakit@latest install --yes\npnpm install\npnpm add -g larakit\npnpm run build",
		"bun":  "cd app\nbunx larakit@latest install --yes\nbun install\nbun add -g larakit\nbun run build",
	} {
		if got := managerVariants(code)[m]; got != want {
			t.Fatalf("%s:\n%s\nwant\n%s", m, got, want)
		}
		if !strings.Contains(p.HTML, `<div class="pm-code" data-pm="`+m+`">`) || !strings.Contains(p.HTML, `class="pm-tab" data-pm="`+m+`"`) {
			t.Fatalf("no %s tab in\n%s", m, p.HTML)
		}
	}
	if strings.Count(p.HTML, `class="pm-tabs"`) != 1 {
		t.Fatalf("a block without npm got tabs:\n%s", p.HTML)
	}
}

// A moved page goes straight to where it is now: no new address is an old one too.
func TestMovedPagesGoStraightToTheirNewAddress(t *testing.T) {
	for from, to := range Moved {
		if to == "" || to == from {
			t.Errorf("%q moves to %q", from, to)
		}
		if _, again := Moved[to]; again {
			t.Errorf("%q moves to %q, which moves again", from, to)
		}
	}
}
