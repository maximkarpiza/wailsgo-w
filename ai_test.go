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

func isolateAIConfig(t *testing.T) {
	t.Helper()
	t.Setenv("AppData", t.TempDir())
}

func TestAIConfigOAuthMerge(t *testing.T) {
	isolateAIConfig(t)
	svc := NewStudioService()
	base := AIConfig{
		Provider: aiProviderOpenCodeGo,
		BaseURL:  defaultAIBaseURL(aiProviderOpenCodeGo),
		AuthMode: aiAuthOAuth,
		Model:    "m1",
		OAuth: &AIOAuth{
			AccessToken:  "acc",
			RefreshToken: "ref",
			ExpiresAt:    time.Now().Add(time.Hour).UnixMilli(),
			OrgID:        "o1",
			Server:       aiConsoleServer,
		},
	}
	if _, err := saveAIConfigRaw(base); err != nil {
		t.Fatal(err)
	}

	// Saving from the form without OAuth fields must keep the browser session.
	saved, err := svc.SaveAIConfig(AIConfig{Provider: aiProviderOpenCodeGo, Model: "m2", AuthMode: aiAuthOAuth, CustomPrompt: "p"})
	if err != nil {
		t.Fatal(err)
	}
	if saved.AuthMode != aiAuthOAuth || saved.OAuth == nil || saved.OAuth.AccessToken != "acc" || saved.Model != "m2" {
		t.Fatalf("oauth session lost on save: %+v", saved)
	}
	if saved.BaseURL != defaultAIBaseURL(aiProviderOpenCodeGo) {
		t.Fatalf("base url = %q", saved.BaseURL)
	}
	token, org, err := aiResolveAuth(&saved)
	if err != nil || token != "acc" || org != "o1" {
		t.Fatalf("resolve oauth = %q, %q, %v", token, org, err)
	}

	// Manual key mode takes precedence over the stored OAuth session.
	saved, err = svc.SaveAIConfig(AIConfig{Provider: aiProviderOpenCodeGo, APIKey: "sk-test", Model: "m2", AuthMode: aiAuthKey})
	if err != nil {
		t.Fatal(err)
	}
	token, org, err = aiResolveAuth(&saved)
	if err != nil || token != "sk-test" || org != "" {
		t.Fatalf("resolve key = %q, %q, %v", token, org, err)
	}

	// Logout clears the browser session.
	saved, err = svc.AILogout()
	if err != nil || saved.OAuth != nil || saved.AuthMode != aiAuthKey {
		t.Fatalf("logout = %+v, %v", saved, err)
	}
}

func TestAIRefreshOAuth(t *testing.T) {
	isolateAIConfig(t)
	var mu sync.Mutex
	var grant string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/auth/device/token" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		mu.Lock()
		grant, _ = body["grant_type"].(string)
		mu.Unlock()
		if body["refresh_token"] == "bad" {
			w.WriteHeader(http.StatusBadRequest)
			_ = json.NewEncoder(w).Encode(map[string]any{"error": "invalid_grant"})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"access_token":  "acc-new",
			"refresh_token": "ref-new",
			"expires_in":    3600,
			"token_type":    "Bearer",
		})
	}))
	defer srv.Close()

	cfg := AIConfig{
		Provider: aiProviderOpenCodeGo,
		BaseURL:  defaultAIBaseURL(aiProviderOpenCodeGo),
		AuthMode: aiAuthOAuth,
		OAuth: &AIOAuth{
			AccessToken:  "old",
			RefreshToken: "good",
			ExpiresAt:    1,
			OrgID:        "org-1",
			Server:       srv.URL,
		},
	}
	if _, err := saveAIConfigRaw(cfg); err != nil {
		t.Fatal(err)
	}
	token, org, err := aiResolveAuth(&cfg)
	if err != nil {
		t.Fatalf("resolve: %v", err)
	}
	if token != "acc-new" || org != "org-1" {
		t.Fatalf("resolve = %q, %q", token, org)
	}
	mu.Lock()
	gotGrant := grant
	mu.Unlock()
	if gotGrant != "refresh_token" {
		t.Fatalf("grant_type = %q", gotGrant)
	}
	saved := loadAIConfig()
	if saved.OAuth == nil || saved.OAuth.AccessToken != "acc-new" || saved.OAuth.RefreshToken != "ref-new" {
		t.Fatalf("rotated tokens not persisted: %+v", saved.OAuth)
	}
	if saved.OAuth.ExpiresAt <= time.Now().UnixMilli() {
		t.Fatalf("expiresAt not updated: %d", saved.OAuth.ExpiresAt)
	}

	bad := cfg
	bad.OAuth = &AIOAuth{AccessToken: "old", RefreshToken: "bad", ExpiresAt: 1, Server: srv.URL}
	if _, _, err := aiResolveAuth(&bad); err == nil || !strings.Contains(err.Error(), "войдите через браузер") {
		t.Fatalf("invalid_grant error = %v", err)
	}
}

