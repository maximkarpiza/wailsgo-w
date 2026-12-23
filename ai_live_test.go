package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"wailsgo/internal/project"
)

// TestLiveAIToolCalling hits the configured AI provider for real (OAuth/API key)
// and checks that the model calls replace_in_file to edit a temporary project.
// Run with AI_LIVE_TEST=1.
func TestLiveAIToolCalling(t *testing.T) {
	if os.Getenv("AI_LIVE_TEST") == "" {
		t.Skip("set AI_LIVE_TEST=1 to run against the configured provider")
	}
	cfg := loadAIConfig()
	if cfg.Model == "" || (cfg.APIKey == "" && cfg.OAuth == nil) {
		t.Skip("AI is not configured")
	}
	root := t.TempDir()
	front := filepath.Join(root, "frontend")
	if err := os.MkdirAll(filepath.Join(front, "src"), 0o755); err != nil {
		t.Fatal(err)
	}
	css := filepath.Join(front, "src", "styles.css")
	if err := os.WriteFile(css, []byte(".btn {\n  color: red;\n}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	svc := NewStudioService()
	svc.info = &project.ProjectInfo{Path: root, FrontendDir: "frontend"}
	msgs := []AIChatMessage{
		{Role: "system", Content: "Ты редактируешь файлы проекта через инструменты. Обязательно используй replace_in_file, чтобы внести правку, затем коротко ответь."},
		{Role: "user", Content: "В файле src/styles.css замени color: red; на color: blue; и больше ничего не меняй."},
	}
	start, err := svc.AIChat(AIChatRequest{SessionID: "live-test", Messages: msgs})
	if err != nil {
		t.Fatalf("AIChat: %v", err)
	}
	deadline := time.Now().Add(90 * time.Second)
	for {
		raw, _ := os.ReadFile(css)
		svc.mu.Lock()
		_, running := svc.aiCancels[start.ID]
		svc.mu.Unlock()
		if strings.Contains(string(raw), "color: blue;") {
			for i := 0; i < 100 && running; i++ {
				time.Sleep(100 * time.Millisecond)
				svc.mu.Lock()
				_, running = svc.aiCancels[start.ID]
				svc.mu.Unlock()
			}
			t.Logf("file edited: %q", string(raw))
			return
		}
		if !running {
			t.Fatalf("AI finished without editing the file; content=%q", string(raw))
		}
		if time.Now().After(deadline) {
			_ = svc.AIStop(start.ID)
			t.Fatalf("timeout waiting for edit; content=%q", string(raw))
		}
		time.Sleep(200 * time.Millisecond)
	}
}
