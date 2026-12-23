package project

import (
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

var (
	reModule     = regexp.MustCompile(`(?m)^module\s+(\S+)`)
	reWailsVer   = regexp.MustCompile(`github\.com/wailsapp/wails/v3\s+v?([^\s]+)`)
	reExportFunc = regexp.MustCompile(`(?m)^export function (\w+)\(([^)]*)\)`)
)

type pkgJSON struct {
	Name            string            `json:"name"`
	Dependencies    map[string]string `json:"dependencies"`
	DevDependencies map[string]string `json:"devDependencies"`
	Scripts         map[string]string `json:"scripts"`
}

func Scan(projectPath string) (*ProjectInfo, error) {
	abs, err := filepath.Abs(projectPath)
	if err != nil {
		return nil, err
	}
	st, err := os.Stat(abs)
	if err != nil || !st.IsDir() {
		return nil, fmt.Errorf("папка проекта не найдена: %s", abs)
	}
	goModPath := filepath.Join(abs, "go.mod")
	goMod, err := os.ReadFile(goModPath)
	if err != nil {
		return nil, fmt.Errorf("это не Go-проект: нет go.mod в %s", abs)
	}
	info := &ProjectInfo{
		Path:           abs,
		Targets:        []TargetInfo{},
		Windows:        []WindowInfo{},
		Services:       []ServiceInfo{},
		Bindings:       []BindingInfo{},
		Screens:        []ScreenInfo{},
		Stylesheets:    []StylesheetInfo{},
		CssVars:        []CssVarInfo{},
		EntryFiles:     []string{},
		GoFiles:        []string{},
		Warnings:       []string{},
		Stack:          "vanilla",
		Language:       "js",
		PackageManager: "npm",
	}
	if m := reModule.FindSubmatch(goMod); len(m) > 1 {
		info.Module = string(m[1])
	}
	if m := reWailsVer.FindSubmatch(goMod); len(m) > 1 {
		info.WailsVersion = "v" + strings.TrimPrefix(string(m[1]), "v")
	} else {
		info.Warnings = append(info.Warnings, "В go.mod не найден github.com/wailsapp/wails/v3 — проект может не быть Wails 3")
	}

	// ---- Go sources (root package) ----
	goFiles, _ := filepath.Glob(filepath.Join(abs, "*.go"))
	sort.Strings(goFiles)
	// package-level constants/variables with basic literal values (for window options)
	consts := map[string]any{}
	for _, gf := range goFiles {
		if strings.HasSuffix(gf, "_test.go") {
			continue
		}
		fset0 := token.NewFileSet()
		f0, err := parser.ParseFile(fset0, gf, nil, 0)
		if err != nil {
			continue
		}
		for _, decl := range f0.Decls {
			gd, ok := decl.(*ast.GenDecl)
			if !ok || (gd.Tok != token.CONST && gd.Tok != token.VAR) {
				continue
			}
			for _, spec := range gd.Specs {
				vs, ok := spec.(*ast.ValueSpec)
				if !ok || len(vs.Names) != len(vs.Values) {
					continue
				}
				for i, val := range vs.Values {
					if s, ok := stringLit(val); ok {
						consts[vs.Names[i].Name] = s
					} else if n, ok := intLit(val); ok {
						consts[vs.Names[i].Name] = n
					} else if b, ok := boolLit(val); ok {
						consts[vs.Names[i].Name] = b
					}
				}
			}
		}
	}
	var serviceTypes []string
	serviceSet := map[string]bool{}
	windowCount := 0
	for _, gf := range goFiles {
		base := filepath.Base(gf)
		if strings.HasSuffix(base, "_test.go") {
			continue
		}
		rel, _ := filepath.Rel(abs, gf)
		rel = filepath.ToSlash(rel)
		info.GoFiles = append(info.GoFiles, rel)
		src, err := os.ReadFile(gf)
		if err != nil {
			continue
		}
		fset := token.NewFileSet()
		f, err := parser.ParseFile(fset, gf, src, parser.ParseComments)
		if err != nil {
			info.Warnings = append(info.Warnings, fmt.Sprintf("Не удалось разобрать %s: %v", rel, err))
			continue
		}
		handled := map[*ast.CompositeLit]bool{}
		optsVars := map[string]*ast.CompositeLit{}
		ast.Inspect(f, func(n ast.Node) bool {
			switch node := n.(type) {
			case *ast.AssignStmt:
				if len(node.Lhs) == len(node.Rhs) {
					for i, rhs := range node.Rhs {
						if lit, ok := rhs.(*ast.CompositeLit); ok && exprTypeName(lit.Type) == "WebviewWindowOptions" {
							if id, ok := node.Lhs[i].(*ast.Ident); ok {
								optsVars[id.Name] = lit
							}
						}
					}
				}
			case *ast.ValueSpec:
				for i, val := range node.Values {
					if lit, ok := val.(*ast.CompositeLit); ok && exprTypeName(lit.Type) == "WebviewWindowOptions" && i < len(node.Names) {
						optsVars[node.Names[i].Name] = lit
					}
				}
			}
			return true
		})
		windowLitFromCall := func(call *ast.CallExpr) *ast.CompositeLit {
			if lit := windowLitArg(call); lit != nil {
				return lit
			}
			if len(call.Args) > 0 {
				if id, ok := call.Args[0].(*ast.Ident); ok {
					return optsVars[id.Name]
				}
			}
			return nil
		}
		parseWindowLit := func(name string, lit *ast.CompositeLit) {
			if handled[lit] {
				return
			}
			handled[lit] = true
			w := parseWindowLit(fset, rel, name, lit, consts)
			if w.Name == "" {
				windowCount++
				w.Name = fmt.Sprintf("window-%d", windowCount)
				if w.Title == "" {
					w.Title = w.Name
				}
			}
			info.Windows = append(info.Windows, w)
		}
		ast.Inspect(f, func(n ast.Node) bool {
			switch node := n.(type) {
			case *ast.AssignStmt:
				for i, rhs := range node.Rhs {
					if call, ok := rhs.(*ast.CallExpr); ok && isNewWindowCall(call) {
						if i < len(node.Lhs) {
							if id, ok := node.Lhs[i].(*ast.Ident); ok {
								if lit := windowLitFromCall(call); lit != nil {
									parseWindowLit(id.Name, lit)
								}
							}
						}
					}
				}
			case *ast.ValueSpec:
				for i, val := range node.Values {
					if call, ok := val.(*ast.CallExpr); ok && isNewWindowCall(call) {
						if i < len(node.Names) {
							if lit := windowLitFromCall(call); lit != nil {
								parseWindowLit(node.Names[i].Name, lit)
							}
						}
					}
				}
			case *ast.ExprStmt:
				if call, ok := node.X.(*ast.CallExpr); ok && isNewWindowCall(call) {
					if lit := windowLitFromCall(call); lit != nil {
						parseWindowLit("", lit)
					}
				}
			case *ast.CallExpr:
				if isSelectorCall(node, "New") && isIdent(node.Fun, "application") && len(node.Args) > 0 {
					if lit, ok := node.Args[0].(*ast.CompositeLit); ok {
						parseAppOptions(lit, info, &serviceTypes, serviceSet)
					}
				}
				if isSelectorCall(node, "NewService") && len(node.Args) > 0 {
					if t := serviceTypeFromExpr(node.Args[0]); t != "" && !serviceSet[t] {
						serviceSet[t] = true
						serviceTypes = append(serviceTypes, t)
					}
				}
				if isSelectorCall(node, "NewMenu") || isSelectorCall(node, "NewMenuItem") {
					info.MenuFound = true
				}
				if isSelectorCall(node, "NewSystemTray") {
					info.TrayFound = true
				}
			case *ast.SelectorExpr:
				if node.Sel != nil {
					switch node.Sel.Name {
					case "SystemTray":
						info.TrayFound = true
					case "Menu":
						if isIdent(node.X, "application") {
							info.MenuFound = true
						}
					}
				}
			}
			return true
		})
		// catch windows created in other ways (not assignment/expr statements handled above)
		ast.Inspect(f, func(n ast.Node) bool {
			if call, ok := n.(*ast.CallExpr); ok && isNewWindowCall(call) {
				if lit := windowLitFromCall(call); lit != nil && !handled[lit] {
					parseWindowLit("", lit)
				}
			}
			return true
		})
	}

	// service methods
	for _, st := range serviceTypes {
		svc := ServiceInfo{Name: st, Type: st, Methods: []ServiceMethod{}}
		for _, gf := range goFiles {
			if strings.HasSuffix(gf, "_test.go") {
				continue
			}
			fset := token.NewFileSet()
			f, err := parser.ParseFile(fset, gf, nil, 0)
			if err != nil {
				continue
			}
			for _, decl := range f.Decls {
				fd, ok := decl.(*ast.FuncDecl)
				if !ok || fd.Recv == nil || len(fd.Recv.List) == 0 || !fd.Name.IsExported() {
					continue
				}
				rt := receiverTypeName(fd.Recv.List[0].Type)
				if rt == st {
					svc.Methods = append(svc.Methods, ServiceMethod{Name: fd.Name.Name})
				}
			}
		}
		info.Services = append(info.Services, svc)
	}

	// ---- Frontend ----
	frontendDir := filepath.Join(abs, "frontend")
	if st, err := os.Stat(frontendDir); err != nil || !st.IsDir() {
		// fallback: look for a directory with package.json
		entries, _ := os.ReadDir(abs)
		found := ""
		for _, e := range entries {
			if e.IsDir() {
				if _, err := os.Stat(filepath.Join(abs, e.Name(), "package.json")); err == nil {
					found = filepath.Join(abs, e.Name())
					break
				}
			}
		}
		if found != "" {
			frontendDir = found
		} else {
			info.Warnings = append(info.Warnings, "Не найдена папка frontend с package.json")
			return info, nil
		}
	}
	info.FrontendDir = frontendDir
	relFront, _ := filepath.Rel(abs, frontendDir)
	info.FrontendDir = filepath.ToSlash(relFront)

	pkg := pkgJSON{}
	if data, err := os.ReadFile(filepath.Join(frontendDir, "package.json")); err == nil {
		_ = json.Unmarshal(data, &pkg)
	}
	allDeps := map[string]string{}
	for k, v := range pkg.Dependencies {
		allDeps[k] = v
	}
	for k, v := range pkg.DevDependencies {
		allDeps[k] = v
	}
	if _, ok := allDeps["vue"]; ok {
		info.Stack = "vue"
	} else if _, ok := allDeps["react"]; ok {
		info.Stack = "react"
	}
	if _, ok := allDeps["typescript"]; ok {
		info.Language = "ts"
	}
	if _, err := os.Stat(filepath.Join(frontendDir, "tsconfig.json")); err == nil {
		info.Language = "ts"
	}
	if _, ok := allDeps["tailwindcss"]; ok {
		info.HasTailwind = true
	}
	if _, ok := allDeps["@tailwindcss/vite"]; ok {
		info.HasTailwind = true
	}
	for _, lock := range []struct{ file, mgr string }{
		{"pnpm-lock.yaml", "pnpm"}, {"yarn.lock", "yarn"}, {"bun.lockb", "bun"}, {"bun.lock", "bun"}, {"package-lock.json", "npm"},
	} {
		if _, err := os.Stat(filepath.Join(frontendDir, lock.file)); err == nil {
			info.PackageManager = lock.mgr
			break
		}
	}
	for _, cfg := range []string{"vite.config.ts", "vite.config.mts", "vite.config.js", "vite.config.mjs"} {
		if _, err := os.Stat(filepath.Join(frontendDir, cfg)); err == nil {
			info.ViteConfig = cfg
			break
		}
	}
	// entry files
	for _, ef := range []string{"index.html", "src/main.ts", "src/main.tsx", "src/main.js", "src/main.jsx", "src/App.vue", "src/App.tsx", "src/App.jsx", "src/MobileApp.vue", "src/MobileApp.tsx", "src/MobileApp.jsx", "src/mobile/MobileApp.vue"} {
		if _, err := os.Stat(filepath.Join(frontendDir, ef)); err == nil {
			info.EntryFiles = append(info.EntryFiles, ef)
		}
	}
	mobileEntry := ""
	srcDir := filepath.Join(frontendDir, "src")
	if entries, err := os.ReadDir(srcDir); err == nil {
		for _, e := range entries {
			ln := strings.ToLower(e.Name())
			if !e.IsDir() && (strings.Contains(ln, "mobile") && (strings.HasSuffix(ln, ".vue") || strings.HasSuffix(ln, ".tsx") || strings.HasSuffix(ln, ".jsx") || strings.HasSuffix(ln, ".html"))) {
				mobileEntry = "src/" + e.Name()
				break
			}
		}
	}
	// imperative DOM usage + tailwind css import
	_ = filepath.WalkDir(srcDir, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() {
			if d.Name() == "node_modules" || d.Name() == "bindings" {
				return filepath.SkipDir
			}
			return nil
		}
		ext := strings.ToLower(filepath.Ext(p))
		if ext == ".css" {
			if data, err := os.ReadFile(p); err == nil && strings.Contains(string(data), "@import \"tailwindcss\"") {
				info.HasTailwind = true
			}
			return nil
		}
		if ext != ".ts" && ext != ".js" && ext != ".tsx" && ext != ".jsx" {
			return nil
		}
		if strings.HasSuffix(p, ".d.ts") {
			return nil
		}
		if data, err := os.ReadFile(p); err == nil {
			s := string(data)
			if strings.Contains(s, "document.createElement(") || strings.Contains(s, ".innerHTML =") || strings.Contains(s, ".innerHTML=") {
				info.HasImperativeDOM = true
			}
		}
		return nil
	})

	// targets
	winEntry := "/"
	if len(info.Windows) > 0 {
		u := info.Windows[0].URL
		if u != "" {
			winEntry = u
		}
	}
	info.Targets = append(info.Targets, TargetInfo{ID: "windows", Label: "Windows", Available: true, Entry: winEntry})
	androidTask := filepath.Join(abs, "build", "android", "Taskfile.yml")
	androidAvail := false
	if _, err := os.Stat(androidTask); err == nil {
		androidAvail = true
	} else if st, err := os.Stat(filepath.Join(abs, "build", "android")); err == nil && st.IsDir() {
		androidAvail = true
	}
	note := ""
	if androidAvail && mobileEntry != "" {
		note = "Отдельный мобильный экран: " + mobileEntry
	}
	info.Targets = append(info.Targets, TargetInfo{ID: "android", Label: "Android", Available: androidAvail, Entry: "/", MobileEntry: mobileEntry, Note: note})

	if len(info.Windows) == 0 {
		info.Warnings = append(info.Warnings, "В Go-коде не найдено вызовов app.Window.NewWithOptions — показано окно по умолчанию 1024×768")
		info.Windows = append(info.Windows, WindowInfo{
			Name: "main", Title: "Окно по умолчанию", Width: 1024, Height: 768, URL: "/",
			Fields: defaultFields(nil),
		})
	}

	// bindings
	info.Bindings = scanBindings(filepath.Join(frontendDir, "bindings"))
	// screens (routes) + router mode
	info.Screens, info.RouterMode = scanScreens(frontendDir)
	// stylesheets + CSS custom properties
	info.Stylesheets, info.CssVars = scanStylesheets(frontendDir)
	return info, nil
}

