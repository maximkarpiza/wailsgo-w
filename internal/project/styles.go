package project

import (
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

var reCssVar = regexp.MustCompile(`(?m)(--[A-Za-z0-9_-]+)\s*:\s*([^;{}]+);`)

// scanStylesheets finds project CSS files and CSS custom properties (--name: value).
func scanStylesheets(frontendDir string) ([]StylesheetInfo, []CssVarInfo) {
	sheets := []StylesheetInfo{}
	vars := []CssVarInfo{}
	seen := map[string]bool{}
	if st, err := os.Stat(frontendDir); err != nil || !st.IsDir() {
		return sheets, vars
	}
	var files []string
	_ = filepath.WalkDir(frontendDir, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() {
			name := strings.ToLower(d.Name())
			if name == "node_modules" || name == "dist" || name == "bindings" || name == ".git" || name == "studio-vendor" || name == ".wailsgo" || name == ".wailsstudio" {
				return filepath.SkipDir
			}
			return nil
		}
		if strings.ToLower(filepath.Ext(p)) != ".css" {
			return nil
		}
		// skip vendor-like minified bundles inside public
		base := strings.ToLower(d.Name())
		if strings.Contains(base, ".min.") {
			return nil
		}
		files = append(files, p)
		return nil
	})
	sort.Strings(files)
	for _, f := range files {
		rel, err := filepath.Rel(frontendDir, f)
		if err != nil {
			continue
		}
		rel = filepath.ToSlash(rel)
		info, err := os.Stat(f)
		if err != nil || info.Size() > 1_500_000 {
			continue
		}
		sheets = append(sheets, StylesheetInfo{File: rel, Name: filepath.Base(f)})
		data, err := os.ReadFile(f)
		if err != nil {
			continue
		}
		for _, m := range reCssVar.FindAllStringSubmatch(string(data), -1) {
			name := strings.TrimSpace(m[1])
			val := strings.TrimSpace(m[2])
			if name == "" || val == "" || seen[name] {
				continue
			}
			if len(val) > 120 {
				val = val[:120]
			}
			seen[name] = true
			vars = append(vars, CssVarInfo{Name: name, Value: val, File: rel})
			if len(vars) >= 400 {
				break
			}
		}
	}
	return sheets, vars
}
