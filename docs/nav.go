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
// "resources/tables", or Href a link out of them. Items are its sub-pages.
type Item struct {
	Title string `json:"title"`
	Page  string `json:"page,omitempty"`
	Href  string `json:"href,omitempty"`
	Items []Item `json:"items,omitempty"`
}

var navLink = regexp.MustCompile(`^([ \t]*)[-*]\s+\[([^\]]+)\]\(([^)]+)\)`)

// Nav reads the menu from a README for at.Lang: each "## " heading is a group,
// and each list item that starts with a link is one of its items. An item
// indented two or more spaces deeper than the item above it is one of that
// item's sub-pages; the menu has one level of them, so deeper items join it too.
func Nav(readme string, at Location) []Group {
	dir := path.Dir(at.File)
	var groups []Group
	top := 0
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
		item := Item{Title: m[2]}
		if page, ok := pageOf(dir, m[3]); ok {
			_, item.Page = SplitLocale(page)
		} else if isRelative(m[3]) {
			item.Href = outside(dir, m[3], at.Ref)
		} else {
			item.Href = m[3]
		}
		group := &groups[len(groups)-1]
		depth := indent(m[1])
		if n := len(group.Items); n > 0 && depth >= top+2 {
			parent := &group.Items[n-1]
			parent.Items = append(parent.Items, item)
			continue
		}
		top = depth
		group.Items = append(group.Items, item)
	}
	return groups
}

// indent is the width of a list item's leading space, a tab counting as four.
func indent(lead string) int {
	return len(lead) + 3*strings.Count(lead, "\t")
}