func defaultFields(present map[string]any) []WindowField {
	defs := []struct {
		name string
		kind string
		def  any
	}{
		{"Title", "string", ""},
		{"Width", "int", 1024},
		{"Height", "int", 768},
		{"MinWidth", "int", 0},
		{"MinHeight", "int", 0},
		{"MaxWidth", "int", 0},
		{"MaxHeight", "int", 0},
		{"Frameless", "bool", false},
		{"URL", "string", "/"},
		{"BackgroundColour", "color", ""},
	}
	out := make([]WindowField, 0, len(defs))
	for _, d := range defs {
		f := WindowField{Name: d.name, Kind: d.kind, Value: d.def, Editable: true}
		if present != nil {
			if v, ok := present[d.name]; ok {
				f.Value = v
				f.Present = true
			}
		}
		out = append(out, f)
	}
	return out
}

func parseWindowLit(fset *token.FileSet, fileRel, name string, lit *ast.CompositeLit, consts map[string]any) WindowInfo {
	w := WindowInfo{Name: name, File: fileRel, URL: "/"}
	pos := fset.Position(lit.Lbrace)
	w.Offset = pos.Offset
	w.Line = pos.Line
	present := map[string]any{}
	resolveString := func(e ast.Expr) (string, bool) {
		if s, ok := stringLit(e); ok {
			return s, true
		}
		if id, ok := e.(*ast.Ident); ok {
			if v, ok := consts[id.Name]; ok {
				if s, ok := v.(string); ok {
					return s, true
				}
			}
		}
		return "", false
	}
	resolveInt := func(e ast.Expr) (int, bool) {
		if n, ok := intLit(e); ok {
			return n, true
		}
		if id, ok := e.(*ast.Ident); ok {
			if v, ok := consts[id.Name]; ok {
				if n, ok := v.(int); ok {
					return n, true
				}
			}
		}
		return 0, false
	}
	for _, elt := range lit.Elts {
		kv, ok := elt.(*ast.KeyValueExpr)
		if !ok {
			continue
		}
		key, ok := kv.Key.(*ast.Ident)
		if !ok {
			continue
		}
		switch key.Name {
		case "Name":
			if s, ok := resolveString(kv.Value); ok {
				w.Name = s
			}
		case "Title":
			if s, ok := resolveString(kv.Value); ok {
				w.Title = s
				present["Title"] = s
			}
		case "URL":
			if s, ok := resolveString(kv.Value); ok {
				w.URL = s
				present["URL"] = s
			}
		case "Width", "Height", "MinWidth", "MinHeight", "MaxWidth", "MaxHeight":
			if n, ok := resolveInt(kv.Value); ok {
				present[key.Name] = n
				switch key.Name {
				case "Width":
					w.Width = n
				case "Height":
					w.Height = n
				case "MinWidth":
					w.MinWidth = n
				case "MinHeight":
					w.MinHeight = n
				}
			}
		case "Frameless":
			if b, ok := boolLit(kv.Value); ok {
				w.Frameless = b
				present["Frameless"] = b
			}
		case "BackgroundColour":
			if c := colorFromExpr(kv.Value); c != "" {
				w.Background = c
				present["BackgroundColour"] = c
			}
		}
	}
	if w.Title == "" {
		w.Title = w.Name
	}
	if w.Width == 0 {
		w.Width = 1024
	}
	if w.Height == 0 {
		w.Height = 768
	}
	w.Fields = defaultFields(present)
	return w
}

