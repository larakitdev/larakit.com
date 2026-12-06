package docs

import (
	"bytes"
	"fmt"
	"html"
	"path"
	"strings"

	"github.com/alecthomas/chroma/v2"
	chromahtml "github.com/alecthomas/chroma/v2/formatters/html"
	"github.com/alecthomas/chroma/v2/lexers"
	"github.com/alecthomas/chroma/v2/styles"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/renderer"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
)

// A Heading is an entry of a page's "On this page" list.
type Heading struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Level int    `json:"level"`
}

// A Section is the text under one heading of a page, for search. The text
// before the first heading has no heading.
type Section struct {
	Heading string `json:"h,omitempty"`
	Anchor  string `json:"a,omitempty"`
	Text    string `json:"x"`
}

// Page is a rendered page.
type Page struct {
	HTML     string
	Headings []Heading
	Sections []Section
}

// A Location says where a page is read and shown.
type Location struct {
	Edition string // "0.5", or "main"
	Ref     string // "v0.5.0", or "main"
	Locale  string // the docs language it is shown in, such as "tr"
	Lang    string // "go" or "rust"
	File    string // the file inside docs/, such as "tr/resources/tables.md"
}

// Render turns a page into HTML for at.Lang. Links to other pages point at
// their address on the site in at.Locale; links out of docs/ and images point
// at GitHub.
func Render(markdown string, at Location) (Page, error) {
	md := goldmark.New(
		goldmark.WithExtensions(extension.GFM),
		goldmark.WithParserOptions(
			parser.WithAutoHeadingID(),
			parser.WithASTTransformers(util.Prioritized(&links{at: at, dir: path.Dir(at.File)}, 100),
				util.Prioritized(&alerts{locale: at.Locale}, 100)),
		),
		goldmark.WithRendererOptions(renderer.WithNodeRenderers(util.Prioritized(&codeBlocks{locale: at.Locale}, 100))),
	)
	source := []byte(ForLanguage(markdown, at.Lang))
	doc := md.Parser().Parse(text.NewReader(source))

	var headings []Heading
	var title ast.Node
	_ = ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		h, ok := n.(*ast.Heading)
		if !entering || !ok {
			return ast.WalkContinue, nil
		}
		if h.Level == 1 && title == nil {
			title = h
			return ast.WalkSkipChildren, nil
		}
		if h.Level == 2 || h.Level == 3 {
			headings = append(headings, Heading{ID: headingID(h), Title: plain(h, source), Level: h.Level})
		}
		return ast.WalkSkipChildren, nil
	})
	sections := sectionsOf(doc, source)

	if title != nil {
		// The page shows its title itself.
		title.Parent().RemoveChild(title.Parent(), title)
	}

	var buf bytes.Buffer
	if err := md.Renderer().Render(&buf, source, doc); err != nil {
		return Page{}, err
	}
	return Page{HTML: buf.String(), Headings: headings, Sections: sections}, nil
}

func headingID(h *ast.Heading) string {
	id, _ := h.AttributeString("id")
	b, _ := id.([]byte)
	return string(b)
}

// sectionsOf splits a page's prose at its h2 and h3 headings. Code blocks are
// left out: they would make the search index large and match too much.
func sectionsOf(doc ast.Node, source []byte) []Section {
	var sections []Section
	current := Section{}
	var text strings.Builder
	flush := func() {
		current.Text = strings.Join(strings.Fields(text.String()), " ")
		if current.Text != "" || current.Heading != "" {
			sections = append(sections, current)
		}
		text.Reset()
	}
	for n := doc.FirstChild(); n != nil; n = n.NextSibling() {
		switch n := n.(type) {
		case *ast.Heading:
			if n.Level == 1 {
				continue
			}
			if n.Level <= 3 {
				flush()
				current = Section{Heading: plain(n, source), Anchor: headingID(n)}
				continue
			}
		case *ast.FencedCodeBlock, *ast.CodeBlock, *ast.HTMLBlock, *ast.ThematicBreak:
			continue
		}
		text.WriteString(plain(n, source))
		text.WriteString(" ")
	}
	flush()
	return sections
}

