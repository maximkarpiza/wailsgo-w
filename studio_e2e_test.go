package main

import (
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
)

func copyTree(src, dst string) error {
	return filepath.WalkDir(src, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, p)
		if err != nil {
			return err
		}
		if d.IsDir() {
			name := d.Name()
			if name == ".git" || name == "bin" || name == "dist" || name == "node_modules" || name == ".task" {
				return filepath.SkipDir
			}
			return os.MkdirAll(filepath.Join(dst, rel), 0o755)
		}
		if strings.HasSuffix(d.Name(), ".exe") {
			return nil
		}
		in, err := os.Open(p)
		if err != nil {
			return err
		}
		defer in.Close()
		out, err := os.Create(filepath.Join(dst, rel))
		if err != nil {
			return err
		}
		defer out.Close()
		_, err = io.Copy(out, in)
		return err
	})
}

// STUDIO_E2E_TEST=1 go test . -run TestStudioServiceE2E -v -timeout 300s
func TestStudioServiceE2E(t *testing.T) {
	if os.Getenv("STUDIO_E2E_TEST") == "" {
		t.Skip("set STUDIO_E2E_TEST=1 to run end-to-end service test")
	}
	src := `C:\projects\eyecare`
	if _, err := os.Stat(src); err != nil {
		t.Skip("eyecare недоступен")
	}
	tmp := t.TempDir()
	if err := copyTree(src, tmp); err != nil {
		t.Fatalf("copy project: %v", err)
	}
	// reuse node_modules via directory junction (fast, read-only usage)
	srcNM := filepath.Join(src, "frontend", "node_modules")
	dstNM := filepath.Join(tmp, "frontend", "node_modules")
	if err := os.Symlink(srcNM, dstNM); err != nil {
		// fallback: copy node_modules if junction failed
		t.Logf("symlink node_modules failed: %v", err)
	}

	svc := NewStudioService()
	defer svc.Shutdown()
	info, err := svc.OpenProject(tmp)
	if err != nil {
		t.Fatalf("OpenProject: %v", err)
	}
	if info.Stack != "vanilla" || len(info.Windows) == 0 {
		t.Fatalf("unexpected project info: %+v", info)
	}
	sess, err := svc.StartPreview(PreviewRequest{Target: "windows"})
	if err != nil {
		t.Fatalf("StartPreview: %v", err)
	}
	t.Logf("preview: %+v", sess)
	if sess.Backend != "real" {
		t.Errorf("backend = %q (warning: %s)", sess.Backend, sess.Warning)
	}
	resp, err := http.Get(sess.URL)
	if err != nil {
		t.Fatalf("GET preview: %v", err)
	}
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	html := string(body)
	re := regexp.MustCompile(`data-studio-id="(index\.html#\d+)"`)
	m := re.FindStringSubmatch(html)
	if len(m) < 2 {
		t.Fatalf("no instrumented index.html element in preview HTML:\n%s", html[:min(len(html), 800)])
	}
	id := m[1]
	file := "index.html"
	orig, _ := os.ReadFile(filepath.Join(tmp, "frontend", file))

	res, err := svc.ApplyEdit(EditRequest{Op: "setAttr", File: file, ID: id, Name: "title", Value: "studio-e2e"})
	if err != nil {
		t.Fatalf("ApplyEdit: %v", err)
	}
	if !res.OK {
		t.Fatalf("ApplyEdit failed: %s", res.Message)
	}
	after, _ := os.ReadFile(filepath.Join(tmp, "frontend", file))
	if !strings.Contains(string(after), `title="studio-e2e"`) {
		t.Errorf("edit not persisted:\n%s", after)
	}
	// wait a bit for Vite to pick up the change, then check preview HTML reflects it
	deadline := time.Now().Add(10 * time.Second)
	reflected := false
	for time.Now().Before(deadline) {
		r2, err := http.Get(sess.URL)
		if err == nil {
			b, _ := io.ReadAll(r2.Body)
			r2.Body.Close()
			if strings.Contains(string(b), `title="studio-e2e"`) {
				reflected = true
				break
			}
		}
		time.Sleep(300 * time.Millisecond)
	}
	if !reflected {
		t.Errorf("preview did not reflect the source edit (Vite transform/HMR)")
	}

	u, err := svc.Undo()
	if err != nil || !u.OK {
		t.Fatalf("Undo: %+v %v", u, err)
	}
	afterUndo, _ := os.ReadFile(filepath.Join(tmp, "frontend", file))
	if string(afterUndo) != string(orig) {
		t.Errorf("undo did not restore the file")
	}
	rd, err := svc.Redo()
	if err != nil || !rd.OK {
		t.Fatalf("Redo: %+v %v", rd, err)
	}
	afterRedo, _ := os.ReadFile(filepath.Join(tmp, "frontend", file))
	if !strings.Contains(string(afterRedo), `title="studio-e2e"`) {
		t.Errorf("redo did not reapply the edit")
	}

	// Go window options edit
	win := info.Windows[0]
	updated, err := svc.UpdateWindowOptions(WindowOptionsUpdate{
		File: win.File, Offset: win.Offset,
		Values: map[string]any{"Title": "EyeCare E2E", "Width": float64(500)},
	})
	if err != nil {
		t.Fatalf("UpdateWindowOptions: %v", err)
	}
	if len(updated.Windows) == 0 || updated.Windows[0].Title != "EyeCare E2E" || updated.Windows[0].Width != 500 {
		t.Errorf("window options not updated: %+v", updated.Windows)
	}
	if _, err := svc.Undo(); err != nil {
		t.Fatalf("Undo go edit: %v", err)
	}
	mainSrc, _ := os.ReadFile(filepath.Join(tmp, "main.go"))
	if !regexp.MustCompile(`Title:\s+"EyeCare"`).Match(mainSrc) {
		t.Errorf("undo of Go edit failed:\n%s", mainSrc)
	}
	if err := svc.CloseProject(); err != nil {
		t.Fatalf("CloseProject: %v", err)
	}
}
