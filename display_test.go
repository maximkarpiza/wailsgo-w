package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"wailsgo/internal/project"
)

func TestSanitizeDisplayProfile(t *testing.T) {
	longName := strings.Repeat("я", 120)
	p := &DisplayProfile{
		WindowWidth:  100,
		WindowHeight: 5000,
		MinWidth:     800,
		MinHeight:    10,
		Zoom:         500,
		StartScreen:  "settings",
		Summary:      strings.Repeat("a", 700),
		Breakpoints: []DisplayBreakpoint{
			{MaxWidth: 100, Note: "too small"},
			{MaxWidth: 768, Note: strings.Repeat("b", 300)},
			{MaxWidth: 768, Note: "dup"},
			{MaxWidth: 5000, Note: "too big"},
		},
		Panels: []DisplayPanel{
			{Name: "", Kind: "panel"},
			{Name: longName, Kind: "", ClickSelector: "button\n.map", HowToOpen: strings.Repeat("c", 400), ClickText: strings.Repeat("d", 100)},
		},
		Notes: []string{"", strings.Repeat("e", 300)},
	}
	sanitizeDisplayProfile(p)
	if p.WindowWidth != 0 || p.WindowHeight != 0 || p.MinWidth != 800 || p.MinHeight != 0 || p.Zoom != 0 {
		t.Fatalf("sizes not sanitized: %+v", p)
	}
	if p.StartScreen != "" {
		t.Fatalf("startScreen = %q", p.StartScreen)
	}
	if len([]rune(p.Summary)) != 600 {
		t.Fatalf("summary len = %d", len([]rune(p.Summary)))
	}
	if len(p.Breakpoints) != 1 || p.Breakpoints[0].MaxWidth != 768 || len([]rune(p.Breakpoints[0].Note)) != 200 {
		t.Fatalf("breakpoints = %+v", p.Breakpoints)
	}
	if len(p.Panels) != 1 {
		t.Fatalf("panels = %+v", p.Panels)
	}
	pn := p.Panels[0]
	if len([]rune(pn.Name)) != 80 || pn.Kind != "panel" || pn.ClickSelector != "" || len([]rune(pn.HowToOpen)) != 300 || len([]rune(pn.ClickText)) != 80 {
		t.Fatalf("panel not sanitized: %+v", pn)
	}
	if len(p.Notes) != 1 || len([]rune(p.Notes[0])) != 240 {
		t.Fatalf("notes = %+v", p.Notes)
	}
}

func TestParseDisplayProfileJSON(t *testing.T) {
	raw := "Вот профиль:\n```json\n{\"summary\":\"ok\",\"windowWidth\":1280,\"panels\":[{\"name\":\"Карта\",\"kind\":\"map\",\"clickText\":\"Карта\"}]}\n```\nГотово."
	p, err := parseDisplayProfileJSON(raw)
	if err != nil {
		t.Fatal(err)
	}
	if p.Summary != "ok" || p.WindowWidth != 1280 || len(p.Panels) != 1 || p.Panels[0].ClickText != "Карта" {
		t.Fatalf("parsed = %+v", p)
	}
	// Garbage before and after the object is ignored.
	p, err = parseDisplayProfileJSON(`text before {"summary":"x"} trailing`)
	if err != nil || p.Summary != "x" {
		t.Fatalf("garbage parse = %+v, %v", p, err)
	}
	if _, err := parseDisplayProfileJSON("no json here"); err == nil {
		t.Fatalf("expected error for text without JSON")
	}
	if _, err := parseDisplayProfileJSON(`{"summary": `); err == nil {
		t.Fatalf("expected error for broken JSON")
	}
}

