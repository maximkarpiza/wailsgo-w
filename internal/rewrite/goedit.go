package rewrite

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// UpdateWindowOptions edits a WebviewWindowOptions composite literal in a Go file.
// updates keys: Title, URL, Width, Height, MinWidth, MinHeight, MaxWidth, MaxHeight, Frameless, BackgroundColour ("#rrggbb").
func UpdateWindowOptions(projectRoot, fileRel string, offset int, updates map[string]any) error {
	abs := filepath.Join(projectRoot, filepath.FromSlash(fileRel))
	src, err := os.ReadFile(abs)
	if err != nil {
		return fmt.Errorf("не удалось прочитать %s: %w", fileRel, err)
	}
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, abs, src, parser.ParseComments)
	if err != nil {
		return fmt.Errorf("ошибка разбора %s: %w", fileRel, err)
	}
	var target *ast.CompositeLit
	ast.Inspect(file, func(n ast.Node) bool {
		if target != nil {
			return false
		}
		if lit, ok := n.(*ast.CompositeLit); ok {
			if fset.Position(lit.Lbrace).Offset == offset {
				target = lit
			}
		}
		return true
	})
	if target == nil {
		return fmt.Errorf("не найден литерал опций окна по смещению %d в %s", offset, fileRel)
	}
	for key, val := range updates {
		expr, err := valueExpr(key, val)
		if err != nil {
			return err
		}
		if expr == nil {
			continue
		}
		found := false
		for _, elt := range target.Elts {
			kv, ok := elt.(*ast.KeyValueExpr)
			if !ok {
				continue
			}
			id, ok := kv.Key.(*ast.Ident)
			if ok && id.Name == key {
				kv.Value = expr
				found = true
				break
			}
		}
		if !found {
			target.Elts = append(target.Elts, &ast.KeyValueExpr{
				Key:   ast.NewIdent(key),
				Value: expr,
			})
		}
	}
	var buf bytes.Buffer
	if err := format.Node(&buf, fset, file); err != nil {
		return fmt.Errorf("ошибка форматирования: %w", err)
	}
	if err := os.WriteFile(abs, buf.Bytes(), 0o644); err != nil {
		return fmt.Errorf("не удалось записать %s: %w", fileRel, err)
	}
	return nil
}

func valueExpr(key string, val any) (ast.Expr, error) {
	switch key {
	case "Title", "URL":
		s, ok := val.(string)
		if !ok {
			return nil, fmt.Errorf("поле %s должно быть строкой", key)
		}
		return &ast.BasicLit{Kind: token.STRING, Value: strconv.Quote(s)}, nil
	case "Width", "Height", "MinWidth", "MinHeight", "MaxWidth", "MaxHeight":
		n, err := toInt(val)
		if err != nil {
			return nil, fmt.Errorf("поле %s должно быть числом", key)
		}
		return &ast.BasicLit{Kind: token.INT, Value: strconv.Itoa(n)}, nil
	case "Frameless":
		b, ok := val.(bool)
		if !ok {
			return nil, fmt.Errorf("поле Frameless должно быть булевым")
		}
		if b {
			return ast.NewIdent("true"), nil
		}
		return ast.NewIdent("false"), nil
	case "BackgroundColour":
		s, ok := val.(string)
		if !ok {
			return nil, fmt.Errorf("поле BackgroundColour должно быть строкой #rrggbb")
		}
		s = strings.TrimSpace(s)
		if s == "" {
			return nil, nil
		}
		r, g, b, err := parseHexColor(s)
		if err != nil {
			return nil, err
		}
		return &ast.CallExpr{
			Fun: &ast.SelectorExpr{X: ast.NewIdent("application"), Sel: ast.NewIdent("NewRGB")},
			Args: []ast.Expr{
				&ast.BasicLit{Kind: token.INT, Value: strconv.Itoa(r)},
				&ast.BasicLit{Kind: token.INT, Value: strconv.Itoa(g)},
				&ast.BasicLit{Kind: token.INT, Value: strconv.Itoa(b)},
			},
		}, nil
	}
	return nil, fmt.Errorf("поле %s не поддерживается", key)
}

func toInt(v any) (int, error) {
	switch x := v.(type) {
	case float64:
		return int(x), nil
	case int:
		return x, nil
	case int64:
		return int(x), nil
	case string:
		return strconv.Atoi(x)
	}
	return 0, fmt.Errorf("не число")
}

func parseHexColor(s string) (int, int, int, error) {
	s = strings.TrimPrefix(s, "#")
	if len(s) == 3 {
		s = string([]byte{s[0], s[0], s[1], s[1], s[2], s[2]})
	}
	if len(s) != 6 {
		return 0, 0, 0, fmt.Errorf("цвет должен быть в формате #rrggbb")
	}
	v, err := strconv.ParseUint(s, 16, 32)
	if err != nil {
		return 0, 0, 0, fmt.Errorf("некорректный цвет %q", s)
	}
	return int(v >> 16 & 0xff), int(v >> 8 & 0xff), int(v & 0xff), nil
}
