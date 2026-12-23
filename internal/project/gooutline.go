package project

import (
	"bytes"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type GoSymbol struct {
	Kind      string `json:"kind"`
	Name      string `json:"name"`
	Receiver  string `json:"receiver,omitempty"`
	Signature string `json:"signature,omitempty"`
	Line      int    `json:"line"`
	EndLine   int    `json:"endLine,omitempty"`
	Doc       string `json:"doc,omitempty"`
	Exported  bool   `json:"exported"`
}

type GoFileInfo struct {
	Path    string     `json:"path"`
	Package string     `json:"package"`
	Imports []string   `json:"imports,omitempty"`
	Test    bool       `json:"test,omitempty"`
	Lines   int        `json:"lines"`
	Symbols []GoSymbol `json:"symbols"`
}

type GoPackageInfo struct {
	Dir   string       `json:"dir"`
	Name  string       `json:"name"`
	Files []GoFileInfo `json:"files"`
}

func goSkipDir(name string) bool {
	switch name {
	case "node_modules", ".git", "dist", "build", "bin", ".codegraph", ".wailsgo", ".wailsstudio", "vendor", "studio-vendor", ".idea", ".vscode":
		return true
	}
	return false
}

func exprString(fset *token.FileSet, node ast.Node) string {
	var buf bytes.Buffer
	_ = format.Node(&buf, fset, node)
	return strings.TrimSpace(buf.String())
}

func shortType(fset *token.FileSet, expr ast.Expr) string {
	switch expr.(type) {
	case *ast.StructType:
		return "struct{…}"
	case *ast.InterfaceType:
		return "interface{…}"
	}
	s := exprString(fset, expr)
	if len(s) > 80 {
		s = s[:80] + "…"
	}
	return s
}

func scanGoFile(root, abs string) GoFileInfo {
	rel, _ := filepath.Rel(root, abs)
	info := GoFileInfo{Path: filepath.ToSlash(rel), Test: strings.HasSuffix(abs, "_test.go")}
	if data, err := os.ReadFile(abs); err == nil {
		info.Lines = bytes.Count(data, []byte("\n")) + 1
	}
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, abs, nil, parser.ParseComments)
	if err != nil || file == nil {
		return info
	}
	info.Package = file.Name.Name
	for _, imp := range file.Imports {
		info.Imports = append(info.Imports, strings.Trim(imp.Path.Value, `"`))
	}
	for _, decl := range file.Decls {
		switch d := decl.(type) {
		case *ast.FuncDecl:
			sym := GoSymbol{Kind: "func", Name: d.Name.Name, Exported: ast.IsExported(d.Name.Name)}
			if d.Recv != nil && len(d.Recv.List) > 0 {
				sym.Kind = "method"
				sym.Receiver = exprString(fset, d.Recv.List[0].Type)
			}
			sig := exprString(fset, d.Type)
			if sym.Kind == "method" {
				sym.Signature = sym.Receiver + "." + d.Name.Name + strings.TrimPrefix(sig, "func")
			} else {
				sym.Signature = d.Name.Name + strings.TrimPrefix(sig, "func")
			}
			if d.Doc != nil {
				sym.Doc = strings.TrimSpace(d.Doc.Text())
			}
			sym.Line = fset.Position(d.Pos()).Line
			sym.EndLine = fset.Position(d.End()).Line
			info.Symbols = append(info.Symbols, sym)
		case *ast.GenDecl:
			for _, spec := range d.Specs {
				switch sp := spec.(type) {
				case *ast.TypeSpec:
					sym := GoSymbol{
						Kind:      "type",
						Name:      sp.Name.Name,
						Signature: "type " + sp.Name.Name + " " + shortType(fset, sp.Type),
						Exported:  ast.IsExported(sp.Name.Name),
					}
					if sp.Doc != nil {
						sym.Doc = strings.TrimSpace(sp.Doc.Text())
					} else if d.Doc != nil && len(d.Specs) == 1 {
						sym.Doc = strings.TrimSpace(d.Doc.Text())
					}
					sym.Line = fset.Position(sp.Pos()).Line
					sym.EndLine = fset.Position(sp.End()).Line
					info.Symbols = append(info.Symbols, sym)
				case *ast.ValueSpec:
					kind := "var"
					if d.Tok == token.CONST {
						kind = "const"
					}
					for _, name := range sp.Names {
						if name.Name == "_" {
							continue
						}
						sym := GoSymbol{
							Kind:      kind,
							Name:      name.Name,
							Signature: kind + " " + name.Name,
							Exported:  ast.IsExported(name.Name),
						}
						if sp.Doc != nil {
							sym.Doc = strings.TrimSpace(sp.Doc.Text())
						} else if d.Doc != nil && len(d.Specs) == 1 {
							sym.Doc = strings.TrimSpace(d.Doc.Text())
						}
						sym.Line = fset.Position(name.Pos()).Line
						sym.EndLine = fset.Position(sp.End()).Line
						info.Symbols = append(info.Symbols, sym)
					}
				}
			}
		}
	}
	sort.SliceStable(info.Symbols, func(i, j int) bool { return info.Symbols[i].Line < info.Symbols[j].Line })
	return info
}

// ScanGo returns Go packages of the project with files and symbols.
func ScanGo(root string) ([]GoPackageInfo, error) {
	root = filepath.Clean(root)
	byDir := map[string]*GoPackageInfo{}
	_ = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() {
			if p != root && goSkipDir(d.Name()) {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(strings.ToLower(d.Name()), ".go") {
			return nil
		}
		rel, _ := filepath.Rel(root, p)
		if strings.HasPrefix(rel, "frontend"+string(filepath.Separator)) {
			return nil
		}
		fi := scanGoFile(root, p)
		dir := filepath.ToSlash(filepath.Dir(rel))
		if dir == "." {
			dir = ""
		}
		pkg := byDir[dir]
		if pkg == nil {
			pkg = &GoPackageInfo{Dir: dir}
			byDir[dir] = pkg
		}
		if pkg.Name == "" && !fi.Test {
			pkg.Name = fi.Package
		}
		pkg.Files = append(pkg.Files, fi)
		return nil
	})
	out := make([]GoPackageInfo, 0, len(byDir))
	for _, pkg := range byDir {
		if pkg.Name == "" && len(pkg.Files) > 0 {
			pkg.Name = pkg.Files[0].Package
		}
		sort.Slice(pkg.Files, func(i, j int) bool { return pkg.Files[i].Path < pkg.Files[j].Path })
		out = append(out, *pkg)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Dir < out[j].Dir })
	return out, nil
}

// ScanGoFile parses a single Go file relative to the project root.
func ScanGoFile(root, rel string) (*GoFileInfo, error) {
	abs := filepath.Join(root, filepath.FromSlash(rel))
	fi := scanGoFile(root, abs)
	return &fi, nil
}
