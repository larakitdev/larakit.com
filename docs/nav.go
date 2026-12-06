package docs

import (
	"bufio"
	"path"
	"regexp"
	"strings"
)

// A Group is a heading of the docs menu and its links.
type Group struct {
	Name  string `json:"name"`
	Items []Item `json:"items"`
}

// An Item is a link of the menu: Page is a page of the docs, such as
// "resources/tables", or Href a link out of them.
type Item struct {
	Title string `json:"title"`
	Page  string `json:"page,omitempty"`
	Href  string `json:"href,omitempty"`
}

var navLink = regexp.MustCompile(`^\s*[-*]\s+\[([^\]]+)\]\(([^)]+)\)`)

// Nav reads the menu from a README for at.Lang: each "## " heading is a group,
// and each list item that starts with a link is one of its items.
func Nav(readme string, at Location) []Group {
	dir := path.Dir(at.File)
	var groups []Group
	sc := bufio.NewScanner(strings.NewReader(ForLanguage(readme, at.Lang)))
	for sc.Scan() {
		line := sc.Text()
		if name, ok := strings.CutPrefix(line, "## "); ok {
			groups = append(groups, Group{Name: strings.TrimSpace(name)})
			continue
		}
		m := navLink.FindStringSubmatch(line)
		if m == nil || len(groups) == 0 {
			continue
		}
		item := Item{Title: m[1]}
		if page, ok := pageOf(dir, m[2]); ok {
			_, item.Page = SplitLocale(page)
		} else {
			item.Href = outside(dir, m[2], at.Ref)
		}
		last := &groups[len(groups)-1]
		last.Items = append(last.Items, item)
	}
	return groups
}