func TestDisplayFingerprintChanges(t *testing.T) {
	root := t.TempDir()
	front := filepath.Join(root, "frontend")
	if err := os.MkdirAll(filepath.Join(front, "src"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "main.go"), []byte("package main\nfunc main() {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	css := filepath.Join(front, "src", "app.css")
	if err := os.WriteFile(css, []byte(".app { color: red; }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	info := &project.ProjectInfo{Path: root, FrontendDir: "frontend"}
	fp1 := displayProjectFingerprint(info)
	if fp1 == "" {
		t.Fatalf("empty fingerprint")
	}
	if fp2 := displayProjectFingerprint(info); fp2 != fp1 {
		t.Fatalf("fingerprint is not deterministic: %s != %s", fp1, fp2)
	}
	if err := os.WriteFile(css, []byte(".app { color: blue; }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	fp2 := displayProjectFingerprint(info)
	if fp2 == fp1 {
		t.Fatalf("fingerprint did not change after editing a source file")
	}
	// Ignored folders do not affect the fingerprint.
	if err := os.MkdirAll(filepath.Join(front, "src", "node_modules"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(front, "src", "node_modules", "x.js"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if fp3 := displayProjectFingerprint(info); fp3 != fp2 {
		t.Fatalf("node_modules changed fingerprint")
	}
}

func TestDisplayProfileCacheRoundtrip(t *testing.T) {
	dir := t.TempDir()
	projectPath := filepath.Join(t.TempDir(), "proj")
	want := &DisplayProfile{
		ProjectPath:  projectPath,
		Fingerprint:  "fp-123",
		GeneratedAt:  1700000000000,
		Summary:      "приложение",
		WindowWidth:  1280,
		WindowHeight: 800,
		Fit:          true,
		StartScreen:  "/",
		Breakpoints:  []DisplayBreakpoint{{MaxWidth: 768, Note: "mobile"}},
		Panels:       []DisplayPanel{{Name: "Карта", Kind: "map", ClickText: "Карта", ClickSelector: "#map-btn"}},
		Notes:        []string{"заметка"},
	}
	if err := displaySaveProfile(dir, projectPath, want); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(displayProfileCacheFile(dir, projectPath)); err != nil {
		t.Fatalf("cache file missing: %v", err)
	}
	got, err := displayLoadProfile(dir, projectPath)
	if err != nil || got == nil {
		t.Fatalf("load: %v", err)
	}
	if got.Fingerprint != want.Fingerprint || got.WindowWidth != 1280 || len(got.Panels) != 1 || got.Panels[0].ClickSelector != "#map-btn" {
		t.Fatalf("loaded = %+v", got)
	}
	other := filepath.Join(t.TempDir(), "other")
	if _, err := displayLoadProfile(dir, other); err == nil {
		t.Fatalf("unexpected cache hit for another project")
	}
}

func TestDisplayAnalysisAILoop(t *testing.T) {
	isolateAIConfig(t)
	root := t.TempDir()
	front := filepath.Join(root, "frontend")
	if err := os.MkdirAll(filepath.Join(front, "src"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "main.go"), []byte("package main\nfunc main() {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(front, "src", "app.css"), []byte(".app{}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	var mu sync.Mutex
	requests := 0
	var second map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/chat/completions" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		mu.Lock()
		requests++
		n := requests
		if n == 2 {
			second = body
		}
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		if n == 1 {
			_ = json.NewEncoder(w).Encode(map[string]any{
				"choices": []map[string]any{{
					"message": map[string]any{
						"content": "",
						"tool_calls": []map[string]any{{
							"id":   "call_1",
							"type": "function",
							"function": map[string]any{
								"name":      "read_file",
								"arguments": `{"path":"main.go"}`,
							},
						}},
					},
				}},
			})
			return
		}
		content := "```json\n{\"summary\":\"Демо\",\"windowWidth\":1280,\"windowHeight\":800,\"windowWidthBad\":1,\"startScreen\":\"/\",\"panels\":[{\"name\":\"Карта\",\"kind\":\"map\",\"clickText\":\"Карта\"}]}\n```"
		_ = json.NewEncoder(w).Encode(map[string]any{
			"choices": []map[string]any{{
				"message": map[string]any{"content": content},
			}},
		})
	}))
	defer srv.Close()

	svc := NewStudioService()
	info := &project.ProjectInfo{
		Path:        root,
		FrontendDir: "frontend",
		Name:        "demo",
		Stack:       "wails",
		Windows:     []project.WindowInfo{{Name: "main", Width: 1024, Height: 768}},
		Services:    []project.ServiceInfo{{Name: "Svc", Methods: []project.ServiceMethod{{Name: "Do"}}}},
	}
	svc.info = info
	cfg := AIConfig{Provider: aiProviderCustom, BaseURL: srv.URL, APIKey: "k", Model: "m", ReasoningEffort: "auto"}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	p, err := svc.analyzeDisplayProfileWithAI(ctx, "display-test", cfg, "k", "", info)
	if err != nil {
		t.Fatalf("analyze: %v", err)
	}
	if p.Summary != "Демо" || p.WindowWidth != 1280 || p.WindowHeight != 800 || len(p.Panels) != 1 || p.Panels[0].Kind != "map" {
		t.Fatalf("profile = %+v", p)
	}
	mu.Lock()
	n := requests
	req2 := second
	mu.Unlock()
	if n != 2 {
		t.Fatalf("requests = %d, want 2", n)
	}
	raw, _ := json.Marshal(req2)
	if !strings.Contains(string(raw), "package main") || !strings.Contains(string(raw), `"role":"tool"`) {
		t.Fatalf("tool result was not sent back: %s", string(raw))
	}
	if strings.Contains(string(raw), "replace_in_file") {
		t.Fatalf("analysis request must expose only read-only tools")
	}
}

func TestDisplayFingerprintIgnoresStudioTempConfig(t *testing.T) {
	root := t.TempDir()
	front := filepath.Join(root, "frontend")
	if err := os.MkdirAll(filepath.Join(front, "src"), 0o755); err != nil {
		t.Fatal(err)
	}
	files := map[string]string{
		filepath.Join(root, "main.go"):         "package main\n",
		filepath.Join(root, "go.mod"):          "module demo\n",
		filepath.Join(front, "index.html"):     "<html></html>",
		filepath.Join(front, "package.json"):   "{}",
		filepath.Join(front, "src", "main.ts"): "console.log(1);",
	}
	for p, content := range files {
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	info := &project.ProjectInfo{Path: root, FrontendDir: "frontend"}
	fp1 := displayProjectFingerprint(info)
	_ = os.WriteFile(filepath.Join(front, ".wailsgo.vite.config.mts"), []byte("export default { server: { port: 1234 } }"), 0o644)
	_ = os.WriteFile(filepath.Join(front, ".wailsgo.vite.config.mts.timestamp-1.mjs"), []byte("temp"), 0o644)
	if fp2 := displayProjectFingerprint(info); fp2 != fp1 {
		t.Fatalf("studio temp config changed fingerprint: %s != %s", fp1, fp2)
	}
	_ = os.WriteFile(filepath.Join(front, "src", "main.ts"), []byte("console.log(2);"), 0o644)
	if fp3 := displayProjectFingerprint(info); fp3 == fp1 {
		t.Fatalf("source change must change fingerprint")
	}
}

func TestDisplayAnalysisFinalizesAfterToolLoop(t *testing.T) {
	root := t.TempDir()
	var mu sync.Mutex
	requests := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		mu.Lock()
		requests++
		n := requests
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		if _, hasTools := body["tools"]; hasTools {
			_ = json.NewEncoder(w).Encode(map[string]any{
				"choices": []map[string]any{{
					"message": map[string]any{
						"content": "",
						"tool_calls": []map[string]any{{
							"id":   fmt.Sprintf("call_%d", n),
							"type": "function",
							"function": map[string]any{
								"name":      "project_info",
								"arguments": "{}",
							},
						}},
					},
				}},
			})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"choices": []map[string]any{{
				"message": map[string]any{
					"content": `{"summary":"Готово","windowWidth":1340,"windowHeight":900,"panels":[{"name":"Карта","kind":"map","clickText":"Карта"}]}`,
				},
			}},
		})
	}))
	defer srv.Close()

	svc := NewStudioService()
	info := &project.ProjectInfo{Path: root, FrontendDir: "frontend", Name: "demo"}
	svc.info = info
	cfg := AIConfig{Provider: aiProviderCustom, BaseURL: srv.URL, APIKey: "k", Model: "m", ReasoningEffort: "auto"}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	p, err := svc.analyzeDisplayProfileWithAI(ctx, "display-loop", cfg, "k", "", info)
	if err != nil {
		t.Fatalf("analyze: %v", err)
	}
	if p.WindowWidth != 1340 || p.WindowHeight != 900 || len(p.Panels) != 1 || p.Summary != "Готово" {
		t.Fatalf("profile = %+v", p)
	}
	mu.Lock()
	n := requests
	mu.Unlock()
	if n != 6 {
		t.Fatalf("requests = %d, want 6 (5 tool rounds + final no-tools round)", n)
	}
}

func TestDisplayProfileFlow(t *testing.T) {
	isolateAIConfig(t)
	svc := NewStudioService()
	if _, err := svc.GetDisplayProfile(); err == nil {
		t.Fatalf("expected error without project")
	}
	if _, err := svc.AnalyzeDisplayProfile(true); err == nil {
		t.Fatalf("expected error without project")
	}
	root := t.TempDir()
	front := filepath.Join(root, "frontend")
	if err := os.MkdirAll(filepath.Join(front, "src"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(front, "src", "app.css"), []byte(".app{}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	svc.info = &project.ProjectInfo{Path: root, FrontendDir: "frontend", Name: "demo"}
	if p, err := svc.GetDisplayProfile(); err != nil || p != nil {
		t.Fatalf("empty cache = %+v, %v", p, err)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"choices": []map[string]any{{
				"message": map[string]any{"content": `{"summary":"Демо","windowWidth":1280,"windowHeight":800,"fit":true}`},
			}},
		})
	}))
	defer srv.Close()
	if _, err := saveAIConfigRaw(AIConfig{Provider: aiProviderCustom, BaseURL: srv.URL, APIKey: "k", Model: "m", ReasoningEffort: "auto", AnalyzeOnOpen: "always"}); err != nil {
		t.Fatal(err)
	}
	start, err := svc.AnalyzeDisplayProfile(true)
	if err != nil || start == nil || start.ID == "" || start.ID == "cached" {
		t.Fatalf("start = %+v, %v", start, err)
	}
	var cached *DisplayProfile
	deadline := time.Now().Add(5 * time.Second)
	for {
		p, err := svc.GetDisplayProfile()
		if err != nil {
			t.Fatal(err)
		}
		if p != nil {
			cached = p
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("profile was not cached")
		}
		time.Sleep(30 * time.Millisecond)
	}
	if cached.Summary != "Демо" || cached.WindowWidth != 1280 || !cached.Fit || cached.ProjectPath != root || cached.Fingerprint == "" || cached.GeneratedAt == 0 {
		t.Fatalf("cached = %+v", cached)
	}
	hit, err := svc.AnalyzeDisplayProfile(false)
	if err != nil || hit == nil || hit.ID != "cached" {
		t.Fatalf("cached start = %+v, %v", hit, err)
	}
	if err := svc.CancelDisplayAnalysis(); err != nil {
		t.Fatal(err)
	}
	svc.Shutdown()
}

func TestAIConfigAnalyzeOnOpen(t *testing.T) {
	isolateAIConfig(t)
	cfg := loadAIConfig()
	if cfg.AnalyzeOnOpen != "ask" {
		t.Fatalf("default analyzeOnOpen = %q", cfg.AnalyzeOnOpen)
	}
	svc := NewStudioService()
	saved, err := svc.SaveAIConfig(AIConfig{Provider: aiProviderCustom, BaseURL: "http://x/v1", APIKey: "k", Model: "m", AnalyzeOnOpen: " ALWAYS "})
	if err != nil || saved.AnalyzeOnOpen != "always" {
		t.Fatalf("saved = %+v, %v", saved, err)
	}
	saved, err = svc.SaveAIConfig(AIConfig{Provider: aiProviderCustom, BaseURL: "http://x/v1", APIKey: "k", Model: "m"})
	if err != nil || saved.AnalyzeOnOpen != "always" {
		t.Fatalf("empty value must keep existing: %+v, %v", saved, err)
	}
	saved, err = svc.SaveAIConfig(AIConfig{Provider: aiProviderCustom, BaseURL: "http://x/v1", APIKey: "k", Model: "m", AnalyzeOnOpen: "bogus"})
	if err != nil || saved.AnalyzeOnOpen != "ask" {
		t.Fatalf("invalid value must fall back to ask: %+v, %v", saved, err)
	}
	if got := loadAIConfig().AnalyzeOnOpen; got != "ask" {
		t.Fatalf("loaded = %q", got)
	}
}

func TestPreviewCommandBridgeWithoutApp(t *testing.T) {
	svc := NewStudioService()
	if _, err := svc.aiRunTool(context.Background(), "preview_snapshot", `{}`); err == nil || !strings.Contains(err.Error(), "приложение ещё не готово") {
		t.Fatalf("snapshot without app = %v", err)
	}
	if _, err := svc.aiRunTool(context.Background(), "preview_click", `{}`); err == nil || !strings.Contains(err.Error(), "selector или text") {
		t.Fatalf("click without args = %v", err)
	}
	if _, err := svc.aiRunTool(context.Background(), "preview_fill", `{"selector":"#q"}`); err == nil || !strings.Contains(err.Error(), "value") {
		t.Fatalf("fill without value = %v", err)
	}
	if err := svc.PreviewCommandResult("missing", true, "x", ""); err == nil || !strings.Contains(err.Error(), "неизвестная команда превью") {
		t.Fatalf("unknown command = %v", err)
	}
	if got := aiToolSummary("preview_snapshot", `{}`); got != "интерактивные элементы превью" {
		t.Fatalf("summary snapshot = %q", got)
	}
	if got := aiToolSummary("preview_click", `{"text":"Карта","selector":"#map"}`); got != "Карта" {
		t.Fatalf("summary click = %q", got)
	}
	if got := aiToolSummary("preview_click", `{"selector":"#map"}`); got != "#map" {
		t.Fatalf("summary click selector = %q", got)
	}
	if got := aiToolSummary("preview_fill", `{"selector":"#q","value":"Москва"}`); got != "#q = Москва" {
		t.Fatalf("summary fill = %q", got)
	}
	if got := aiToolSummary("preview_fill", `{"text":"Поиск","value":"дом"}`); got != "Поиск = дом" {
		t.Fatalf("summary fill text = %q", got)
	}
	if got := aiToolSummary("preview_snapshot", `{}`); got == "" {
		t.Fatalf("empty snapshot summary")
	}
	svc.Shutdown()
}