func TestAIBrowserLoginFlow(t *testing.T) {
	isolateAIConfig(t)
	var mu sync.Mutex
	polls := 0
	mux := http.NewServeMux()
	mux.HandleFunc("/console/auth/device/code", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("device/code method = %s", r.Method)
		}
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		if body["client_id"] != aiOAuthClientID {
			t.Errorf("client_id = %v", body["client_id"])
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"device_code":               "dev-123",
			"user_code":                 "ABCD-EFGH",
			"verification_uri":          "/console/device",
			"verification_uri_complete": "/console/device?user_code=ABCD-EFGH&client_id=opencode-cli",
			"expires_in":                30,
			"interval":                  1,
		})
	})
	mux.HandleFunc("/console/auth/device/token", func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		if body["device_code"] != "dev-123" || body["grant_type"] != aiDeviceGrantType {
			t.Errorf("token body = %v", body)
		}
		mu.Lock()
		polls++
		n := polls
		mu.Unlock()
		if n == 1 {
			w.WriteHeader(http.StatusBadRequest)
			_ = json.NewEncoder(w).Encode(map[string]any{"error": "authorization_pending", "error_description": "The authorization request is still pending"})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"access_token":  "acc-1",
			"refresh_token": "ref-1",
			"expires_in":    3600,
			"token_type":    "Bearer",
		})
	})
	mux.HandleFunc("/console/api/user", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer acc-1" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"id": "user-1", "email": "dev@example.com"})
	})
	mux.HandleFunc("/console/api/orgs", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer acc-1" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		_ = json.NewEncoder(w).Encode([]map[string]any{
			{"id": "org-b", "name": "Beta"},
			{"id": "org-a", "name": "Alpha"},
		})
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()
	old := aiConsoleServer
	aiConsoleServer = srv.URL + "/console"
	defer func() { aiConsoleServer = old }()

	svc := NewStudioService()
	start, err := svc.AIStartBrowserLogin()
	if err != nil {
		t.Fatalf("start: %v", err)
	}
	if start.UserCode != "ABCD-EFGH" || start.ID == "" {
		t.Fatalf("start = %+v", start)
	}
	wantURL := srv.URL + "/console/device?user_code=ABCD-EFGH&client_id=opencode-cli"
	if start.URL != wantURL {
		t.Fatalf("url = %q, want %q", start.URL, wantURL)
	}

	deadline := time.Now().Add(10 * time.Second)
	for {
		cfg := loadAIConfig()
		if cfg.OAuth != nil && cfg.OAuth.AccessToken == "acc-1" {
			if cfg.Provider != aiProviderOpenCodeGo || cfg.AuthMode != aiAuthOAuth {
				t.Fatalf("config = %+v", cfg)
			}
			if cfg.OAuth.Email != "dev@example.com" || cfg.OAuth.AccountID != "user-1" {
				t.Fatalf("oauth user = %+v", cfg.OAuth)
			}
			if cfg.OAuth.OrgID != "org-a" || cfg.OAuth.OrgName != "Alpha" {
				t.Fatalf("oauth org = %+v", cfg.OAuth)
			}
			if cfg.OAuth.RefreshToken != "ref-1" {
				t.Fatalf("refresh = %q", cfg.OAuth.RefreshToken)
			}
			if cfg.BaseURL != defaultAIBaseURL(aiProviderOpenCodeGo) {
				t.Fatalf("base url = %q", cfg.BaseURL)
			}
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("login did not complete: %+v", cfg)
		}
		time.Sleep(150 * time.Millisecond)
	}
}

