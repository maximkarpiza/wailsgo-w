package preview

import (
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"wailsgo/internal/project"
	"wailsgo/internal/rewrite"
)

// Live integration test: STUDIO_LIVE_TEST=1 go test ./internal/preview -run TestLive -v
func TestLivePreviewEyecare(t *testing.T) {
	if os.Getenv("STUDIO_LIVE_TEST") == "" {
		t.Skip("set STUDIO_LIVE_TEST=1 to run live preview test")
	}
	projectPath := os.Getenv("STUDIO_TEST_PROJECT")
	if projectPath == "" {
		projectPath = `C:\projects\eyecare`
	}
	info, err := project.Scan(projectPath)
	if err != nil {
		t.Fatalf("scan: %v", err)
	}
	engineDir, err := rewrite.FindEngineDir()
	if err != nil {
		t.Fatalf("engine dir: %v", err)
	}
	m := NewManager(Options{
		ProjectRoot:    info.Path,
		FrontendDir:    filepath.Join(info.Path, filepath.FromSlash(info.FrontendDir)),
		FrontendRel:    info.FrontendDir,
		EngineDir:      engineDir,
		ViteConfig:     info.ViteConfig,
		PackageManager: info.PackageManager,
		AppName:        info.Name,
	})
	defer m.Stop("")
	sess, err := m.Start("windows", "/")
	if err != nil {
		t.Fatalf("start preview: %v\nlogs:\n%s", err, strings.Join(m.Logs(), "\n"))
	}
	t.Logf("session: url=%s backend=%s warning=%s", sess.URL, sess.Backend, sess.Warning)
	if sess.Backend != "real" {
		t.Errorf("expected real Go backend, got %q; warning: %s\nlogs:\n%s", sess.Backend, sess.Warning, strings.Join(m.Logs(), "\n"))
	}
	resp, err := http.Get(sess.URL)
	if err != nil {
		t.Fatalf("GET preview: %v", err)
	}
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	html := string(body)
	if !strings.Contains(html, "__STUDIO_TARGET__") {
		t.Errorf("inspector config not injected into HTML:\n%s", html[:min(len(html), 600)])
	}
	if !strings.Contains(html, "data-studio-id=") {
		t.Errorf("instrumentation attributes missing in HTML:\n%s", html[:min(len(html), 800)])
	}
	if sess.BackendPort > 0 {
		// runtime endpoint through proxy
		r2, err := http.Get("http://127.0.0.1:" + itoa(sess.Port) + "/wails/custom.js")
		if err != nil {
			t.Errorf("GET /wails/custom.js: %v", err)
		} else {
			b, _ := io.ReadAll(r2.Body)
			r2.Body.Close()
			if r2.StatusCode != 200 || !strings.Contains(string(b), "WebSocket") {
				t.Errorf("backend proxy /wails/custom.js status=%d body=%s", r2.StatusCode, string(b)[:min(len(b), 200)])
			}
		}
		if strings.Contains(strings.ToLower(projectPath), "eyecare") {
			// real Go binding call through the proxy: EyeCareService.GetState (methodID 3099880424)
			callBody := `{"object":0,"method":0,"args":{"methodID":3099880424,"args":[],"call-id":"studio-test"}}`
			r3, err := http.Post("http://127.0.0.1:"+itoa(sess.Port)+"/wails/runtime", "application/json", strings.NewReader(callBody))
			if err != nil {
				t.Errorf("POST /wails/runtime: %v", err)
			} else {
				b, _ := io.ReadAll(r3.Body)
				r3.Body.Close()
				t.Logf("GetState response status=%d body=%s", r3.StatusCode, string(b))
				if r3.StatusCode != 200 || !strings.Contains(string(b), "darkTheme") {
					t.Errorf("real Go binding call failed: status=%d body=%s", r3.StatusCode, string(b))
				}
			}
		}
	}
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	digits := ""
	for n > 0 {
		digits = string(rune('0'+n%10)) + digits
		n /= 10
	}
	return digits
}

// STUDIO_SERVE_PREVIEW=1 STUDIO_TEST_PROJECT=C:\projects\pogoda-w go test ./internal/preview -run TestServePreview -v -timeout 180s
// Starts preview and keeps it alive for browser diagnostics, writing the URL to a temp file.
func TestServePreview(t *testing.T) {
	if os.Getenv("STUDIO_SERVE_PREVIEW") == "" {
		t.Skip("set STUDIO_SERVE_PREVIEW=1")
	}
	projectPath := os.Getenv("STUDIO_TEST_PROJECT")
	if projectPath == "" {
		t.Fatal("STUDIO_TEST_PROJECT is required")
	}
	target := os.Getenv("STUDIO_TEST_TARGET")
	if target == "" {
		target = "windows"
	}
	info, err := project.Scan(projectPath)
	if err != nil {
		t.Fatalf("scan: %v", err)
	}
	engineDir, err := rewrite.FindEngineDir()
	if err != nil {
		t.Fatalf("engine dir: %v", err)
	}
	m := NewManager(Options{
		ProjectRoot: info.Path, FrontendDir: filepath.Join(info.Path, filepath.FromSlash(info.FrontendDir)),
		FrontendRel: info.FrontendDir, EngineDir: engineDir, ViteConfig: info.ViteConfig,
		PackageManager: info.PackageManager, AppName: info.Name,
	})
	defer m.Stop("")
	entry := "/"
	if target == "windows" && len(info.Windows) > 0 {
		entry = info.Windows[0].URL
	}
	sess, err := m.Start(target, entry)
	if err != nil {
		t.Fatalf("start preview: %v\nlogs:\n%s", err, strings.Join(m.Logs(), "\n"))
	}
	t.Logf("session: %+v", sess)
	urlFile := filepath.Join(os.TempDir(), "studio-preview-url.txt")
	stopFile := filepath.Join(os.TempDir(), "studio-preview-stop.txt")
	_ = os.WriteFile(urlFile, []byte(sess.URL), 0o644)
	_ = os.Remove(stopFile)
	deadline := time.Now().Add(150 * time.Second)
	for time.Now().Before(deadline) {
		if _, err := os.Stat(stopFile); err == nil {
			break
		}
		time.Sleep(500 * time.Millisecond)
	}
	_ = os.Remove(urlFile)
	_ = os.Remove(stopFile)
}
