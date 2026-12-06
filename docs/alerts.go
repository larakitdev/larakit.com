package docs

import (
	"bytes"
	"regexp"
	"strings"

	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
)

var alertMarker = regexp.MustCompile(`^\[!(?i)(note|tip|important|warning|caution)\]$`)

// alerts turns GitHub's alert quotes, a quote whose first line is
// "[!NOTE]", into boxes with a title in the page's locale.
type alerts struct {
	locale string
}

func (a *alerts) Transform(doc *ast.Document, reader text.Reader, _ parser.Context) {
	source := reader.Source()
	_ = ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		quote, ok := n.(*ast.Blockquote)
		if !entering || !ok {
			return ast.WalkContinue, nil
		}
		p, ok := quote.FirstChild().(*ast.Paragraph)
		if !ok || p.Lines().Len() == 0 {
			return ast.WalkContinue, nil
		}
		line := p.Lines().At(0)
		m := alertMarker.FindSubmatch(bytes.TrimSpace(line.Value(source)))
		if m == nil {
			return ast.WalkContinue, nil
		}
		kind := strings.ToLower(string(m[1]))

		for c := p.FirstChild(); c != nil; {
			next := c.NextSibling()
			t, ok := c.(*ast.Text)
			if !ok || t.Segment.Start >= line.Stop {
				break
			}
			p.RemoveChild(p, c)
			c = next
		}
		if p.FirstChild() == nil {
			quote.RemoveChild(quote, p)
		}

		title := ast.NewParagraph()
		title.SetAttributeString("class", []byte("alert-title"))
		title.AppendChild(title, ast.NewString([]byte(Chrome(a.locale).Alerts[kind])))
		quote.InsertBefore(quote, quote.FirstChild(), title)
		quote.SetAttributeString("class", []byte("alert alert-"+kind))
		return ast.WalkSkipChildren, nil
	})
}