func TestAIToolsReadSearchReplace(t *testing.T) {
	root := t.TempDir()
	front := filepath.Join(root, "frontend")
	mustWrite := func(rel, content string) {
		p := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	mustWrite("frontend/src/styles.css", ".btn {\r\n  color: red;\r\n  padding: 6px;\r\n}\r\n")
	mustWrite("frontend/src/pages/Settings.tsx", "export function A() {\n  return <button className=\"btn\">Проверить связь</button>;\n}\n")
	mustWrite("frontend/src/dup.css", "a: 1;\na: 1;\n")
	mustWrite("internal/app/x.go", "package app\n\nfunc X() {}\n")
	mustWrite("frontend/node_modules/lib/index.js", "color: red;\n")
	svc := NewStudioService()
	svc.info = &project.ProjectInfo{Path: root, FrontendDir: "frontend"}

	out, err := svc.aiRunTool(context.Background(), "read_file", `{"path":"src/pages/Settings.tsx"}`)
	if err != nil || !strings.Contains(out, "1: export function A()") || !strings.Contains(out, "2:   return <button") {
		t.Fatalf("read_file = %q, %v", out, err)
	}
	out, err = svc.aiRunTool(context.Background(), "read_file", `{"path":"frontend/src/pages/Settings.tsx"}`)
	if err != nil || !strings.Contains(out, "Проверить связь") {
		t.Fatalf("read_file with frontend/ prefix = %q, %v", out, err)
	}
	out, err = svc.aiRunTool(context.Background(), "read_file", `{"path":"internal/app/x.go"}`)
	if err != nil || !strings.Contains(out, "func X()") {
		t.Fatalf("read go file = %q, %v", out, err)
	}
	if _, err := svc.aiRunTool(context.Background(), "read_file", `{"path":"../outside.txt"}`); err == nil {
		t.Fatalf("path traversal must be rejected")
	}
	out, err = svc.aiRunTool(context.Background(), "search_text", `{"query":"color: red"}`)
	if err != nil || !strings.Contains(out, "src/styles.css:2") || strings.Contains(out, "node_modules") {
		t.Fatalf("search_text = %q, %v", out, err)
	}
	out, err = svc.aiRunTool(context.Background(), "list_files", `{}`)
	if err != nil || !strings.Contains(out, "src/styles.css") || strings.Contains(out, "node_modules") {
		t.Fatalf("list_files = %q, %v", out, err)
	}

	// Replace inside a CRLF file using an LF fragment; line endings must be preserved.
	args, _ := json.Marshal(map[string]any{"path": "src/styles.css", "old": "color: red;", "new": "color: blue;"})
	out, err = svc.aiRunTool(context.Background(), "replace_in_file", string(args))
	if err != nil || !strings.Contains(out, "Готово") || !strings.Contains(out, "строка 2") {
		t.Fatalf("replace_in_file = %q, %v", out, err)
	}
	raw, _ := os.ReadFile(filepath.Join(front, "src", "styles.css"))
	if string(raw) != ".btn {\r\n  color: blue;\r\n  padding: 6px;\r\n}\r\n" {
		t.Fatalf("crlf content = %q", string(raw))
	}
	if len(svc.undoStack) != 1 {
		t.Fatalf("undo stack = %d", len(svc.undoStack))
	}

	// Ambiguous match is rejected unless replace_all is set.
	args, _ = json.Marshal(map[string]any{"path": "src/dup.css", "old": "a: 1;", "new": "a: 2;"})
	if _, err := svc.aiRunTool(context.Background(), "replace_in_file", string(args)); err == nil || !strings.Contains(err.Error(), "2 раз") {
		t.Fatalf("ambiguous replace err = %v", err)
	}
	args, _ = json.Marshal(map[string]any{"path": "src/dup.css", "old": "a: 1;", "new": "a: 2;", "replace_all": true})
	if out, err := svc.aiRunTool(context.Background(), "replace_in_file", string(args)); err != nil || !strings.Contains(out, "2") {
		t.Fatalf("replace_all = %q, %v", out, err)
	}
	raw, _ = os.ReadFile(filepath.Join(front, "src", "dup.css"))
	if string(raw) != "a: 2;\na: 2;\n" {
		t.Fatalf("dup content = %q", string(raw))
	}
}

func TestAIAgentManyRounds(t *testing.T) {
	isolateAIConfig(t)
	root := t.TempDir()
	front := filepath.Join(root, "frontend")
	if err := os.MkdirAll(filepath.Join(front, "src"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(front, "src", "a.txt"), []byte("hello\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	var mu sync.Mutex
	requests := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		mu.Lock()
		requests++
		n := requests
		mu.Unlock()
		w.Header().Set("Content-Type", "text/event-stream")
		if n <= 15 {
			fmt.Fprintf(w, "data: {\"choices\":[{\"delta\":{\"tool_calls\":[{\"index\":0,\"id\":\"call_%d\",\"type\":\"function\",\"function\":{\"name\":\"read_file\",\"arguments\":\"{\\\"path\\\":\\\"src/a.txt\\\"}\"}}]}}]}\n\n", n)
		} else {
			fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"content\":\"Готово\"}}]}\n\n")
		}
		fmt.Fprint(w, "data: [DONE]\n\n")
	}))
	defer srv.Close()
	svc := NewStudioService()
	svc.info = &project.ProjectInfo{Path: root, FrontendDir: "frontend"}
	if _, err := saveAIConfigRaw(AIConfig{Provider: aiProviderCustom, BaseURL: srv.URL, APIKey: "k", Model: "m"}); err != nil {
		t.Fatal(err)
	}
	start, err := svc.AIChat(AIChatRequest{SessionID: "s", Messages: []AIChatMessage{{Role: "user", Content: "тест"}}})
	if err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(10 * time.Second)
	for {
		svc.mu.Lock()
		_, running := svc.aiCancels[start.ID]
		svc.mu.Unlock()
		if !running {
			break
		}
		if time.Now().After(deadline) {
			mu.Lock()
			n := requests
			mu.Unlock()
			t.Fatalf("agent did not finish; requests=%d", n)
		}
		time.Sleep(30 * time.Millisecond)
	}
	mu.Lock()
	n := requests
	mu.Unlock()
	if n < 16 {
		t.Fatalf("requests = %d, want >= 16 (no tool round cap)", n)
	}
}

