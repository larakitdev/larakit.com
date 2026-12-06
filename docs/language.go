package docs

import (
	"fmt"
	"regexp"
	"strings"
)

// Languages are the languages a page can be shown in.
var Languages = []string{"go", "rust"}

// aliases are the names a fenced code block may give each language.
var aliases = map[string]string{
	"go": "go", "golang": "go", "gomod": "go", "go-mod": "go",
	"rust": "rust", "rs": "rust",
}

// marker is a language marker, such as <!-- go --> or <!-- /rust -->.
var marker = regexp.MustCompile(`(?i)<!--\s*(/?)\s*(go|rust)\s*-->`)

// ForLanguage keeps what lang shows and drops what only the other languages
// show, so a page reads as Go only or Rust only. A fenced code block whose info
// names a language (```go, ```rust,ignore or ```bash rust) belongs to it and is
// kept or dropped whole; other blocks, such as bash or json, stay. Prose that
// fits one language is marked, on lines of its own (also inside a block that
// is not Go or Rust) or within a line, and a mark may span lines:
//
//	<!-- go -->
//	Text for Go.
//	<!-- /go -->
//	in <!-- go -->`admin/admin.go`<!-- /go --><!-- rust -->`src/admin.rs`<!-- /rust -->
//
// What is marked for another language never shows, even when its mark is
// left open: the rest of the page is then dropped.
func ForLanguage(markdown, lang string) string {
	f := filter{lang: lang}
	var out strings.Builder
	for _, line := range strings.SplitAfter(markdown, "\n") {
		out.WriteString(f.line(line))
	}
	return out.String()
}

type filter struct {
	lang string
	// hidden counts the open marks of other languages.
	hidden int
	// fence is the opening run of the fenced block the filter is in, such
	// as ``` or ~~~~, and fenceLang the language the block belongs to.
	fence, fenceLang string
}

func (f *filter) line(line string) string {
	trimmed := strings.TrimSpace(line)

	if f.fence != "" {
		if closes(trimmed, f.fence) {
			visible := f.hidden == 0 && f.shows(f.fenceLang)
			f.fence, f.fenceLang = "", ""
			return when(visible, line)
		}
		if f.fenceLang == "" && f.mark(trimmed) {
			return ""
		}
		return when(f.hidden == 0 && f.shows(f.fenceLang), line)
	}

	if run, info, ok := opens(trimmed); ok {
		f.fence, f.fenceLang = run, fenceLanguage(info)
		return when(f.hidden == 0 && f.shows(f.fenceLang), line)
	}
	if f.mark(trimmed) {
		return ""
	}
	if !marker.MatchString(line) {
		return when(f.hidden == 0, line)
	}

	body, newline := strings.CutSuffix(line, "\n")
	var out strings.Builder
	rest := body
	for {
		loc := marker.FindStringSubmatchIndex(rest)
		if loc == nil {
			if f.hidden == 0 {
				out.WriteString(rest)
			}
			break
		}
		if f.hidden == 0 {
			out.WriteString(rest[:loc[0]])
		}
		f.apply(strings.ToLower(rest[loc[4]:loc[5]]), loc[3] > loc[2])
		rest = rest[loc[1]:]
	}
	if strings.TrimSpace(out.String()) == "" {
		return ""
	}
	if newline {
		out.WriteString("\n")
	}
	return out.String()
}

// mark applies a line that is only a marker, and reports whether it was one.
func (f *filter) mark(trimmed string) bool {
	m := marker.FindStringSubmatch(trimmed)
	if m == nil || m[0] != trimmed {
		return false
	}
	f.apply(strings.ToLower(m[2]), m[1] == "/")
	return true
}

func (f *filter) apply(name string, closing bool) {
	if name == f.lang {
		return
	}
	if !closing {
		f.hidden++
	} else if f.hidden > 0 {
		f.hidden--
	}
}

func (f *filter) shows(lang string) bool {
	return lang == "" || lang == f.lang
}

func when(ok bool, line string) string {
	if ok {
		return line
	}
	return ""
}

// opens reads the opening line of a fenced code block: its run of backticks or
// tildes, and its info.
func opens(trimmed string) (run, info string, ok bool) {
	if !strings.HasPrefix(trimmed, "```") && !strings.HasPrefix(trimmed, "~~~") {
		return "", "", false
	}
	n := len(trimmed) - len(strings.TrimLeft(trimmed, trimmed[:1]))
	info = trimmed[n:]
	if trimmed[0] == '`' && strings.Contains(info, "`") {
		return "", "", false
	}
	return trimmed[:n], info, true
}

func closes(trimmed, run string) bool {
	return strings.HasPrefix(trimmed, run) && strings.Trim(trimmed, run[:1]) == ""
}

var infoWord = regexp.MustCompile(`[A-Za-z0-9_+-]+`)

// fenceLanguage is the language a code block's info names, such as "rust" for
// "rust,ignore" or "bash rust", or "" when it names none.
func fenceLanguage(info string) string {
	for _, word := range infoWord.FindAllString(info, -1) {
		if lang, ok := aliases[strings.ToLower(word)]; ok {
			return lang
		}
	}
	return ""
}

// CheckMarkers reports the language marks of a page that are left open or
// close nothing.
func CheckMarkers(markdown string) []string {
	var problems []string
	type open struct {
		name string
		line int
	}
	var stack []open
	fence := ""
	for i, line := range strings.Split(markdown, "\n") {
		trimmed := strings.TrimSpace(line)
		if fence != "" {
			if closes(trimmed, fence) {
				fence = ""
				continue
			}
			if m := marker.FindStringSubmatch(trimmed); m == nil || m[0] != trimmed {
				continue
			}
		} else if run, _, ok := opens(trimmed); ok {
			fence = run
			continue
		}
		for _, m := range marker.FindAllStringSubmatch(line, -1) {
			name := strings.ToLower(m[2])
			if m[1] == "" {
				stack = append(stack, open{name, i + 1})
				continue
			}
			if len(stack) == 0 || stack[len(stack)-1].name != name {
				problems = append(problems, fmt.Sprintf("line %d: <!-- /%s --> closes nothing", i+1, name))
				continue
			}
			stack = stack[:len(stack)-1]
		}
	}
	for _, o := range stack {
		problems = append(problems, fmt.Sprintf("line %d: <!-- %s --> is never closed", o.line, o.name))
	}
	return problems
}
