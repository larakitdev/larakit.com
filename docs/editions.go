// Package docs reads the Larakit documentation from the docs/ folder of the
// Larakit repository, one edition per minor release plus main, and renders a
// page for Go or for Rust.
package docs

import (
	"cmp"
	"fmt"
	"regexp"
	"slices"
	"strconv"
)

// Main is the edition read from the main branch: what is not released yet.
const Main = "main"

// KeepMinors is how many released minor versions the site keeps.
const KeepMinors = 5

// An Edition is a version of the docs and the git ref it is read from.
type Edition struct {
	Name string // "0.2", or "main"
	Ref  string // "v0.2.0", or "main"
}

var stable = regexp.MustCompile(`^v(\d+)\.(\d+)\.(\d+)$`)

// Editions picks the editions from the repository's tags: the newest patch of
// each of the newest minor versions, newest first, then main. Pre-releases
// (v0.1.0-beta.1) and tags of a single language (go/v0.1.0) are left out.
func Editions(tags []string) []Edition {
	type version struct{ major, minor, patch int }
	newest := map[[2]int]version{}
	for _, tag := range tags {
		m := stable.FindStringSubmatch(tag)
		if m == nil {
			continue
		}
		v := version{atoi(m[1]), atoi(m[2]), atoi(m[3])}
		key := [2]int{v.major, v.minor}
		if have, ok := newest[key]; !ok || v.patch > have.patch {
			newest[key] = v
		}
	}
	list := make([]version, 0, len(newest))
	for _, v := range newest {
		list = append(list, v)
	}
	slices.SortFunc(list, func(a, b version) int {
		return cmp.Or(cmp.Compare(b.major, a.major), cmp.Compare(b.minor, a.minor))
	})
	if len(list) > KeepMinors {
		list = list[:KeepMinors]
	}
	editions := make([]Edition, 0, len(list)+1)
	for _, v := range list {
		editions = append(editions, Edition{
			Name: fmt.Sprintf("%d.%d", v.major, v.minor),
			Ref:  fmt.Sprintf("v%d.%d.%d", v.major, v.minor, v.patch),
		})
	}
	return append(editions, Edition{Name: Main, Ref: "main"})
}

func atoi(s string) int {
	n, _ := strconv.Atoi(s)
	return n
}
