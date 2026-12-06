package docs

import (
	"regexp"
	"strings"
)

// Managers are the package managers a terminal block can be shown for. The docs
// write npm's commands, and the page lets the reader pick another.
var Managers = []string{"npm", "pnpm", "bun"}

var npmLine = regexp.MustCompile(`^(\s*(?:\$ )?)(npx|npm)( .*)?$`)

// forManager rewrites one line of a terminal block for a package manager, and
// reports whether the line runs npm or npx at all.
func forManager(line, manager string) (string, bool) {
	m := npmLine.FindStringSubmatch(line)
	if m == nil {
		return line, false
	}
	prompt, tool, rest := m[1], m[2], strings.TrimPrefix(m[3], " ")
	if manager == "npm" {
		return line, true
	}
	if tool == "npx" {
		return prompt + map[string]string{"pnpm": "pnpm dlx", "bun": "bunx"}[manager] + " " + rest, true
	}
	verb, args, _ := strings.Cut(rest, " ")
	switch verb {
	case "install", "i":
		if args == "" {
			verb = "install"
		} else {
			verb = "add"
		}
	case "ci":
		verb, args = "install", strings.TrimSpace("--frozen-lockfile "+args)
	case "uninstall", "remove", "rm":
		verb = "remove"
	case "run":
	default:
		return line, true
	}
	return strings.TrimRight(prompt+manager+" "+verb+" "+args, " "), true
}

// managerVariants is a terminal block's code for each package manager, or nil
// when no line of it runs npm or npx.
func managerVariants(code string) map[string]string {
	lines := strings.Split(code, "\n")
	found := false
	for _, l := range lines {
		if _, ok := forManager(l, "npm"); ok {
			found = true
			break
		}
	}
	if !found {
		return nil
	}
	out := map[string]string{}
	for _, manager := range Managers {
		rewritten := make([]string, len(lines))
		for i, l := range lines {
			rewritten[i], _ = forManager(l, manager)
		}
		out[manager] = strings.Join(rewritten, "\n")
	}
	return out
}
