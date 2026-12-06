package docs

import "strings"

// DefaultLocale is the language the docs are written in first, at the top of
// docs/. Every other locale is a folder of its own, such as docs/tr/, with the
// same file paths; a page it lacks is shown in English.
const DefaultLocale = "en"

// Locales are the languages the docs are read in.
var Locales = []string{DefaultLocale, "tr"}

// IsLocale reports whether name is one of Locales.
func IsLocale(name string) bool {
	for _, l := range Locales {
		if l == name {
			return true
		}
	}
	return false
}

// SplitLocale splits the locale off a path inside docs/: "tr/resources/tables"
// is ("tr", "resources/tables"), and "resources/tables" is in English.
func SplitLocale(p string) (locale, rest string) {
	for _, l := range Locales[1:] {
		if p == l {
			return l, ""
		}
		if rest, ok := strings.CutPrefix(p, l+"/"); ok {
			return l, rest
		}
	}
	return DefaultLocale, p
}

// File is the file inside docs/ of a page in locale, such as
// "tr/resources/tables.md" or "README.md".
func File(locale, page string) string {
	name := cmpOr(page, "README") + ".md"
	if locale == DefaultLocale {
		return name
	}
	return locale + "/" + name
}

// URL is the address of a page on the site: /docs/0.5/go/resources/tables in
// English, /tr/docs/0.5/go/resources/tables in Turkish.
func URL(locale, edition, lang, page string) string {
	url := "/docs/" + edition + "/" + lang
	if locale != DefaultLocale {
		url = "/" + locale + url
	}
	if page != "" {
		url += "/" + page
	}
	return url
}

// Words are the few words the server writes into a page.
type Words struct {
	Copied, CopyCode string
	Alerts           map[string]string // the titles of GitHub's alert boxes, by kind
}

var words = map[string]Words{
	"en": {Copied: "Copied", CopyCode: "Copy code", Alerts: map[string]string{
		"note": "Note", "tip": "Tip", "important": "Important", "warning": "Warning", "caution": "Caution",
	}},
	"tr": {Copied: "Kopyalandı", CopyCode: "Kodu kopyala", Alerts: map[string]string{
		"note": "Not", "tip": "İpucu", "important": "Önemli", "warning": "Uyarı", "caution": "Dikkat",
	}},
}

// Chrome is the words of the page around the docs in locale.
func Chrome(locale string) Words {
	if w, ok := words[locale]; ok {
		return w
	}
	return words[DefaultLocale]
}