// plain is the text of a node, without its markup.
func plain(node ast.Node, source []byte) string {
	var b strings.Builder
	_ = ast.Walk(node, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			if n.Type() == ast.TypeBlock {
				b.WriteString(" ")
			}
			return ast.WalkContinue, nil
		}
		switch n := n.(type) {
		case *ast.FencedCodeBlock, *ast.CodeBlock, *ast.HTMLBlock, *ast.RawHTML:
			return ast.WalkSkipChildren, nil
		case *ast.Text:
			b.Write(n.Segment.Value(source))
			if n.SoftLineBreak() || n.HardLineBreak() {
				b.WriteString(" ")
			}
		case *ast.String:
			b.Write(n.Value)
		case *ast.AutoLink:
			b.Write(n.Label(source))
		}
		return ast.WalkContinue, nil
	})
	return strings.TrimSpace(b.String())
}

// links points the links and images of a page where they work on the site.
type links struct {
	at  Location
	dir string
}

func (l *links) Transform(doc *ast.Document, _ text.Reader, _ parser.Context) {
	_ = ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		switch n := n.(type) {
		case *ast.Link:
			dest := string(n.Destination)
			if page, ok := pageOf(l.dir, dest); ok {
				target, anchor, _ := strings.Cut(page, "#")
				_, target = SplitLocale(target)
				url := URL(l.at.Locale, l.at.Edition, l.at.Lang, target)
				if anchor != "" {
					url += "#" + anchor
				}
				n.Destination = []byte(url)
			} else if isRelative(dest) {
				n.Destination = []byte(outside(l.dir, dest, l.at.Ref))
			}
		case *ast.Image:
			if dest := string(n.Destination); isRelative(dest) {
				n.Destination = []byte(fmt.Sprintf("https://raw.githubusercontent.com/%s/%s/%s",
					Repository, l.at.Ref, path.Join("docs", l.dir, dest)))
			}
		}
		return ast.WalkContinue, nil
	})
}

func isRelative(dest string) bool {
	return dest != "" && !strings.Contains(dest, "://") && !strings.HasPrefix(dest, "#") &&
		!strings.HasPrefix(dest, "/") && !strings.HasPrefix(dest, "mailto:")
}

// pageOf resolves a relative link to a Markdown file inside docs/ to the
// page's path, such as "resources/tables#sorting". It reports false for any
// other link.
func pageOf(dir, dest string) (string, bool) {
	if !isRelative(dest) {
		return "", false
	}
	file, anchor, _ := strings.Cut(dest, "#")
	if !strings.HasSuffix(file, ".md") {
		return "", false
	}
	full := path.Join(dir, file)
	if full == ".." || strings.HasPrefix(full, "../") {
		return "", false
	}
	page := strings.TrimSuffix(strings.TrimSuffix(full, ".md"), "README")
	page = strings.TrimSuffix(page, "/")
	if anchor != "" {
		page += "#" + anchor
	}
	return page, true
}

// outside is the GitHub address of a relative link that leaves docs/.
func outside(dir, dest, ref string) string {
	return fmt.Sprintf("https://github.com/%s/blob/%s/%s", Repository, ref, path.Join("docs", dir, dest))
}

// codeBlocks draws a fenced code block as an editor: a bar with the language
// and a copy button, line numbers and highlighted code.
type codeBlocks struct {
	locale string
}

func (c *codeBlocks) RegisterFuncs(reg renderer.NodeRendererFuncRegisterer) {
	reg.Register(ast.KindFencedCodeBlock, c.render)
}

var labels = map[string]string{
	"go": "Go", "rust": "Rust", "bash": "Terminal", "sh": "Terminal", "shell": "Terminal", "console": "Terminal",
	"json": "JSON", "js": "JavaScript", "ts": "TypeScript", "tsx": "TSX", "css": "CSS", "toml": "TOML", "text": "Text",
}