func parseAppOptions(lit *ast.CompositeLit, info *ProjectInfo, serviceTypes *[]string, serviceSet map[string]bool) {
	for _, elt := range lit.Elts {
		kv, ok := elt.(*ast.KeyValueExpr)
		if !ok {
			continue
		}
		key, ok := kv.Key.(*ast.Ident)
		if !ok {
			continue
		}
		switch key.Name {
		case "Name":
			if s, ok := stringLit(kv.Value); ok {
				info.Name = s
			}
		case "Description":
			if s, ok := stringLit(kv.Value); ok {
				info.Description = s
			}
		case "Services":
			if cl, ok := kv.Value.(*ast.CompositeLit); ok {
				for _, se := range cl.Elts {
					if call, ok := se.(*ast.CallExpr); ok && isSelectorCall(call, "NewService") && len(call.Args) > 0 {
						if t := serviceTypeFromExpr(call.Args[0]); t != "" && !serviceSet[t] {
							serviceSet[t] = true
							*serviceTypes = append(*serviceTypes, t)
						}
					}
				}
			}
		}
	}
}

func isIdent(e ast.Expr, name string) bool {
	id, ok := e.(*ast.Ident)
	return ok && id.Name == name
}

func isSelectorCall(call *ast.CallExpr, sel string) bool {
	se, ok := call.Fun.(*ast.SelectorExpr)
	return ok && se.Sel != nil && se.Sel.Name == sel
}

