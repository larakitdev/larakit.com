package docs

// Moved says where the pages that 0.5.2 moved are now, by their old path. The docs were split into
// sections then, and links to the old pages are in issues, articles and bookmarks. A page that one
// edition has at its old path, such as 0.4's "cli", is still shown there.
var Moved = map[string]string{
	"cli":                             "cli/overview",
	"plugins":                         "plugins/using",
	"permissions":                     "users/permissions",
	"security":                        "advanced/security",
	"performance":                     "advanced/large-tables",
	"dashboards":                      "widgets/overview",
	"getting-started/introduction":    "introduction/overview",
	"getting-started/installation":    "introduction/installation",
	"getting-started/upgrading":       "introduction/upgrading",
	"getting-started/first-screen":    "guides/first-resource",
	"panel/configuration":             "configuration/panel",
	"panel/navigation":                "configuration/navigation",
	"panel/pages":                     "configuration/custom-pages",
	"panel/sign-in":                   "configuration/sign-in",
	"panel/tenancy":                   "configuration/tenancy",
	"panel/localization":              "configuration/localization",
	"panel/frontend":                  "styling/frontend",
	"panel/themes-and-layout":         "styling/themes-and-layout",
	"panel/hooks":                     "styling/render-hooks",
	"panel/parts":                     "styling/layout-parts",
	"resources/forms":                 "forms/overview",
	"resources/fields":                "forms/fields/overview",
	"resources/selects-and-relations": "forms/selects/overview",
	"resources/uploads":               "forms/file-uploads",
	"resources/tables":                "tables/overview",
	"resources/columns":               "tables/columns/overview",
	"resources/filters":               "tables/filters/overview",
	"resources/actions":               "actions/overview",
	"resources/infolists":             "infolists/overview",
	"resources/data-screens":          "advanced/data-screens",
}