// copyIcons are the copy button's two faces: two sheets, and a check mark once copied.
const copyIcons = `<svg class="copy-icon" aria-hidden="true" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.4">` +
	`<rect x="5.5" y="5.5" width="8" height="8" rx="1.5"/><path d="M10.5 3.5v-.5A1.5 1.5 0 0 0 9 1.5H4A1.5 1.5 0 0 0 2.5 3v5A1.5 1.5 0 0 0 4 9.5h.5"/></svg>` +
	`<svg class="copied-icon" aria-hidden="true" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.8">` +
	`<path d="m3.5 8.5 3 3 6-7" stroke-linecap="round" stroke-linejoin="round"/></svg>`

var formatter = chromahtml.New(chromahtml.WithClasses(true), chromahtml.WithLineNumbers(true),
	chromahtml.LineNumbersInTable(true), chromahtml.ClassPrefix("hl-"))

func (c *codeBlocks) render(w util.BufWriter, source []byte, node ast.Node, entering bool) (ast.WalkStatus, error) {
	if !entering {
		return ast.WalkContinue, nil
	}
	n := node.(*ast.FencedCodeBlock)
	info := ""
	if n.Info != nil {
		info = string(n.Info.Value(source))
	}
	lang, owner := "", fenceLanguage(info)
	if first := infoWord.FindString(info); first != "" {
		lang = cmpOr(aliases[strings.ToLower(first)], strings.ToLower(first))
	}
	var code bytes.Buffer
	for i := 0; i < n.Lines().Len(); i++ {
		line := n.Lines().At(i)
		code.Write(line.Value(source))
	}
	label := labels[lang]
	if label == "" {
		label = cmpOr(lang, "Code")
	}
	var variants map[string]string
	if label == "Terminal" {
		variants = managerVariants(strings.TrimRight(code.String(), "\n"))
	}
	head := `<span>` + html.EscapeString(label) + `</span>`
	if variants != nil {
		// A command that runs npm or npx is shown for each package manager; the page shows the one the reader picked.
		var tabs strings.Builder
		for _, m := range Managers {
			fmt.Fprintf(&tabs, `<button type="button" class="pm-tab" data-pm="%s">%[1]s</button>`, m)
		}
		head = `<span class="pm-tabs" role="group" aria-label="` + html.EscapeString(label) + `">` + tabs.String() + `</span>`
	}
	words := Chrome(c.locale)
	fmt.Fprintf(w, `<div class="editor" data-lang="%s" data-for="%s"><div class="editor-bar">%s`+
		`<button type="button" class="copy-code" aria-label="%[4]s" title="%[4]s" data-done="%[5]s">`+copyIcons+
		`<span class="copy-status" aria-live="polite"></span></button></div>`,
		html.EscapeString(lang), owner, head,
		html.EscapeString(words.CopyCode), html.EscapeString(words.Copied))
	if variants == nil {
		highlight(w, lang, code.String())
	} else {
		for _, m := range Managers {
			fmt.Fprintf(w, `<div class="pm-code" data-pm="%s">`, m)
			highlight(w, lang, variants[m])
			_, _ = w.WriteString("</div>")
		}
	}
	_, _ = w.WriteString("</div>\n")
	return ast.WalkSkipChildren, nil
}

// highlight writes code with its colors and line numbers.
func highlight(w util.BufWriter, lang, code string) {
	lexer := lexers.Get(lang)
	if lexer == nil {
		lexer = lexers.Fallback
	}
	tokens, err := chroma.Coalesce(lexer).Tokenise(nil, strings.TrimRight(code, "\n"))
	if err == nil {
		err = formatter.Format(w, styles.Fallback, tokens)
	}
	if err != nil {
		fmt.Fprintf(w, "<pre>%s</pre>", html.EscapeString(code))
	}
}