func isNewWindowCall(call *ast.CallExpr) bool {
	se, ok := call.Fun.(*ast.SelectorExpr)
	if !ok || se.Sel == nil {
		return false
	}
	if se.Sel.Name != "NewWithOptions" && se.Sel.Name != "New" {
		return false
	}
	inner, ok := se.X.(*ast.SelectorExpr)
	return ok && inner.Sel != nil && inner.Sel.Name == "Window"
}

func windowLitArg(call *ast.CallExpr) *ast.CompositeLit {
	if len(call.Args) == 0 {
		return nil
	}
	if lit, ok := call.Args[0].(*ast.CompositeLit); ok {
		return lit
	}
	return nil
}

func serviceTypeFromExpr(e ast.Expr) string {
	switch v := e.(type) {
	case *ast.UnaryExpr:
		return serviceTypeFromExpr(v.X)
	case *ast.CompositeLit:
		return exprTypeName(v.Type)
	case *ast.CallExpr:
		switch fn := v.Fun.(type) {
		case *ast.Ident:
			return fn.Name
		case *ast.SelectorExpr:
			return fn.Sel.Name
		}
	case *ast.Ident:
		return v.Name
	}
	return ""
}

func exprTypeName(e ast.Expr) string {
	switch v := e.(type) {
	case *ast.Ident:
		return v.Name
	case *ast.SelectorExpr:
		return v.Sel.Name
	case *ast.StarExpr:
		return exprTypeName(v.X)
	}
	return ""
}

