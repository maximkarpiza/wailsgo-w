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

func TestAIExtraTools(t *testing.T) {
	root := t.TempDir()
	front := filepath.Join(root, "frontend")
	if err := os.MkdirAll(filepath.Join(front, "src"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(front, "src", "tmp.txt"), []byte("hello\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "go.mod"), []byte("module testproj\n\ngo 1.22\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(front, "src", "multi.css"), []byte("a: 1;\nb: 2;\nc: 3;\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	svc := NewStudioService()
	svc.info = &project.ProjectInfo{
		Path:        root,
		FrontendDir: "frontend",
		Name:        "demo",
		Module:      "testproj",
		Windows:     []project.WindowInfo{{Name: "main", Title: "Demo"}},
		Services:    []project.ServiceInfo{{Name: "Svc", Methods: []project.ServiceMethod{{Name: "Do"}}}},
	}
	ctx := context.Background()

	// multi_edit: atomic validation + apply.
	args, _ := json.Marshal(map[string]any{
		"path": "src/multi.css",
		"edits": []map[string]any{
			{"old": "a: 1;", "new": "a: 10;"},
			{"old": "c: 3;", "new": "c: 30;"},
		},
	})
	out, err := svc.aiRunTool(ctx, "multi_edit", string(args))
	if err != nil || !strings.Contains(out, "применено правок: 2") {
		t.Fatalf("multi_edit = %q, %v", out, err)
	}
	raw, _ := os.ReadFile(filepath.Join(front, "src", "multi.css"))
	if string(raw) != "a: 10;\nb: 2;\nc: 30;\n" {
		t.Fatalf("multi_edit content = %q", string(raw))
	}
	// Atomic failure: second edit has no match -> file must stay unchanged.
	badArgs, _ := json.Marshal(map[string]any{
		"path": "src/multi.css",
		"edits": []map[string]any{
			{"old": "b: 2;", "new": "b: 20;"},
			{"old": "nope: 1;", "new": "x"},
		},
	})
	if _, err := svc.aiRunTool(ctx, "multi_edit", string(badArgs)); err == nil {
		t.Fatalf("multi_edit must fail on missing old")
	}
	raw, _ = os.ReadFile(filepath.Join(front, "src", "multi.css"))
	if string(raw) != "a: 10;\nb: 2;\nc: 30;\n" {
		t.Fatalf("multi_edit must be atomic, content = %q", string(raw))
	}

	// delete_file + undo + redo.
	out, err = svc.aiRunTool(ctx, "delete_file", `{"path":"src/tmp.txt"}`)
	if err != nil || !strings.Contains(out, "Удалён файл") {
		t.Fatalf("delete_file = %q, %v", out, err)
	}
	if _, statErr := os.Stat(filepath.Join(front, "src", "tmp.txt")); !os.IsNotExist(statErr) {
		t.Fatalf("file was not deleted")
	}
	res, err := svc.Undo()
	if err != nil || !res.OK {
		t.Fatalf("undo delete: %+v %v", res, err)
	}
	raw, _ = os.ReadFile(filepath.Join(front, "src", "tmp.txt"))
	if string(raw) != "hello\n" {
		t.Fatalf("undo delete content = %q", string(raw))
	}
	res, err = svc.Redo()
	if err != nil || !res.OK {
		t.Fatalf("redo delete: %+v %v", res, err)
	}
	if _, statErr := os.Stat(filepath.Join(front, "src", "tmp.txt")); !os.IsNotExist(statErr) {
		t.Fatalf("redo delete did not remove the file")
	}

	// project_info.
	out, err = svc.aiRunTool(ctx, "project_info", `{}`)
	if err != nil || !strings.Contains(out, `"demo"`) || !strings.Contains(out, `"Svc"`) || !strings.Contains(out, `"Do"`) || !strings.Contains(out, `"Demo"`) {
		t.Fatalf("project_info = %q, %v", out, err)
	}

	// search_text with regex.
	out, err = svc.aiRunTool(ctx, "search_text", `{"query":"^[ac]: \\d+;$","path":"src/multi.css","regex":true}`)
	if err != nil || !strings.Contains(out, "src/multi.css:1") || !strings.Contains(out, "src/multi.css:3") || strings.Contains(out, "src/multi.css:2") {
		t.Fatalf("search regex = %q, %v", out, err)
	}
	if _, err := svc.aiRunTool(ctx, "search_text", `{"query":"[","regex":true}`); err == nil {
		t.Fatalf("invalid regex must fail")
	}

	// go_doc.
	out, err = svc.aiRunTool(ctx, "go_doc", `{"symbol":"fmt.Println"}`)
	if err != nil || !strings.Contains(out, "func Println") {
		t.Fatalf("go_doc = %q, %v", out, err)
	}

	// fetch_url strips HTML.
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, "<html><head><title>Doc Title</title><style>body{color:red}</style></head><body><script>alert(1)</script><h1>Hello Docs</h1><p>Some text</p></body></html>")
	}))
	defer srv.Close()
	out, err = svc.aiRunTool(ctx, "fetch_url", fmt.Sprintf(`{"url":%q}`, srv.URL))
	if err != nil || !strings.Contains(out, "Doc Title") || !strings.Contains(out, "Hello Docs") || strings.Contains(out, "alert(1)") || strings.Contains(out, "<h1>") {
		t.Fatalf("fetch_url = %q, %v", out, err)
	}
	if _, err := svc.aiRunTool(ctx, "fetch_url", `{"url":"ftp://example.com/x"}`); err == nil {
		t.Fatalf("non-http url must be rejected")
	}
}

