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

// Languages are the languages a page can be shown in.
var Languages = []string{"go", "rust"}

// ForLanguage keeps the code blocks of lang and drops those of the other
// languages, so a page shows only Go or only Rust. Blocks of anything else,
// such as bash or json, stay.
func ForLanguage(markdown, lang string) string {
	var out strings.Builder
	var fence string
	skip := false
	for _, line := range strings.SplitAfter(markdown, "\n") {
		trimmed := strings.TrimSpace(line)
		if fence == "" {
			if strings.HasPrefix(trimmed, "```") || strings.HasPrefix(trimmed, "~~~") {
				fence = trimmed[:3]
				info := strings.Fields(strings.TrimLeft(trimmed, "`~"))
				skip = len(info) > 0 && isLanguage(info[0]) && info[0] != lang
			}
			if !skip {
				out.WriteString(line)
			}
			continue
		}
		if !skip {
			out.WriteString(line)
		}
		if strings.HasPrefix(trimmed, fence) && strings.Trim(trimmed, fence[:1]) == "" {
			fence, skip = "", false
		}
	}
	return out.String()
}

func isLanguage(name string) bool {
	for _, l := range Languages {
		if l == name {
			return true
		}
	}
	return false
}

// A Heading is an entry of a page's "On this page" list.
type Heading struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Level int    `json:"level"`
}

// Page is a rendered page.
type Page struct {
	HTML     string
	Headings []Heading
}

// Render turns a page of edition (read from ref) into HTML for lang. Links to
// other pages point at their address on the site; links out of docs/ and
// images point at GitHub.
func Render(markdown, edition, ref, lang, pagePath string) (Page, error) {
	md := goldmark.New(
		goldmark.WithExtensions(extension.GFM),
		goldmark.WithParserOptions(
			parser.WithAutoHeadingID(),
			parser.WithASTTransformers(util.Prioritized(&links{edition: edition, ref: ref, lang: lang, dir: path.Dir(pagePath + ".md")}, 100)),
		),
		goldmark.WithRendererOptions(renderer.WithNodeRenderers(util.Prioritized(&codeBlocks{}, 100))),
	)
	source := []byte(ForLanguage(markdown, lang))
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
			id, _ := h.AttributeString("id")
			headings = append(headings, Heading{ID: fmt.Sprint(string(id.([]byte))), Title: string(h.Text(source)), Level: h.Level})
		}
		return ast.WalkSkipChildren, nil
	})

	if title != nil {
		// The page shows its title itself.
		title.Parent().RemoveChild(title.Parent(), title)
	}

	var buf bytes.Buffer
	if err := md.Renderer().Render(&buf, source, doc); err != nil {
		return Page{}, err
	}
	return Page{HTML: buf.String(), Headings: headings}, nil
}

// links points the links and images of a page where they work on the site.
type links struct {
	edition, ref, lang, dir string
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
				url := fmt.Sprintf("/docs/%s/%s", l.edition, l.lang)
				if target != "" {
					url += "/" + target
				}
				if anchor != "" {
					url += "#" + anchor
				}
				n.Destination = []byte(url)
			} else if isRelative(dest) {
				n.Destination = []byte(outside(l.dir, dest, l.ref))
			}
		case *ast.Image:
			if dest := string(n.Destination); isRelative(dest) {
				n.Destination = []byte(fmt.Sprintf("https://raw.githubusercontent.com/%s/%s/%s",
					Repository, l.ref, path.Join("docs", l.dir, dest)))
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

// codeBlocks draws a fenced code block as an editor: a bar with the language,
// line numbers and highlighted code.
type codeBlocks struct{}

func (c *codeBlocks) RegisterFuncs(reg renderer.NodeRendererFuncRegisterer) {
	reg.Register(ast.KindFencedCodeBlock, c.render)
}

var labels = map[string]string{
	"go": "Go", "rust": "Rust", "bash": "Terminal", "sh": "Terminal", "json": "JSON",
	"js": "JavaScript", "css": "CSS", "text": "Text",
}

var formatter = chromahtml.New(chromahtml.WithClasses(true), chromahtml.WithLineNumbers(true),
	chromahtml.LineNumbersInTable(true), chromahtml.ClassPrefix("hl-"))

func (c *codeBlocks) render(w util.BufWriter, source []byte, node ast.Node, entering bool) (ast.WalkStatus, error) {
	if !entering {
		return ast.WalkContinue, nil
	}
	n := node.(*ast.FencedCodeBlock)
	lang := string(n.Language(source))
	var code bytes.Buffer
	for i := 0; i < n.Lines().Len(); i++ {
		line := n.Lines().At(i)
		code.Write(line.Value(source))
	}
	label := labels[lang]
	if label == "" {
		label = cmpOr(lang, "Code")
	}
	fmt.Fprintf(w, `<div class="editor"><div class="editor-bar">%s</div>`, html.EscapeString(label))
	lexer := lexers.Get(lang)
	if lexer == nil {
		lexer = lexers.Fallback
	}
	tokens, err := chroma.Coalesce(lexer).Tokenise(nil, strings.TrimRight(code.String(), "\n"))
	if err == nil {
		err = formatter.Format(w, styles.Fallback, tokens)
	}
	if err != nil {
		fmt.Fprintf(w, "<pre>%s</pre>", html.EscapeString(code.String()))
	}
	_, _ = w.WriteString("</div>\n")
	return ast.WalkSkipChildren, nil
}