func receiverTypeName(e ast.Expr) string {
	switch v := e.(type) {
	case *ast.StarExpr:
		return receiverTypeName(v.X)
	case *ast.Ident:
		return v.Name
	case *ast.IndexExpr:
		return receiverTypeName(v.X)
	}
	return ""
}

func stringLit(e ast.Expr) (string, bool) {
	bl, ok := e.(*ast.BasicLit)
	if !ok || bl.Kind != token.STRING {
		return "", false
	}
	s, err := strconv.Unquote(bl.Value)
	if err != nil {
		return strings.Trim(bl.Value, `"`), true
	}
	return s, true
}

func intLit(e ast.Expr) (int, bool) {
	if bl, ok := e.(*ast.BasicLit); ok && bl.Kind == token.INT {
		if n, err := strconv.ParseInt(bl.Value, 0, 64); err == nil {
			return int(n), true
		}
	}
	return 0, false
}

func boolLit(e ast.Expr) (bool, bool) {
	if id, ok := e.(*ast.Ident); ok {
		if id.Name == "true" {
			return true, true
		}
		if id.Name == "false" {
			return false, true
		}
	}
	return false, false
}

func colorFromExpr(e ast.Expr) string {
	call, ok := e.(*ast.CallExpr)
	if !ok {
		return ""
	}
	se, ok := call.Fun.(*ast.SelectorExpr)
	if !ok || se.Sel == nil {
		return ""
	}
	switch se.Sel.Name {
	case "NewRGB", "NewRGBA":
		if len(call.Args) >= 3 {
			r, ok1 := intLit(call.Args[0])
			g, ok2 := intLit(call.Args[1])
			b, ok3 := intLit(call.Args[2])
			if ok1 && ok2 && ok3 {
				return fmt.Sprintf("#%02x%02x%02x", clampByte(r), clampByte(g), clampByte(b))
			}
		}
	}
	return ""
}

