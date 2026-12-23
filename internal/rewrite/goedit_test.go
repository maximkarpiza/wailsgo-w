package rewrite

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestUpdateWindowOptions(t *testing.T) {
	dir := t.TempDir()
	src := `package main

import "github.com/wailsapp/wails/v3/pkg/application"

func main() {
	app := application.New(application.Options{Name: "demo"})
	app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:  "Old",
		Width:  800,
		Height: 600,
		URL:    "/",
	})
}
`
	file := "main.go"
	if err := os.WriteFile(filepath.Join(dir, file), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	marker := "application.WebviewWindowOptions"
	offset := strings.Index(src, marker) + len(marker)
	if offset < len(marker) || src[offset] != '{' {
		t.Fatalf("unexpected fixture layout, offset=%d", offset)
	}
	if err := UpdateWindowOptions(dir, file, offset, map[string]any{
		"Title":            "New Title",
		"Width":            float64(1024),
		"Height":           700,
		"Frameless":        true,
		"MinWidth":         500,
		"BackgroundColour": "#112233",
	}); err != nil {
		t.Fatalf("UpdateWindowOptions: %v", err)
	}
	out, _ := os.ReadFile(filepath.Join(dir, file))
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, file, out, 0)
	if err != nil {
		t.Fatalf("result is not valid Go: %v\n%s", err, out)
	}
	got := map[string]string{}
	ast.Inspect(f, func(n ast.Node) bool {
		lit, ok := n.(*ast.CompositeLit)
		if !ok || len(lit.Elts) == 0 {
			return true
		}
		if _, ok := lit.Elts[0].(*ast.KeyValueExpr); !ok {
			return true
		}
		for _, elt := range lit.Elts {
			kv := elt.(*ast.KeyValueExpr)
			if id, ok := kv.Key.(*ast.Ident); ok {
				got[id.Name] = string(out[fset.Position(kv.Value.Pos()).Offset:fset.Position(kv.Value.End()).Offset])
			}
		}
		return true
	})
	want := map[string]string{
		"Title":            `"New Title"`,
		"Width":            "1024",
		"Height":           "700",
		"Frameless":        "true",
		"MinWidth":         "500",
		"URL":              `"/"`,
		"BackgroundColour": "application.NewRGB(17, 34, 51)",
	}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("field %s = %q, want %q\n%s", k, got[k], v, out)
		}
	}
}