func TestProjectBindingsArgs(t *testing.T) {
	root := t.TempDir()
	svc := NewStudioService()
	svc.info = &project.ProjectInfo{Path: root, FrontendDir: "frontend"}
	if got := strings.Join(svc.projectBindingsArgs(), " "); got != "generate bindings" {
		t.Fatalf("args without taskfile = %q", got)
	}
	if err := os.MkdirAll(filepath.Join(root, "build"), 0o755); err != nil {
		t.Fatal(err)
	}
	taskfile := "    cmds:\n      - wails3 generate bindings -f '{{.BUILD_FLAGS}}' -clean=true -ts -i\n"
	if err := os.WriteFile(filepath.Join(root, "build", "Taskfile.yml"), []byte(taskfile), 0o644); err != nil {
		t.Fatal(err)
	}
	got := strings.Join(svc.projectBindingsArgs(), " ")
	for _, want := range []string{"-clean=true", "-ts", "-i"} {
		if !strings.Contains(got, want) {
			t.Fatalf("args = %q, want %s", got, want)
		}
	}
}

func TestAIReasoningEffortFallback(t *testing.T) {
	isolateAIConfig(t)
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "frontend"), 0o755); err != nil {
		t.Fatal(err)
	}
	var mu sync.Mutex
	requests := 0
	var second map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		mu.Lock()
		requests++
		n := requests
		if n == 2 {
			second = body
		}
		mu.Unlock()
		if n == 1 {
			if body["reasoning_effort"] != "high" {
				t.Errorf("first request reasoning_effort = %v", body["reasoning_effort"])
			}
			w.WriteHeader(http.StatusBadRequest)
			_ = json.NewEncoder(w).Encode(map[string]any{"error": map[string]any{"message": "Unsupported parameter: reasoning_effort", "type": "invalid_request_error"}})
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"content\":\"ок\"}}]}\n\ndata: [DONE]\n\n")
	}))
	defer srv.Close()
	svc := NewStudioService()
	svc.info = &project.ProjectInfo{Path: root, FrontendDir: "frontend"}
	cfg := AIConfig{Provider: aiProviderCustom, BaseURL: srv.URL, APIKey: "k", Model: "m", ReasoningEffort: "high"}
	if _, err := saveAIConfigRaw(cfg); err != nil {
		t.Fatal(err)
	}
	start, err := svc.AIChat(AIChatRequest{SessionID: "s", Messages: []AIChatMessage{{Role: "user", Content: "привет"}}})
	if err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(5 * time.Second)
	for {
		svc.mu.Lock()
		_, running := svc.aiCancels[start.ID]
		svc.mu.Unlock()
		if !running {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("timeout waiting for fallback; requests=%d", requests)
		}
		time.Sleep(20 * time.Millisecond)
	}
	mu.Lock()
	n := requests
	req2 := second
	mu.Unlock()
	if n < 2 {
		t.Fatalf("requests = %d, want >= 2 (fallback without reasoning_effort)", n)
	}
	if _, ok := req2["reasoning_effort"]; ok {
		t.Fatalf("second request still sends reasoning_effort: %v", req2["reasoning_effort"])
	}
}

func TestAIReasoningDefaults(t *testing.T) {
	isolateAIConfig(t)
	cfg := loadAIConfig()
	if cfg.Provider != aiProviderOpenCodeGo || cfg.ReasoningEffort != "high" {
		t.Fatalf("default config = %+v", cfg)
	}
	svc := NewStudioService()
	saved, err := svc.SaveAIConfig(AIConfig{Provider: aiProviderCustom, BaseURL: "http://x/v1", APIKey: "k", Model: "m"})
	if err != nil {
		t.Fatal(err)
	}
	if saved.ReasoningEffort != "auto" {
		t.Fatalf("custom provider default effort = %q", saved.ReasoningEffort)
	}
}
