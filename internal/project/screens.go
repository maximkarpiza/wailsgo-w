package project

import (
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"unicode"
)

var (
	reRoutePathProp = regexp.MustCompile(`(?m)\bpath\s*:\s*["'\x60]([^"'\x60]+)["'\x60]`)
	reRouteLabel    = regexp.MustCompile(`(?m)\b(?:label|title|name)\s*:\s*["'\x60]([^"'\x60]+)["'\x60]`)
	reNavigateCall  = regexp.MustCompile(`(?m)\b(?:navigate|navigateTo|push|replace|redirect|router\.push|router\.replace)\s*\(\s*["'\x60](/[^"'\x60]*)["'\x60]`)
	reHashLiteral   = regexp.MustCompile(`["'\x60]#(/[A-Za-z0-9_\-/]+)["'\x60]`)
	reHrefHash      = regexp.MustCompile(`(?m)href\s*=\s*["'\x60]#(/[^"'\x60]*)["'\x60]`)
	reRouterTo      = regexp.MustCompile(`(?m)\bto\s*:\s*["'\x60](/[^"'\x60]*)["'\x60]`)
	reHashExpr      = regexp.MustCompile(`["'\x60]#(/[A-Za-z0-9_\-/]*)["'\x60]`)
)

var screenNoisePrefixes = []string{
	"/src/", "/assets/", "/api/", "/bindings/", "/wails/", "/node_modules/", "/@", "/favicon", "/public/", "/static/", "/dist/", "/images/", "/img/", "/fonts/",
}

// scanScreens finds static navigation routes in the frontend source (hash or history router).
func scanScreens(frontendDir string) ([]ScreenInfo, string) {
	srcDir := filepath.Join(frontendDir, "src")
	if st, err := os.Stat(srcDir); err != nil || !st.IsDir() {
		return []ScreenInfo{}, ""
	}
	var files []string
	_ = filepath.WalkDir(srcDir, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() {
			name := d.Name()
			if name == "node_modules" || name == "bindings" || name == "dist" || name == ".git" {
				return filepath.SkipDir
			}
			return nil
		}
		ext := strings.ToLower(filepath.Ext(p))
		if ext != ".ts" && ext != ".tsx" && ext != ".js" && ext != ".jsx" && ext != ".vue" && ext != ".html" && ext != ".mjs" {
			return nil
		}
		if strings.HasSuffix(p, ".d.ts") || strings.Contains(strings.ToLower(p), "vite.config") {
			return nil
		}
		files = append(files, p)
		return nil
	})
	sort.Strings(files)

	routerMode := ""
	order := []string{}
	labels := map[string]string{}
	add := func(rawPath, label string) {
		path := normalizeScreenPath(rawPath)
		if path == "" {
			return
		}
		if _, ok := labels[path]; !ok {
			order = append(order, path)
			labels[path] = ""
		}
		if labels[path] == "" && label != "" {
			labels[path] = cleanLabel(label)
		}
	}

	for _, f := range files {
		data, err := os.ReadFile(f)
		if err != nil {
			continue
		}
		s := string(data)
		if routerMode == "" {
			if strings.Contains(s, "createWebHistory") || strings.Contains(s, "BrowserRouter") || strings.Contains(s, "createBrowserRouter") {
				routerMode = "history"
			} else if strings.Contains(s, "createWebHashHistory") || strings.Contains(s, "window.location.hash") || strings.Contains(s, "hashchange") || strings.Contains(s, "HashRouter") {
				routerMode = "hash"
			}
		}
		// 1) { path: "/x", label/name/title: "..." }
		for _, loc := range reRoutePathProp.FindAllStringSubmatchIndex(s, -1) {
			path := s[loc[2]:loc[3]]
			label := ""
			end := loc[1] + 400
			if end > len(s) {
				end = len(s)
			}
			if lm := reRouteLabel.FindStringSubmatch(s[loc[1]:end]); len(lm) > 1 {
				label = lm[1]
			}
			add(path, label)
		}
		// 2) navigate("/x") / router.push("/x")
		for _, m := range reNavigateCall.FindAllStringSubmatch(s, -1) {
			add(m[1], "")
		}
		// 3) "#/x" literals and href="#/x"
		for _, m := range reHashLiteral.FindAllStringSubmatch(s, -1) {
			add(m[1], "")
		}
		for _, m := range reHrefHash.FindAllStringSubmatch(s, -1) {
			add(m[1], "")
		}
		// 4) vue-router style { path: '/x' } already covered; to: "/x"
		for _, m := range reRouterTo.FindAllStringSubmatch(s, -1) {
			add(m[1], "")
		}
	}

	screens := make([]ScreenInfo, 0, len(order))
	for _, p := range order {
		label := labels[p]
		if label == "" {
			label = prettifyScreenLabel(p)
		}
		screens = append(screens, ScreenInfo{Path: p, Label: label})
		if len(screens) >= 40 {
			break
		}
	}
	if len(screens) > 0 && routerMode == "" {
		routerMode = "hash"
	}
	return screens, routerMode
}

func normalizeScreenPath(raw string) string {
	p := strings.TrimSpace(raw)
	if p == "" {
		return ""
	}
	if i := strings.IndexAny(p, "?#"); i >= 0 {
		p = p[:i]
	}
	if !strings.HasPrefix(p, "/") {
		p = "/" + p
	}
	if strings.HasPrefix(p, "//") {
		return ""
	}
	if strings.ContainsAny(p, ":*${}<>\"'\\ ") {
		return "" // dynamic routes or invalid
	}
	if len(p) > 60 {
		return ""
	}
	lower := strings.ToLower(p)
	for _, pref := range screenNoisePrefixes {
		if strings.HasPrefix(lower, pref) {
			return ""
		}
	}
	// looks like a file path (has an extension)
	last := p
	if i := strings.LastIndex(p, "/"); i >= 0 {
		last = p[i+1:]
	}
	if strings.Contains(last, ".") {
		return ""
	}
	if p != "/" {
		p = strings.TrimRight(p, "/")
	}
	return p
}

func cleanLabel(s string) string {
	s = strings.TrimSpace(s)
	if len([]rune(s)) > 40 {
		s = string([]rune(s)[:40])
	}
	return s
}

func prettifyScreenLabel(p string) string {
	if p == "/" {
		return "Главная"
	}
	parts := strings.Split(strings.Trim(p, "/"), "/")
	last := parts[len(parts)-1]
	last = strings.ReplaceAll(last, "-", " ")
	last = strings.ReplaceAll(last, "_", " ")
	runes := []rune(last)
	if len(runes) > 0 {
		runes[0] = unicode.ToUpper(runes[0])
	}
	return string(runes)
}
