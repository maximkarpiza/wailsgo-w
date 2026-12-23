package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"wailsgo/internal/project"
)

func TestEnsureLibraryBootstrap(t *testing.T) {
	dir := t.TempDir()
	fe := filepath.Join(dir, "frontend")
	if err := os.MkdirAll(fe, 0o755); err != nil {
		t.Fatal(err)
	}
	index := `<!doctype html>
<html lang="ru">
  <head>
    <meta charset="UTF-8" />
    <title>Test</title>
  </head>
  <body>
    <div id="app"></div>
  </body>
</html>
`
	if err := os.WriteFile(filepath.Join(fe, "index.html"), []byte(index), 0o644); err != nil {
		t.Fatal(err)
	}
	s := &StudioService{info: &project.ProjectInfo{Path: dir, FrontendDir: "frontend"}}
	res, err := s.EnsureLibrary("bootstrap")
	if err != nil {
		t.Fatalf("EnsureLibrary: %v", err)
	}
	if !res.OK || !res.Added {
		t.Errorf("unexpected result: %+v", res)
	}
	for _, rel := range []string{"public/studio-vendor/bootstrap/bootstrap.min.css", "public/studio-vendor/bootstrap/bootstrap.bundle.min.js"} {
		if st, err := os.Stat(filepath.Join(fe, filepath.FromSlash(rel))); err != nil || st.Size() == 0 {
			t.Errorf("missing asset %s: %v", rel, err)
		}
	}
	data, _ := os.ReadFile(filepath.Join(fe, "index.html"))
	html := string(data)
	if !strings.Contains(html, `/studio-vendor/bootstrap/bootstrap.min.css`) || !strings.Contains(html, `/studio-vendor/bootstrap/bootstrap.bundle.min.js`) {
		t.Errorf("index.html not linked:\n%s", html)
	}
	// second call must not duplicate links
	res2, err := s.EnsureLibrary("bootstrap")
	if err != nil {
		t.Fatal(err)
	}
	if res2.Added {
		t.Errorf("expected Added=false on second call")
	}
	data2, _ := os.ReadFile(filepath.Join(fe, "index.html"))
	if strings.Count(string(data2), "bootstrap.min.css") != 1 {
		t.Errorf("link duplicated:\n%s", string(data2))
	}
	// undo must restore index.html
	undo, err := s.Undo()
	if err != nil || !undo.OK {
		t.Fatalf("undo failed: %+v %v", undo, err)
	}
	data3, _ := os.ReadFile(filepath.Join(fe, "index.html"))
	if strings.Contains(string(data3), "studio-vendor") {
		t.Errorf("undo did not restore index.html:\n%s", string(data3))
	}
}

func TestEnsureLibraryDaisyWithoutInstall(t *testing.T) {
	dir := t.TempDir()
	fe := filepath.Join(dir, "frontend")
	_ = os.MkdirAll(fe, 0o755)
	_ = os.WriteFile(filepath.Join(fe, "package.json"), []byte(`{"name":"x"}`), 0o644)
	s := &StudioService{info: &project.ProjectInfo{Path: dir, FrontendDir: "frontend"}}
	res, err := s.EnsureLibrary("daisyui")
	if err != nil {
		t.Fatal(err)
	}
	if !res.OK || !strings.Contains(res.Message, "daisyUI") {
		t.Errorf("unexpected: %+v", res)
	}
}
