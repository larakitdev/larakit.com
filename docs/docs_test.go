package docs

import (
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
	p, err := Render(page, "0.2", "v0.2.0", "go", "getting-started/first-screen")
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
	nav := Nav("# Docs\n\n## Getting started\n\n- [Introduction](getting-started/introduction.md): what.\n- [Protocol](../protocol/README.md): json.\n", "main")
	if len(nav) != 1 || nav[0].Items[0].Page != "getting-started/introduction" || !strings.HasSuffix(nav[0].Items[1].Href, "/blob/main/protocol/README.md") {
		t.Fatalf("nav %+v", nav)
	}
}

const marked = "Intro.\n\n<!-- go -->\nIn `admin/admin.go`.\n\n| Go | table |\n<!-- /go -->\n<!-- rust -->\nIn `src/admin.rs`.\n<!-- /rust -->\n\nUse <!-- go -->`Panel()`<!-- /go --><!-- rust -->`panel()`<!-- /rust --> in a test.\n\n```bash\n<!-- go -->\n```\n"

func TestMarkedProseShowsOneLanguage(t *testing.T) {
	cases := map[string]string{
		"go":   "Intro.\n\nIn `admin/admin.go`.\n\n| Go | table |\n\nUse `Panel()` in a test.\n\n```bash\n<!-- go -->\n```\n",
		"rust": "Intro.\n\nIn `src/admin.rs`.\n\nUse `panel()` in a test.\n\n```bash\n<!-- go -->\n```\n",
	}
	for lang, want := range cases {
		if got := ForLanguage(marked, lang); got != want {
			t.Errorf("%s:\n%q\nwant\n%q", lang, got, want)
		}
	}
}
