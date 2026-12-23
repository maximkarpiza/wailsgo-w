package main

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"wailsgo/internal/project"
)

func TestGoOutlineEditor(t *testing.T) {
	root := t.TempDir()
	front := filepath.Join(root, "frontend")
	if err := os.MkdirAll(front, 0o755); err != nil {
		t.Fatal(err)
	}
	write := func(rel, content string) {
		p := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("main.go", "package main\n\nfunc main() {}\n")
	write("internal/app/svc.go", "package app\n\ntype Service struct{}\n\nfunc NewService() *Service { return &Service{} }\n\n// List returns items.\nfunc (s *Service) List(n int) ([]string, error) {\n\treturn nil, nil\n}\n")
	write("internal/app/svc_test.go", "package app\n\nimport \"testing\"\n\nfunc TestService(t *testing.T) {}\n")

	svc := NewStudioService()
	svc.info = &project.ProjectInfo{Path: root, FrontendDir: "frontend"}
	pkgs, err := svc.GoOutline()
	if err != nil {
		t.Fatal(err)
	}
	if len(pkgs) != 2 {
		t.Fatalf("packages = %d: %+v", len(pkgs), pkgs)
	}
	var appPkg *project.GoPackageInfo
	for i := range pkgs {
		if pkgs[i].Dir == "internal/app" {
			appPkg = &pkgs[i]
		}
	}
	if appPkg == nil || appPkg.Name != "app" || len(appPkg.Files) != 2 {
		t.Fatalf("app pkg = %+v", appPkg)
	}
	foundMethod := false
	for _, f := range appPkg.Files {
		for _, s := range f.Symbols {
			if s.Kind == "method" && s.Name == "List" && s.Receiver == "*Service" &&
				strings.Contains(s.Signature, "List(n int) ([]string, error)") && s.Line == 8 &&
				strings.Contains(s.Doc, "List returns") {
				foundMethod = true
			}
		}
	}
	if !foundMethod {
		t.Fatalf("method symbol not found: %+v", appPkg.Files)
	}

	content, err := svc.ReadGoFile("internal/app/svc.go")
	if err != nil || content.Package != "app" || content.Lines == 0 {
		t.Fatalf("read = %+v, %v", content, err)
	}

	unformatted := "package app\n\ntype T struct{\nA int\n}\n"
	saved, err := svc.SaveGoFile("internal/app/svc.go", unformatted)
	if err != nil {
		t.Fatal(err)
	}
	if saved.FormatError != "" {
		t.Fatalf("format error: %s", saved.FormatError)
	}
	if !strings.Contains(saved.Content, "type T struct {") || !strings.Contains(saved.Content, "\tA int") {
		t.Fatalf("not formatted: %q", saved.Content)
	}
	if len(svc.undoStack) != 1 {
		t.Fatalf("undo stack = %d", len(svc.undoStack))
	}
	raw, _ := os.ReadFile(filepath.Join(root, "internal", "app", "svc.go"))
	if string(raw) != saved.Content {
		t.Fatalf("file not written: %q", string(raw))
	}

	bad := "package app\n\nfunc Broken( {\n"
	savedBad, err := svc.SaveGoFile("internal/app/svc.go", bad)
	if err != nil {
		t.Fatal(err)
	}
	if savedBad.FormatError == "" {
		t.Fatalf("expected format error")
	}
	if savedBad.Content != bad {
		t.Fatalf("raw content changed: %q", savedBad.Content)
	}

	if _, err := svc.SaveGoFile("internal/app/svc.go", "package app\n\nfunc  F( ) {\n}\n"); err != nil {
		t.Fatal(err)
	}
	formatted, err := svc.GoFormatFile("internal/app/svc.go")
	if err != nil || !strings.Contains(formatted.Content, "func F() {") {
		t.Fatalf("GoFormatFile = %+v, %v", formatted, err)
	}
	if _, err := svc.ReadGoFile("../outside.go"); err == nil {
		t.Fatalf("path outside project must be rejected")
	}
}

func TestAIRunCommand(t *testing.T) {
	root := t.TempDir()
	front := filepath.Join(root, "frontend")
	if err := os.MkdirAll(front, 0o755); err != nil {
		t.Fatal(err)
	}
	svc := NewStudioService()
	svc.info = &project.ProjectInfo{Path: root, FrontendDir: "frontend"}
	ctx := context.Background()

	out, err := svc.aiRunTool(ctx, "run_command", `{"command":"Write-Output hello-123"}`)
	if err != nil || !strings.Contains(out, "hello-123") || !strings.Contains(out, "[успешно") {
		t.Fatalf("run_command echo = %q, %v", out, err)
	}
	out, err = svc.aiRunTool(ctx, "run_command", `{"command":"(Get-Location).Path","cwd":"frontend"}`)
	if err != nil || !strings.Contains(out, "frontend") {
		t.Fatalf("run_command cwd = %q, %v", out, err)
	}
	out, err = svc.aiRunTool(ctx, "run_command", `{"command":"exit 3"}`)
	if err != nil || !strings.Contains(out, "[ошибка") {
		t.Fatalf("run_command exit code = %q, %v", out, err)
	}
	start := time.Now()
	out, err = svc.aiRunTool(ctx, "run_command", `{"command":"Start-Sleep -Seconds 10","timeout_seconds":1}`)
	if err != nil || !strings.Contains(out, "таймаут") || time.Since(start) > 8*time.Second {
		t.Fatalf("run_command timeout = %q, %v (elapsed %v)", out, err, time.Since(start))
	}
	if _, err := svc.aiRunTool(ctx, "run_command", `{"command":"npm run dev"}`); err == nil || !strings.Contains(err.Error(), "долгоживущая") {
		t.Fatalf("dev command must be rejected, err = %v", err)
	}
	if _, err := svc.aiRunTool(ctx, "run_command", `{"command":"echo x","cwd":"../outside"}`); err == nil {
		t.Fatalf("cwd outside project must be rejected")
	}
}

func TestGoActionResolveWails(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "build"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "go.mod"), []byte("module testproj\n\ngo 1.22\n\nrequire github.com/wailsapp/wails/v3 v3.1.0\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	svc := NewStudioService()
	svc.info = &project.ProjectInfo{Path: root, FrontendDir: "frontend"}
	kind, name, args, err := svc.resolveGoAction("build")
	if err != nil || kind != "wails-build" || name != "wails3" || strings.Join(args, " ") != "build" {
		t.Fatalf("wails build = %q %q %v %v", kind, name, args, err)
	}
	kind, name, args, err = svc.resolveGoAction("go-build")
	if err != nil || kind != "go-build" || name != "go" || len(args) < 2 || args[0] != "build" {
		t.Fatalf("go-build = %q %q %v %v", kind, name, args, err)
	}
	kind, name, args, err = svc.resolveGoAction("wails-build")
	if err != nil || kind != "wails-build" || name != "wails3" {
		t.Fatalf("wails-build = %q %q %v %v", kind, name, args, err)
	}

	plain := t.TempDir()
	if err := os.WriteFile(filepath.Join(plain, "go.mod"), []byte("module plain\n\ngo 1.22\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	svc2 := NewStudioService()
	svc2.info = &project.ProjectInfo{Path: plain, FrontendDir: "frontend"}
	kind, name, args, err = svc2.resolveGoAction("build")
	if err != nil || kind != "go-build" || name != "go" || len(args) < 2 || args[0] != "build" {
		t.Fatalf("plain build = %q %q %v %v", kind, name, args, err)
	}
}

func TestGoAIToolsSkipBuildTemplate(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "frontend"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, "build", "ios"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "go.mod"), []byte("module testproj\n\ngo 1.22\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "calc.go"), []byte("package main\n\nfunc main() {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "build", "ios", "ios.go"), []byte("package main\n\nvar X = 1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	svc := NewStudioService()
	svc.info = &project.ProjectInfo{Path: root, FrontendDir: "frontend"}
	ctx := context.Background()
	for _, tool := range []string{"go_build", "go_vet", "go_test"} {
		out, err := svc.aiRunTool(ctx, tool, `{}`)
		if err != nil || !strings.Contains(out, "[успешно]") {
			t.Fatalf("%s = %q, %v", tool, out, err)
		}
	}
}

func TestGoAITools(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "frontend"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "go.mod"), []byte("module testproj\n\ngo 1.22\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	calcPath := filepath.Join(root, "calc.go")
	if err := os.WriteFile(calcPath, []byte("package main\n\nfunc Add(a, b int) int { return a + b }\n\nfunc main() {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	svc := NewStudioService()
	svc.info = &project.ProjectInfo{Path: root, FrontendDir: "frontend"}
	ctx := context.Background()

	out, err := svc.aiRunTool(ctx, "go_outline", `{"query":"Add"}`)
	if err != nil || !strings.Contains(out, "calc.go") || !strings.Contains(out, "Add(a, b int) int") {
		t.Fatalf("go_outline = %q, %v", out, err)
	}
	out, err = svc.aiRunTool(ctx, "go_build", `{}`)
	if err != nil || !strings.Contains(out, "[успешно]") {
		t.Fatalf("go_build = %q, %v", out, err)
	}
	out, err = svc.aiRunTool(ctx, "go_vet", `{}`)
	if err != nil || !strings.Contains(out, "[успешно]") {
		t.Fatalf("go_vet = %q, %v", out, err)
	}

	testContent := "package main\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"bad\")\n\t}\n}\n"
	args, _ := json.Marshal(map[string]any{"path": "calc_test.go", "content": testContent})
	out, err = svc.aiRunTool(ctx, "create_file", string(args))
	if err != nil || !strings.Contains(out, "Создан файл") {
		t.Fatalf("create_file = %q, %v", out, err)
	}
	out, err = svc.aiRunTool(ctx, "go_test", `{}`)
	if err != nil || !strings.Contains(out, "[успешно]") {
		t.Fatalf("go_test = %q, %v", out, err)
	}

	if err := os.WriteFile(calcPath, []byte("package main\n\nfunc Add(a, b int) int { return a+b }\n\nfunc main() {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	out, err = svc.aiRunTool(ctx, "go_fmt", `{"path":"calc.go"}`)
	if err != nil || !strings.Contains(out, "gofmt применён") {
		t.Fatalf("go_fmt = %q, %v", out, err)
	}
	raw, _ := os.ReadFile(calcPath)
	if !strings.Contains(string(raw), "return a + b") {
		t.Fatalf("gofmt not applied: %q", string(raw))
	}

	// Undo gofmt, then undo create_file (file must be removed).
	res, err := svc.Undo()
	if err != nil || !res.OK {
		t.Fatalf("undo fmt: %+v %v", res, err)
	}
	res, err = svc.Undo()
	if err != nil || !res.OK {
		t.Fatalf("undo create: %+v %v", res, err)
	}
	if _, statErr := os.Stat(filepath.Join(root, "calc_test.go")); !os.IsNotExist(statErr) {
		t.Fatalf("created file was not removed by undo")
	}
	res, err = svc.Redo()
	if err != nil || !res.OK {
		t.Fatalf("redo create: %+v %v", res, err)
	}
	if _, statErr := os.Stat(filepath.Join(root, "calc_test.go")); statErr != nil {
		t.Fatalf("redo did not recreate the file: %v", statErr)
	}
}
