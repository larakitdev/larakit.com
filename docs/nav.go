package docs

import (
	"bufio"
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

// Nav reads the menu from docs/README.md: each "## " heading is a group, and
// each list item that starts with a link is one of its items.
func Nav(readme, ref string) []Group {
	var groups []Group
	sc := bufio.NewScanner(strings.NewReader(readme))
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
		if page, ok := pageOf("", m[2]); ok {
			item.Page = page
		} else {
			item.Href = outside("", m[2], ref)
		}
		last := &groups[len(groups)-1]
		last.Items = append(last.Items, item)
	}
	return groups
}