func TestAIAgentToolLoop(t *testing.T) {
	isolateAIConfig(t)
	root := t.TempDir()
	front := filepath.Join(root, "frontend")
	if err := os.MkdirAll(filepath.Join(front, "src"), 0o755); err != nil {
		t.Fatal(err)
	}
	cssPath := filepath.Join(front, "src", "styles.css")
	if err := os.WriteFile(cssPath, []byte(".btn {\n  color: red;\n}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	var mu sync.Mutex
	requests := 0
	var secondReq map[string]any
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
			secondReq = body
		}
		mu.Unlock()
		w.Header().Set("Content-Type", "text/event-stream")
		if n == 1 {
			if _, ok := body["tools"]; !ok {
				t.Errorf("tools were not sent in the first request")
			}
			chunks := []string{
				`{"choices":[{"delta":{"tool_calls":[{"index":0,"id":"call_1","type":"function","function":{"name":"replace_in_file","arguments":"{\"path\":\"src/styles.css\",\"old\":\"color: red;\""}}]}}]}`,
				`{"choices":[{"delta":{"tool_calls":[{"index":0,"function":{"arguments":",\"new\":\"color: blue;\"}"}}]}}]}`,
				`{"choices":[{"delta":{},"finish_reason":"tool_calls"}]}`,
			}
			for _, c := range chunks {
				fmt.Fprintf(w, "data: %s\n\n", c)
			}
			fmt.Fprint(w, "data: [DONE]\n\n")
			return
		}
		fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"content\":\"Готово: цвет кнопки изменён.\"}}]}\n\n")
		fmt.Fprint(w, "data: [DONE]\n\n")
	}))
	defer srv.Close()

	svc := NewStudioService()
	svc.info = &project.ProjectInfo{Path: root, FrontendDir: "frontend"}
	cfg := AIConfig{Provider: aiProviderCustom, BaseURL: srv.URL, APIKey: "test-key", Model: "test-model"}
	if _, err := saveAIConfigRaw(cfg); err != nil {
		t.Fatal(err)
	}
	start, err := svc.AIChat(AIChatRequest{SessionID: "s1", Messages: []AIChatMessage{{Role: "user", Content: "Сделай кнопку синей"}}})
	if err != nil || start == nil || start.ID == "" {
		t.Fatalf("AIChat: %v", err)
	}
	deadline := time.Now().Add(5 * time.Second)
	for {
		raw, _ := os.ReadFile(cssPath)
		if strings.Contains(string(raw), "color: blue;") {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("file was not edited: %q", string(raw))
		}
		time.Sleep(40 * time.Millisecond)
	}
	deadline = time.Now().Add(3 * time.Second)
	for {
		mu.Lock()
		n := requests
		req2 := secondReq
		mu.Unlock()
		if n >= 2 && req2 != nil {
			msgs, _ := req2["messages"].([]any)
			foundTool := false
			for _, m := range msgs {
				mm, ok := m.(map[string]any)
				if !ok || mm["role"] != "tool" {
					continue
				}
				if strings.Contains(fmt.Sprint(mm["content"]), "Готово") {
					foundTool = true
				}
			}
			if !foundTool {
				t.Fatalf("tool result was not sent back to the model: %v", msgs)
			}
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("second request was not sent (requests=%d)", n)
		}
		time.Sleep(40 * time.Millisecond)
	}
}