func clampByte(v int) int {
	if v < 0 {
		return 0
	}
	if v > 255 {
		return 255
	}
	return v
}

func scanBindings(bindingsDir string) []BindingInfo {
	out := []BindingInfo{}
	if st, err := os.Stat(bindingsDir); err != nil || !st.IsDir() {
		return out
	}
	_ = filepath.WalkDir(bindingsDir, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() {
			name := d.Name()
			if name == "events" || name == "github.com" || name == "node_modules" {
				return filepath.SkipDir
			}
			return nil
		}
		name := d.Name()
		if !strings.HasSuffix(name, ".ts") || strings.HasSuffix(name, ".d.ts") || name == "index.ts" || name == "models.ts" {
			return nil
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return nil
		}
		rel, _ := filepath.Rel(bindingsDir, p)
		rel = filepath.ToSlash(strings.TrimSuffix(rel, ".ts"))
		importPath := "bindings/" + rel
		svc := BindingInfo{Service: strings.TrimSuffix(name, ".ts"), ImportPath: importPath, Methods: []BindingMethod{}}
		for _, m := range reExportFunc.FindAllStringSubmatch(string(data), -1) {
			bm := BindingMethod{Name: m[1], ImportPath: importPath, Call: m[1] + "()", Params: []BindingParam{}}
			for _, raw := range strings.Split(m[2], ",") {
				raw = strings.TrimSpace(raw)
				if raw == "" {
					continue
				}
				namePart := raw
				typePart := ""
				if idx := strings.Index(raw, ":"); idx >= 0 {
					namePart = strings.TrimSpace(raw[:idx])
					typePart = strings.TrimSpace(raw[idx+1:])
				}
				if eq := strings.Index(namePart, "="); eq >= 0 {
					namePart = strings.TrimSpace(namePart[:eq])
				}
				bm.Params = append(bm.Params, BindingParam{Name: namePart, Type: typePart})
			}
			svc.Methods = append(svc.Methods, bm)
		}
		if len(svc.Methods) > 0 {
			out = append(out, svc)
		}
		return nil
	})
	sort.Slice(out, func(i, j int) bool { return out[i].ImportPath < out[j].ImportPath })
	return out
}
