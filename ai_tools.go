package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io"
	"io/fs"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"wailsgo/internal/hidden"
	"wailsgo/internal/project"
)

var (
	aiReTitle  = regexp.MustCompile(`(?is)<title[^>]*>(.*?)</title>`)
	aiReScript = regexp.MustCompile(`(?is)<script[^>]*>.*?</script>`)
	aiReStyle  = regexp.MustCompile(`(?is)<style[^>]*>.*?</style>`)
	aiReTag    = regexp.MustCompile(`(?s)<[^>]+>`)
	aiReSpaces = regexp.MustCompile(`[ \t]+`)
	aiReBlank  = regexp.MustCompile(`\n[ \t]*\n[ \t]*\n+`)
)

func aiClip(s string, max int) string {
	if max <= 0 || len(s) <= max {
		return s
	}
	cut := s[:max]
	for len(cut) > 0 && !utf8.ValidString(cut) {
		cut = cut[:len(cut)-1]
	}
	return cut
}

var errAIStopWalk = errors.New("stop walk")

func aiToolDefinitions() []map[string]any {
	return []map[string]any{
		{
			"type": "function",
			"function": map[string]any{
				"name":        "read_file",
				"description": "Read a project source file. `path` is relative to the frontend folder (e.g. src/pages/Settings.tsx) or to the project root (e.g. internal/app/services.go). Returns lines with 1-based line numbers. Use start_line/end_line to read a slice of a large file.",
				"parameters": map[string]any{
					"type": "object",
					"properties": map[string]any{
						"path":       map[string]any{"type": "string", "description": "File path, e.g. src/pages/Settings.tsx"},
						"start_line": map[string]any{"type": "integer", "description": "First line (1-based), optional"},
						"end_line":   map[string]any{"type": "integer", "description": "Last line (inclusive), optional"},
					},
					"required": []string{"path"},
				},
			},
		},
		{
			"type": "function",
			"function": map[string]any{
				"name":        "search_text",
				"description": "Search for text in project source files (skips node_modules, dist, build, .git and binary files). Returns matches as file:line: text. By default `query` is a literal case-sensitive substring; set `regex` to true to use a Go regular expression (e.g. `func\\s+\\(.*\\)\\s+List`).",
				"parameters": map[string]any{
					"type": "object",
					"properties": map[string]any{
						"query": map[string]any{"type": "string", "description": "Text (or regular expression when regex=true) to search for"},
						"path":  map[string]any{"type": "string", "description": "Optional subfolder or file to limit the search, e.g. src or src/styles.css"},
						"regex": map[string]any{"type": "boolean", "description": "Treat query as a Go regular expression"},
					},
					"required": []string{"query"},
				},
			},
		},
		{
			"type": "function",
			"function": map[string]any{
				"name":        "list_files",
				"description": "List project source files (relative paths). Optional `path` limits the listing to a subfolder.",
				"parameters": map[string]any{
					"type": "object",
					"properties": map[string]any{
						"path": map[string]any{"type": "string", "description": "Optional subfolder, e.g. src/pages"},
					},
				},
			},
		},
		{
			"type": "function",
			"function": map[string]any{
				"name":        "replace_in_file",
				"description": "Edit a project file: replace an exact text fragment `old` with `new` and save it. `old` must match the file exactly (indentation, quotes and line breaks included) and be unique unless replace_all=true. Always read the file first with read_file to copy the exact fragment. Returns a confirmation with the line number.",
				"parameters": map[string]any{
					"type": "object",
					"properties": map[string]any{
						"path":        map[string]any{"type": "string", "description": "File path, e.g. src/pages/Settings.tsx"},
						"old":         map[string]any{"type": "string", "description": "Exact existing text to replace"},
						"new":         map[string]any{"type": "string", "description": "Replacement text (empty string removes the fragment)"},
						"replace_all": map[string]any{"type": "boolean", "description": "Replace every occurrence instead of requiring a unique match"},
					},
					"required": []string{"path", "old", "new"},
				},
			},
		},
		{
			"type": "function",
			"function": map[string]any{
				"name":        "create_file",
				"description": "Create a new file in the project (fails if the file already exists). Go files are relative to the project root (e.g. internal/app/new_service.go); frontend files use paths like src/components/Foo.vue. Parent folders are created automatically.",
				"parameters": map[string]any{
					"type": "object",
					"properties": map[string]any{
						"path":    map[string]any{"type": "string", "description": "New file path, e.g. internal/app/foo_test.go or src/lib/util.ts"},
						"content": map[string]any{"type": "string", "description": "Full file content"},
					},
					"required": []string{"path", "content"},
				},
			},
		},
		{
			"type": "function",
			"function": map[string]any{
				"name":        "go_outline",
				"description": "Outline the Go code of the project: packages, files, types, functions, methods, consts and vars with line numbers and signatures (parsed with go/parser). Optional `path` limits to a package folder (e.g. internal/app) and `query` filters symbols by name.",
				"parameters": map[string]any{
					"type": "object",
					"properties": map[string]any{
						"path":  map[string]any{"type": "string", "description": "Optional package folder relative to the project root, e.g. internal/app"},
						"query": map[string]any{"type": "string", "description": "Optional substring to filter symbol names"},
					},
				},
			},
		},
		{
			"type": "function",
			"function": map[string]any{
				"name":        "go_build",
				"description": "Quick Go-only compile check: run `go build` on the project packages and return the output (compilation errors included). Without `path` builds all project packages, skipping Wails template dirs under build/ (e.g. build/ios has no main function). For the full Wails application build (frontend + bindings + exe) use wails_build.",
				"parameters": map[string]any{
					"type": "object",
					"properties": map[string]any{
						"path": map[string]any{"type": "string", "description": "Optional package pattern, e.g. ./internal/app/..."},
					},
				},
			},
		},
		{
			"type": "function",
			"function": map[string]any{
				"name":        "wails_build",
				"description": "Build the whole Wails project properly: runs `wails3 build` in the project root (frontend build, binding generation, Go compilation with production tags, Windows resources and the final exe). Use it for final verification after changes; it can take a minute.",
				"parameters": map[string]any{
					"type":       "object",
					"properties": map[string]any{},
				},
			},
		},
		{
			"type": "function",
			"function": map[string]any{
				"name":        "go_vet",
				"description": "Run `go vet` in the project root and return the output. Without `path` checks all project packages, skipping Wails template dirs under build/.",
				"parameters": map[string]any{
					"type": "object",
					"properties": map[string]any{
						"path": map[string]any{"type": "string", "description": "Optional package pattern, default ./..."},
					},
				},
			},
		},
		{
			"type": "function",
			"function": map[string]any{
				"name":        "go_test",
				"description": "Run `go test` in the project root and return the output with pass/fail details. Without `path` tests all project packages, skipping Wails template dirs under build/; `run` is an optional -run regexp; `verbose` adds -v.",
				"parameters": map[string]any{
					"type": "object",
					"properties": map[string]any{
						"path":    map[string]any{"type": "string", "description": "Optional package pattern, default ./..."},
						"run":     map[string]any{"type": "string", "description": "Optional -run regexp for test names"},
						"verbose": map[string]any{"type": "boolean", "description": "Add -v for verbose output"},
					},
				},
			},
		},
		{
			"type": "function",
			"function": map[string]any{
				"name":        "go_fmt",
				"description": "Format Go code with gofmt. With `path` (a .go file) formats and saves that file; without it runs `go fmt ./...` for the whole project.",
				"parameters": map[string]any{
					"type": "object",
					"properties": map[string]any{
						"path": map[string]any{"type": "string", "description": "Optional .go file relative to the project root, e.g. internal/app/services.go"},
					},
				},
			},
		},
		{
			"type": "function",
			"function": map[string]any{
				"name":        "go_bindings",
				"description": "Regenerate Wails TypeScript bindings with `wails3 generate bindings` in the project root (after adding or changing exported Go service methods). Automatically reuses the flags from the project's Taskfile (e.g. -ts -i) so the binding language matches the frontend. Returns the command output.",
				"parameters": map[string]any{
					"type":       "object",
					"properties": map[string]any{},
				},
			},
		},
		{
			"type": "function",
			"function": map[string]any{
				"name":        "run_command",
				"description": "Run a console command non-interactively (PowerShell 7 pwsh on Windows, stdin closed, GIT_EDITOR=true, CI=1) and return its output, exit status and duration. Use it for git status/diff/log, npm/node scripts, go/wails3 commands, directory listings and other CLI checks. `cwd` is optional: project root by default; 'frontend', 'frontend/src' or 'src' for the frontend folder; relative subfolders like 'internal/app' are allowed. `timeout_seconds` defaults to 60 (max 300); on timeout the whole process tree is killed. NEVER use it for long-running servers or watch/dev modes (wails3 dev, wails3 run, npm run dev, npm start, vite, go run of the GUI app) or interactive prompts (npm init, git rebase -i, editors) — they hang until timeout; use wails_build / go_build / go_test / go vet / go_bindings instead.",
				"parameters": map[string]any{
					"type": "object",
					"properties": map[string]any{
						"command":         map[string]any{"type": "string", "description": "Command line to run in PowerShell (pwsh). Use non-interactive flags (e.g. -y, --yes)."},
						"cwd":             map[string]any{"type": "string", "description": "Optional working directory: project root by default; 'frontend', 'frontend/src', 'src', 'internal/app' etc."},
						"timeout_seconds": map[string]any{"type": "integer", "description": "Optional timeout in seconds (default 60, max 300)"},
					},
					"required": []string{"command"},
				},
			},
		},
		{
			"type": "function",
			"function": map[string]any{
				"name":        "delete_file",
				"description": "Delete a file inside the project (undoable with Ctrl+Z; recreates the file on undo). Fails for folders and paths outside the project.",
				"parameters": map[string]any{
					"type": "object",
					"properties": map[string]any{
						"path": map[string]any{"type": "string", "description": "File path relative to frontend (src/...) or the project root"},
					},
					"required": []string{"path"},
				},
			},
		},
		{
			"type": "function",
			"function": map[string]any{
				"name":        "multi_edit",
				"description": "Apply several exact text replacements to ONE file in a single call. Atomic: every replacement is validated first (old must match exactly, unique unless replace_all), then the file is written once and saved to undo. Use after read_file when you need to change multiple places in the same file — faster and safer than several replace_in_file calls.",
				"parameters": map[string]any{
					"type": "object",
					"properties": map[string]any{
						"path": map[string]any{"type": "string", "description": "File path, e.g. src/pages/Settings.tsx"},
						"edits": map[string]any{
							"type":        "array",
							"description": "List of replacements applied in order",
							"items": map[string]any{
								"type": "object",
								"properties": map[string]any{
									"old":         map[string]any{"type": "string", "description": "Exact existing text"},
									"new":         map[string]any{"type": "string", "description": "Replacement text"},
									"replace_all": map[string]any{"type": "boolean", "description": "Replace every occurrence"},
								},
								"required": []string{"old", "new"},
							},
						},
					},
					"required": []string{"path", "edits"},
				},
			},
		},
		{
			"type": "function",
			"function": map[string]any{
				"name":        "project_info",
				"description": "Get the current project structure as JSON: name, module, stack, Wails version, frontend dir, targets, windows (with options), Go services and their methods, screens/routes, stylesheets, CSS variables, Go files, entry files, warnings. Use it before changing project-level things (windows, services, routes) instead of re-reading files.",
				"parameters": map[string]any{
					"type":       "object",
					"properties": map[string]any{},
				},
			},
		},
		{
			"type": "function",
			"function": map[string]any{
				"name":        "go_doc",
				"description": "Show Go documentation via `go doc` (offline, from the installed toolchain and project packages). `symbol` examples: 'fmt.Println', 'net/http.Server', 'encoding/json.Marshal', './internal/app.Service', 'wailsgo/internal/app'. Set `all` to true for full docs of a package/symbol.",
				"parameters": map[string]any{
					"type": "object",
					"properties": map[string]any{
						"symbol": map[string]any{"type": "string", "description": "Package path, symbol or method, e.g. fmt.Println"},
						"all":    map[string]any{"type": "boolean", "description": "Pass -all to go doc"},
					},
					"required": []string{"symbol"},
				},
			},
		},
		{
			"type": "function",
			"function": map[string]any{
				"name":        "fetch_url",
				"description": "Fetch an http(s) URL and return readable text (HTML scripts/styles/tags stripped, title extracted, output capped ~24k chars). Use it to read documentation (Go, Wails 3, MDN, library docs) or to check a public page; timeouts 25s.",
				"parameters": map[string]any{
					"type": "object",
					"properties": map[string]any{
						"url": map[string]any{"type": "string", "description": "http:// or https:// URL"},
					},
					"required": []string{"url"},
				},
			},
		},
		{
			"type": "function",
			"function": map[string]any{
				"name":        "preview_snapshot",
				"description": "Get a snapshot of the running preview: URL, title, visible interactive elements (buttons, links, inputs, tabs) with text, tag, selector and id, open dialogs and maps (leaflet/maplibre). Use it before clicking to find what to click.",
				"parameters": map[string]any{
					"type":       "object",
					"properties": map[string]any{},
				},
			},
		},
		{
			"type": "function",
			"function": map[string]any{
				"name":        "preview_click",
				"description": "Click a button, link, tab, input or another interactive element in the running preview (for example to open a map or a dialog). Provide `selector` (CSS selector) or `text` (visible text/aria-label/title of the button); at least one is required. `index` (default 0) picks among multiple matches. Returns what was clicked and which dialogs are open.",
				"parameters": map[string]any{
					"type": "object",
					"properties": map[string]any{
						"selector": map[string]any{"type": "string", "description": "CSS selector of the element, optional"},
						"text":     map[string]any{"type": "string", "description": "Visible text, aria-label or title of the element, optional"},
						"index":    map[string]any{"type": "integer", "description": "Index among multiple matches, default 0"},
					},
				},
			},
		},
		{
			"type": "function",
			"function": map[string]any{
				"name":        "preview_fill",
				"description": "Fill an input field in the running preview. Provide `selector` (CSS selector) or `text` (label, placeholder or aria-label of the field) and the required string `value`.",
				"parameters": map[string]any{
					"type": "object",
					"properties": map[string]any{
						"selector": map[string]any{"type": "string", "description": "CSS selector of the input field, optional"},
						"text":     map[string]any{"type": "string", "description": "Label, placeholder or aria-label of the field, optional"},
						"value":    map[string]any{"type": "string", "description": "Text to type into the field"},
					},
					"required": []string{"value"},
				},
			},
		},
	}
}

func aiArgString(args map[string]any, key string) string {
	if args == nil {
		return ""
	}
	v, ok := args[key]
	if !ok || v == nil {
		return ""
	}
	switch t := v.(type) {
	case string:
		return t
	case float64:
		return fmt.Sprintf("%v", t)
	case bool:
		if t {
			return "true"
		}
		return "false"
	}
	return fmt.Sprint(v)
}

func aiArgInt(args map[string]any, key string, def int) int {
	if args == nil {
		return def
	}
	v, ok := args[key]
	if !ok || v == nil {
		return def
	}
	switch t := v.(type) {
	case float64:
		return int(t)
	case int:
		return t
	case string:
		var n int
		if _, err := fmt.Sscanf(strings.TrimSpace(t), "%d", &n); err == nil {
			return n
		}
	}
	return def
}

func aiArgBool(args map[string]any, key string) bool {
	if args == nil {
		return false
	}
	v, ok := args[key]
	if !ok || v == nil {
		return false
	}
	switch t := v.(type) {
	case bool:
		return t
	case string:
		return strings.EqualFold(strings.TrimSpace(t), "true")
	case float64:
		return t != 0
	}
	return false
}

func aiToolSummary(name, rawArgs string) string {
	var args map[string]any
	_ = json.Unmarshal([]byte(rawArgs), &args)
	switch name {
	case "read_file", "replace_in_file", "delete_file":
		return aiArgString(args, "path")
	case "multi_edit":
		path := aiArgString(args, "path")
		if list, ok := args["edits"].([]any); ok {
			return fmt.Sprintf("%s (%d правок)", path, len(list))
		}
		return path
	case "search_text":
		q := aiArgString(args, "query")
		if p := aiArgString(args, "path"); p != "" {
			return q + " (" + p + ")"
		}
		return q
	case "list_files":
		if p := aiArgString(args, "path"); p != "" {
			return p
		}
		return "."
	case "create_file":
		return aiArgString(args, "path")
	case "go_outline":
		if q := aiArgString(args, "query"); q != "" {
			if p := aiArgString(args, "path"); p != "" {
				return q + " (" + p + ")"
			}
			return q
		}
		if p := aiArgString(args, "path"); p != "" {
			return p
		}
		return "все пакеты"
	case "go_build", "go_vet", "go_test", "go_fmt":
		if p := aiArgString(args, "path"); p != "" {
			return p
		}
		return "пакеты проекта"
	case "wails_build":
		return "wails3 build"
	case "go_bindings":
		return "wails3 generate bindings"
	case "run_command":
		cmd := strings.TrimSpace(aiArgString(args, "command"))
		if cwd := strings.TrimSpace(aiArgString(args, "cwd")); cwd != "" {
			return cmd + "  (" + cwd + ")"
		}
		return cmd
	case "project_info":
		return "структура проекта"
	case "go_doc":
		return aiArgString(args, "symbol")
	case "fetch_url":
		return aiArgString(args, "url")
	case "preview_snapshot":
		return "интерактивные элементы превью"
	case "preview_click":
		if t := strings.TrimSpace(aiArgString(args, "text")); t != "" {
			return t
		}
		return aiArgString(args, "selector")
	case "preview_fill":
		target := strings.TrimSpace(aiArgString(args, "text"))
		if target == "" {
			target = aiArgString(args, "selector")
		}
		return target + " = " + aiArgString(args, "value")
	}
	return ""
}

func aiWithin(root, p string) bool {
	rel, err := filepath.Rel(root, p)
	if err != nil {
		return false
	}
	return rel == "." || (rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)))
}

// aiResolvePath resolves a model-supplied path (frontend-relative or project-relative)
// to an absolute path inside the open project.
func (s *StudioService) aiResolvePath(rel string) (abs string, display string, err error) {
	if s.info == nil {
		return "", "", errors.New("проект не открыт")
	}
	clean := strings.TrimSpace(strings.ReplaceAll(rel, "\\", "/"))
	clean = strings.TrimPrefix(clean, "./")
	clean = strings.TrimPrefix(clean, "/")
	if clean == "" {
		return "", "", errors.New("не указан путь файла")
	}
	if strings.Contains(clean, "\x00") {
		return "", "", errors.New("некорректный путь")
	}
	root := filepath.Clean(s.info.Path)
	frontend := filepath.Clean(s.frontendAbs())
	var candidates []string
	if strings.HasPrefix(clean, "frontend/") {
		candidates = append(candidates, filepath.Join(root, filepath.FromSlash(clean)))
		candidates = append(candidates, filepath.Join(frontend, filepath.FromSlash(strings.TrimPrefix(clean, "frontend/"))))
	} else {
		candidates = append(candidates, filepath.Join(frontend, filepath.FromSlash(clean)))
		candidates = append(candidates, filepath.Join(root, filepath.FromSlash(clean)))
	}
	for _, p := range candidates {
		p = filepath.Clean(p)
		if !aiWithin(root, p) {
			continue
		}
		if st, statErr := os.Stat(p); statErr == nil && !st.IsDir() {
			return p, aiDisplayPath(root, frontend, p), nil
		}
	}
	return "", "", fmt.Errorf("файл не найден: %s (укажи путь относительно frontend, например src/pages/Settings.tsx, или корня проекта)", rel)
}

func aiDisplayPath(root, frontend, abs string) string {
	if rel, err := filepath.Rel(frontend, abs); err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return filepath.ToSlash(rel)
	}
	if rel, err := filepath.Rel(root, abs); err == nil {
		return filepath.ToSlash(rel)
	}
	return filepath.ToSlash(abs)
}

func aiSkipDir(name string) bool {
	switch name {
	case "node_modules", ".git", "dist", "build", "bin", ".codegraph", ".wailsgo", ".wailsstudio", "coverage", "vendor", ".idea", ".vscode", "bindings":
		return true
	}
	return false
}

func aiSkipFile(name string) bool {
	ext := strings.ToLower(filepath.Ext(name))
	switch ext {
	case ".png", ".jpg", ".jpeg", ".gif", ".webp", ".ico", ".bmp", ".woff", ".woff2", ".ttf", ".otf",
		".exe", ".dll", ".so", ".dylib", ".zip", ".gz", ".7z", ".rar", ".pdf", ".mp4", ".mp3", ".wav",
		".wasm", ".syso", ".db", ".sqlite", ".lock":
		return true
	}
	return false
}

func (s *StudioService) aiToolReadFile(args map[string]any) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	abs, disp, err := s.aiResolvePath(aiArgString(args, "path"))
	if err != nil {
		return "", err
	}
	data, err := os.ReadFile(abs)
	if err != nil {
		return "", fmt.Errorf("не удалось прочитать %s: %w", disp, err)
	}
	lines := strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n")
	total := len(lines)
	start := aiArgInt(args, "start_line", 1)
	if start < 1 {
		start = 1
	}
	end := aiArgInt(args, "end_line", 0)
	if end <= 0 || end > total {
		end = total
	}
	if start > total {
		return fmt.Sprintf("Файл %s содержит %d строк — start_line=%d за пределами файла.", disp, total, start), nil
	}
	truncated := false
	if end < start {
		end = start
	}
	if end-start+1 > 2000 {
		end = start + 1999
		truncated = true
	}
	var b strings.Builder
	fmt.Fprintf(&b, "%s (строки %d–%d из %d):\n", disp, start, end, total)
	for i := start; i <= end; i++ {
		fmt.Fprintf(&b, "%d: %s\n", i, lines[i-1])
	}
	if truncated || end < total {
		fmt.Fprintf(&b, "… (показаны строки %d–%d из %d; используй start_line/end_line для остального)\n", start, end, total)
	}
	out := b.String()
	if len(out) > 200000 {
		out = out[:200000] + "\n…(ответ обрезан)"
	}
	return out, nil
}

func (s *StudioService) aiToolSearchText(args map[string]any) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.info == nil {
		return "", errors.New("проект не открыт")
	}
	query := aiArgString(args, "query")
	if query == "" {
		return "", errors.New("параметр query пуст")
	}
	var re *regexp.Regexp
	if aiArgBool(args, "regex") {
		compiled, compErr := regexp.Compile(query)
		if compErr != nil {
			return "", fmt.Errorf("некорректное регулярное выражение: %v", compErr)
		}
		re = compiled
	}
	matchesQuery := func(line string) bool {
		if re != nil {
			return re.MatchString(line)
		}
		return strings.Contains(line, query)
	}
	root := filepath.Clean(s.info.Path)
	frontend := filepath.Clean(s.frontendAbs())
	base := root
	if sub := strings.TrimSpace(aiArgString(args, "path")); sub != "" {
		if abs, _, err := s.aiResolvePath(sub); err == nil {
			base = abs
		} else {
			clean := strings.TrimPrefix(strings.TrimPrefix(strings.ReplaceAll(sub, "\\", "/"), "./"), "/")
			c1 := filepath.Join(frontend, filepath.FromSlash(clean))
			c2 := filepath.Join(root, filepath.FromSlash(clean))
			switch {
			case aiWithin(root, c1) && pathExists(c1):
				base = c1
			case aiWithin(root, c2) && pathExists(c2):
				base = c2
			default:
				return "", fmt.Errorf("путь не найден: %s", sub)
			}
		}
	}
	const maxMatches = 200
	var matches []string
	walkErr := filepath.WalkDir(base, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if len(matches) >= maxMatches {
			return errAIStopWalk
		}
		if d.IsDir() {
			if p != base && aiSkipDir(d.Name()) {
				return filepath.SkipDir
			}
			return nil
		}
		if aiSkipFile(d.Name()) {
			return nil
		}
		info, infoErr := d.Info()
		if infoErr != nil || info.Size() > 1<<20 {
			return nil
		}
		data, readErr := os.ReadFile(p)
		if readErr != nil || bytes.IndexByte(data, 0) >= 0 {
			return nil
		}
		lines := strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n")
		disp := aiDisplayPath(root, frontend, p)
		for i, line := range lines {
			if matchesQuery(line) {
				text := strings.TrimSpace(line)
				if len(text) > 240 {
					text = text[:240] + "…"
				}
				matches = append(matches, fmt.Sprintf("%s:%d: %s", disp, i+1, text))
				if len(matches) >= maxMatches {
					return errAIStopWalk
				}
			}
		}
		return nil
	})
	if walkErr != nil && !errors.Is(walkErr, errAIStopWalk) {
		return "", walkErr
	}
	if len(matches) == 0 {
		return "Совпадений не найдено: " + query, nil
	}
	out := strings.Join(matches, "\n")
	if len(matches) >= maxMatches {
		out += fmt.Sprintf("\n… (показаны первые %d совпадений — уточни запрос или путь)", maxMatches)
	}
	return out, nil
}

func pathExists(p string) bool {
	_, err := os.Stat(p)
	return err == nil
}

func (s *StudioService) aiToolListFiles(args map[string]any) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.info == nil {
		return "", errors.New("проект не открыт")
	}
	root := filepath.Clean(s.info.Path)
	frontend := filepath.Clean(s.frontendAbs())
	base := root
	if sub := strings.TrimSpace(aiArgString(args, "path")); sub != "" {
		clean := strings.TrimPrefix(strings.TrimPrefix(strings.ReplaceAll(sub, "\\", "/"), "./"), "/")
		c1 := filepath.Join(frontend, filepath.FromSlash(clean))
		c2 := filepath.Join(root, filepath.FromSlash(clean))
		switch {
		case aiWithin(root, c1) && pathExists(c1):
			base = c1
		case aiWithin(root, c2) && pathExists(c2):
			base = c2
		default:
			return "", fmt.Errorf("путь не найден: %s", sub)
		}
	}
	const maxFiles = 2000
	var files []string
	_ = filepath.WalkDir(base, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if len(files) >= maxFiles {
			return errAIStopWalk
		}
		if d.IsDir() {
			if p != base && aiSkipDir(d.Name()) {
				return filepath.SkipDir
			}
			return nil
		}
		if aiSkipFile(d.Name()) {
			return nil
		}
		files = append(files, aiDisplayPath(root, frontend, p))
		return nil
	})
	sort.Strings(files)
	if len(files) == 0 {
		return "Файлов не найдено", nil
	}
	out := strings.Join(files, "\n")
	if len(files) >= maxFiles {
		out += fmt.Sprintf("\n… (показаны первые %d файлов)", maxFiles)
	}
	return out, nil
}

func (s *StudioService) aiToolReplaceInFile(args map[string]any) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	oldText := aiArgString(args, "old")
	newText := aiArgString(args, "new")
	if oldText == "" {
		return "", errors.New("параметр old пуст — нужен точный фрагмент файла, который заменяем")
	}
	replaceAll := aiArgBool(args, "replace_all")
	abs, disp, err := s.aiResolvePath(aiArgString(args, "path"))
	if err != nil {
		return "", err
	}
	before, err := os.ReadFile(abs)
	if err != nil {
		return "", fmt.Errorf("не удалось прочитать %s: %w", disp, err)
	}
	crlf := bytes.Contains(before, []byte("\r\n"))
	work := string(before)
	if crlf {
		work = strings.ReplaceAll(work, "\r\n", "\n")
	}
	oldLF := strings.ReplaceAll(oldText, "\r\n", "\n")
	newLF := strings.ReplaceAll(newText, "\r\n", "\n")
	count := strings.Count(work, oldLF)
	if count == 0 {
		return "", errors.New("текст old не найден в файле — проверь точное содержимое через read_file (отступы, кавычки и переносы должны совпадать)")
	}
	if count > 1 && !replaceAll {
		return "", fmt.Errorf("текст old встречается в файле %d раз — добавь больше контекста в old или укажи replace_all=true", count)
	}
	if oldLF == newLF {
		return "Без изменений: old и new совпадают", nil
	}
	var afterLF string
	if replaceAll {
		afterLF = strings.ReplaceAll(work, oldLF, newLF)
	} else {
		afterLF = strings.Replace(work, oldLF, newLF, 1)
	}
	after := afterLF
	if crlf {
		after = strings.ReplaceAll(afterLF, "\n", "\r\n")
	}
	if err := os.WriteFile(abs, []byte(after), 0o644); err != nil {
		return "", fmt.Errorf("не удалось записать %s: %w", disp, err)
	}
	s.pushUndo(snapshot{path: abs, before: before, after: []byte(after)})
	if replaceAll {
		return fmt.Sprintf("Готово: %s — заменено вхождений: %d. Файл сохранён.", disp, count), nil
	}
	line := 1 + strings.Count(work[:strings.Index(work, oldLF)], "\n")
	return fmt.Sprintf("Готово: %s — фрагмент заменён (строка %d). Файл сохранён.", disp, line), nil
}

func (s *StudioService) aiResolveNewPath(rel string) (abs string, display string, err error) {
	if s.info == nil {
		return "", "", errors.New("проект не открыт")
	}
	clean := strings.TrimSpace(strings.ReplaceAll(rel, "\\", "/"))
	clean = strings.TrimPrefix(clean, "./")
	clean = strings.TrimPrefix(clean, "/")
	if clean == "" {
		return "", "", errors.New("не указан путь файла")
	}
	if strings.Contains(clean, "\x00") || strings.Contains(clean, "..") {
		return "", "", errors.New("некорректный путь")
	}
	root := filepath.Clean(s.info.Path)
	frontend := filepath.Clean(s.frontendAbs())
	var p string
	switch {
	case strings.HasPrefix(clean, "frontend/"):
		p = filepath.Join(root, filepath.FromSlash(clean))
	case strings.HasPrefix(clean, "src/") || strings.HasPrefix(clean, "public/") || clean == "index.html" || clean == "package.json" || clean == "vite.config.ts":
		p = filepath.Join(frontend, filepath.FromSlash(clean))
	default:
		p = filepath.Join(root, filepath.FromSlash(clean))
	}
	p = filepath.Clean(p)
	if !aiWithin(root, p) {
		return "", "", errors.New("путь вне проекта")
	}
	return p, aiDisplayPath(root, frontend, p), nil
}

func (s *StudioService) aiToolCreateFile(args map[string]any) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	abs, disp, err := s.aiResolveNewPath(aiArgString(args, "path"))
	if err != nil {
		return "", err
	}
	content := aiArgString(args, "content")
	if st, statErr := os.Stat(abs); statErr == nil {
		if st.IsDir() {
			return "", fmt.Errorf("путь %s — это папка", disp)
		}
		return "", fmt.Errorf("файл уже существует: %s — используй replace_in_file", disp)
	}
	if err := os.MkdirAll(filepath.Dir(abs), 0o755); err != nil {
		return "", err
	}
	if err := os.WriteFile(abs, []byte(content), 0o644); err != nil {
		return "", err
	}
	s.pushUndo(snapshot{path: abs, after: []byte(content), created: true})
	return fmt.Sprintf("Создан файл %s (%d байт).", disp, len(content)), nil
}

func (s *StudioService) aiToolGoOutline(args map[string]any) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.info == nil {
		return "", errors.New("проект не открыт")
	}
	pkgs, err := project.ScanGo(s.info.Path)
	if err != nil {
		return "", err
	}
	filter := strings.TrimPrefix(strings.TrimPrefix(strings.TrimSpace(strings.ReplaceAll(aiArgString(args, "path"), "\\", "/")), "./"), "/")
	query := strings.ToLower(strings.TrimSpace(aiArgString(args, "query")))
	var b strings.Builder
	for _, pkg := range pkgs {
		if filter != "" && pkg.Dir != filter && !strings.HasPrefix(pkg.Dir, filter+"/") {
			continue
		}
		for _, f := range pkg.Files {
			var lines []string
			for _, sym := range f.Symbols {
				if query != "" &&
					!strings.Contains(strings.ToLower(sym.Name), query) &&
					!strings.Contains(strings.ToLower(sym.Receiver), query) {
					continue
				}
				sig := sym.Signature
				if sig == "" {
					sig = sym.Name
				}
				lines = append(lines, fmt.Sprintf("  %d: %s", sym.Line, sig))
			}
			if query != "" && len(lines) == 0 {
				continue
			}
			testMark := ""
			if f.Test {
				testMark = " [test]"
			}
			fmt.Fprintf(&b, "%s (package %s)%s — %d строк:\n", f.Path, f.Package, testMark, f.Lines)
			if len(lines) == 0 {
				b.WriteString("  (нет объявлений)\n")
			} else {
				b.WriteString(strings.Join(lines, "\n") + "\n")
			}
		}
	}
	if b.Len() == 0 {
		return "Ничего не найдено", nil
	}
	out := b.String()
	if len(out) > 200000 {
		out = out[:200000] + "\n…(ответ обрезан)"
	}
	return out, nil
}

func aiSafeGoTarget(target string) bool {
	if target == "" {
		return false
	}
	for _, r := range target {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '_' || r == '.' || r == '/' || r == '-' {
			continue
		}
		return false
	}
	return true
}

func (s *StudioService) aiRunGoCommand(ctx context.Context, timeout time.Duration, name string, args ...string) (string, error) {
	s.mu.Lock()
	if s.info == nil {
		s.mu.Unlock()
		return "", errors.New("проект не открыт")
	}
	root := s.info.Path
	s.mu.Unlock()
	cctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	cmd := hidden.Cmd(cctx, name, args...)
	cmd.Dir = root
	cmd.Env = append(os.Environ(), "NO_COLOR=1", "FORCE_COLOR=0")
	out, err := cmd.CombinedOutput()
	text := strings.TrimSpace(string(out))
	if len(text) > 60000 {
		text = text[:60000] + "\n…(вывод обрезан)"
	}
	status := "успешно"
	if err != nil {
		if cctx.Err() == context.DeadlineExceeded {
			status = "таймаут"
		} else {
			status = "ошибка: " + err.Error()
		}
	}
	if text == "" {
		text = "(без вывода)"
	}
	return fmt.Sprintf("$ %s %s\n%s\n[%s]", name, strings.Join(args, " "), text, status), nil
}

func (s *StudioService) aiToolGoTargetCmd(ctx context.Context, tool string, args map[string]any, extra ...string) (string, error) {
	target := strings.TrimSpace(aiArgString(args, "path"))
	cmdArgs := append([]string{tool}, extra...)
	if target == "" {
		cmdArgs = append(cmdArgs, s.goDefaultTargets(ctx)...)
		return s.aiRunGoCommand(ctx, 240*time.Second, "go", cmdArgs...)
	}
	if !aiSafeGoTarget(target) {
		return "", errors.New("некорректный путь/пакет: допускаются буквы, цифры, _ . / -")
	}
	cmdArgs = append(cmdArgs, target)
	return s.aiRunGoCommand(ctx, 240*time.Second, "go", cmdArgs...)
}

func (s *StudioService) aiToolGoTest(ctx context.Context, args map[string]any) (string, error) {
	extra := []string{}
	if run := strings.TrimSpace(aiArgString(args, "run")); run != "" {
		extra = append(extra, "-run", run)
	}
	if aiArgBool(args, "verbose") {
		extra = append(extra, "-v")
	}
	return s.aiToolGoTargetCmd(ctx, "test", args, extra...)
}

func (s *StudioService) aiToolGoFmt(ctx context.Context, args map[string]any) (string, error) {
	if path := strings.TrimSpace(aiArgString(args, "path")); path != "" {
		res, err := s.GoFormatFile(path)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("gofmt применён: %s (%d строк).", res.Path, res.Lines), nil
	}
	return s.aiRunGoCommand(ctx, 60*time.Second, "go", "fmt", "./...")
}

func aiCommandShell(command string) (string, []string) {
	if p, err := exec.LookPath("pwsh"); err == nil {
		return p, []string{"-NoProfile", "-NonInteractive", "-Command", command}
	}
	if p, err := exec.LookPath("powershell"); err == nil {
		return p, []string{"-NoProfile", "-NonInteractive", "-Command", command}
	}
	return "cmd.exe", []string{"/d", "/s", "/c", command}
}

func aiLooksLikeLongRunning(command string) bool {
	low := strings.ToLower(strings.Join(strings.Fields(command), " "))
	has := func(parts ...string) bool {
		for _, p := range parts {
			if !strings.Contains(low, p) {
				return false
			}
		}
		return true
	}
	if strings.Contains(low, "wails3") {
		if has(" dev") || strings.HasSuffix(low, " dev") || has("wails3 run") || has("wails3 task run") {
			return true
		}
	}
	if has("npm", "dev") || has("npm", "start") || has("npm", "watch") || has("npm", "run start") || has("npm", "run watch") {
		return true
	}
	if has("yarn", "dev") || has("yarn", "start") || has("yarn", "watch") {
		return true
	}
	if has("pnpm", "dev") || has("pnpm", "start") || has("pnpm", "watch") {
		return true
	}
	if strings.Contains(low, "vite") && !strings.Contains(low, "vite build") {
		return true
	}
	if has("go run") {
		return true
	}
	return false
}

func (s *StudioService) aiResolveCwd(rel string) (abs string, disp string, err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.info == nil {
		return "", "", errors.New("проект не открыт")
	}
	clean := strings.TrimSpace(strings.ReplaceAll(rel, "\\", "/"))
	clean = strings.TrimPrefix(clean, "./")
	clean = strings.TrimSuffix(clean, "/")
	root := filepath.Clean(s.info.Path)
	frontend := filepath.Clean(s.frontendAbs())
	if clean == "" {
		return root, ".", nil
	}
	if strings.Contains(clean, "\x00") || strings.Contains(clean, "..") {
		return "", "", errors.New("некорректный путь cwd")
	}
	var candidates []string
	switch {
	case clean == "frontend":
		candidates = append(candidates, frontend)
	case strings.HasPrefix(clean, "frontend/"):
		candidates = append(candidates, filepath.Join(root, filepath.FromSlash(clean)))
		candidates = append(candidates, filepath.Join(frontend, filepath.FromSlash(strings.TrimPrefix(clean, "frontend/"))))
	default:
		candidates = append(candidates, filepath.Join(root, filepath.FromSlash(clean)))
		candidates = append(candidates, filepath.Join(frontend, filepath.FromSlash(clean)))
	}
	for _, p := range candidates {
		p = filepath.Clean(p)
		if !aiWithin(root, p) {
			continue
		}
		if st, statErr := os.Stat(p); statErr == nil && st.IsDir() {
			return p, aiDisplayPath(root, frontend, p), nil
		}
	}
	return "", "", fmt.Errorf("папка не найдена: %s (укажи 'frontend', 'src' или папку от корня проекта)", rel)
}

func (s *StudioService) aiToolRunCommand(ctx context.Context, args map[string]any) (string, error) {
	command := strings.TrimSpace(aiArgString(args, "command"))
	if command == "" {
		return "", errors.New("параметр command пуст")
	}
	if aiLooksLikeLongRunning(command) {
		return "", errors.New("это долгоживущая команда (dev-сервер, watch или запуск GUI) — через run_command она зависнет до таймаута. Используй wails_build / go_build / go_test / go vet / go_bindings, а для сборки фронтенда — 'npm run build' в cwd 'frontend'")
	}
	cwd, cwdDisp, err := s.aiResolveCwd(aiArgString(args, "cwd"))
	if err != nil {
		return "", err
	}
	timeoutSec := aiArgInt(args, "timeout_seconds", 60)
	if timeoutSec <= 0 {
		timeoutSec = 60
	}
	if timeoutSec > 300 {
		timeoutSec = 300
	}
	cctx, cancel := context.WithTimeout(ctx, time.Duration(timeoutSec)*time.Second)
	defer cancel()
	shell, shellArgs := aiCommandShell(command)
	cmd := hidden.Cmd(cctx, shell, shellArgs...)
	cmd.Dir = cwd
	cmd.Env = append(os.Environ(),
		"NO_COLOR=1", "FORCE_COLOR=0", "CI=1",
		"GIT_PAGER=cat", "PAGER=cat", "GIT_EDITOR=true", "EDITOR=true", "VISUAL=true",
		"GIT_TERMINAL_PROMPT=0", "npm_config_yes=true", "npm_config_confirm=false",
	)
	cmd.Cancel = func() error {
		if cmd.Process == nil {
			return nil
		}
		if runtime.GOOS == "windows" {
			_ = hidden.Cmd(context.Background(), "taskkill", "/PID", strconv.Itoa(cmd.Process.Pid), "/T", "/F").Run()
			_ = cmd.Process.Kill()
			return nil
		}
		return cmd.Process.Kill()
	}
	cmd.WaitDelay = 3 * time.Second
	start := time.Now()
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out
	runErr := cmd.Run()
	elapsed := time.Since(start)
	text := strings.TrimSpace(out.String())
	if len(text) > 30000 {
		head := text[:12000]
		tail := text[len(text)-12000:]
		text = head + "\n…(вывод обрезан, показаны начало и конец)…\n" + tail
	}
	if text == "" {
		text = "(без вывода)"
	}
	status := "успешно"
	switch {
	case cctx.Err() == context.DeadlineExceeded:
		status = fmt.Sprintf("таймаут %d с — процесс остановлен (команда ждала ввода или работает слишком долго)", timeoutSec)
	case ctx.Err() != nil:
		status = "остановлено пользователем"
	case runErr != nil:
		status = "ошибка: " + runErr.Error()
	}
	cwdLine := ""
	if cwdDisp != "." {
		cwdLine = " (cwd: " + cwdDisp + ")"
	}
	return fmt.Sprintf("$ %s%s\n%s\n[%s, %.1f с]", command, cwdLine, text, status, elapsed.Seconds()), nil
}

func (s *StudioService) aiToolDeleteFile(args map[string]any) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	abs, disp, err := s.aiResolvePath(aiArgString(args, "path"))
	if err != nil {
		return "", err
	}
	before, err := os.ReadFile(abs)
	if err != nil {
		return "", fmt.Errorf("не удалось прочитать %s: %w", disp, err)
	}
	if err := os.Remove(abs); err != nil {
		return "", fmt.Errorf("не удалось удалить %s: %w", disp, err)
	}
	s.pushUndo(snapshot{path: abs, before: before, deleted: true})
	return fmt.Sprintf("Удалён файл %s (отмена — Ctrl+Z).", disp), nil
}

func (s *StudioService) aiToolMultiEdit(args map[string]any) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	abs, disp, err := s.aiResolvePath(aiArgString(args, "path"))
	if err != nil {
		return "", err
	}
	rawEdits, ok := args["edits"]
	if !ok {
		return "", errors.New("нужен массив edits: [{old, new, replace_all?}]")
	}
	list, ok := rawEdits.([]any)
	if !ok || len(list) == 0 {
		return "", errors.New("edits должен быть непустым массивом {old, new, replace_all?}")
	}
	before, err := os.ReadFile(abs)
	if err != nil {
		return "", fmt.Errorf("не удалось прочитать %s: %w", disp, err)
	}
	crlf := bytes.Contains(before, []byte("\r\n"))
	work := string(before)
	if crlf {
		work = strings.ReplaceAll(work, "\r\n", "\n")
	}
	applied := 0
	var lineNums []string
	for i, item := range list {
		m, ok := item.(map[string]any)
		if !ok {
			return "", fmt.Errorf("edits[%d]: ожидается объект {old, new}", i)
		}
		oldText := aiArgString(m, "old")
		newText := aiArgString(m, "new")
		if oldText == "" {
			return "", fmt.Errorf("edits[%d]: old пуст", i)
		}
		oldLF := strings.ReplaceAll(oldText, "\r\n", "\n")
		newLF := strings.ReplaceAll(newText, "\r\n", "\n")
		count := strings.Count(work, oldLF)
		if count == 0 {
			return "", fmt.Errorf("edits[%d]: текст old не найден в %s — проверь точное содержимое через read_file (отступы, кавычки и переносы должны совпадать)", i, disp)
		}
		replaceAll := aiArgBool(m, "replace_all")
		if count > 1 && !replaceAll {
			return "", fmt.Errorf("edits[%d]: old встречается %d раз — добавь контекст или replace_all=true", i, count)
		}
		if oldLF == newLF {
			continue
		}
		idx := strings.Index(work, oldLF)
		lineNums = append(lineNums, strconv.Itoa(1+strings.Count(work[:idx], "\n")))
		if replaceAll {
			work = strings.ReplaceAll(work, oldLF, newLF)
		} else {
			work = strings.Replace(work, oldLF, newLF, 1)
		}
		applied++
	}
	if applied == 0 {
		return "Без изменений: все old и new совпадают", nil
	}
	after := work
	if crlf {
		after = strings.ReplaceAll(work, "\n", "\r\n")
	}
	if err := os.WriteFile(abs, []byte(after), 0o644); err != nil {
		return "", fmt.Errorf("не удалось записать %s: %w", disp, err)
	}
	s.pushUndo(snapshot{path: abs, before: before, after: []byte(after)})
	return fmt.Sprintf("Готово: %s — применено правок: %d (строки: %s). Файл сохранён.", disp, applied, strings.Join(lineNums, ", ")), nil
}

func (s *StudioService) aiToolProjectInfo() (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.info == nil {
		return "", errors.New("проект не открыт")
	}
	summary := map[string]any{
		"name":         s.info.Name,
		"description":  s.info.Description,
		"path":         s.info.Path,
		"module":       s.info.Module,
		"stack":        s.info.Stack,
		"language":     s.info.Language,
		"wailsVersion": s.info.WailsVersion,
		"frontendDir":  s.info.FrontendDir,
		"routerMode":   s.info.RouterMode,
		"targets":      s.info.Targets,
		"windows":      s.info.Windows,
		"services":     s.info.Services,
		"screens":      s.info.Screens,
		"stylesheets":  s.info.Stylesheets,
		"cssVars":      s.info.CssVars,
		"goFiles":      s.info.GoFiles,
		"entryFiles":   s.info.EntryFiles,
		"hasTailwind":  s.info.HasTailwind,
		"warnings":     s.info.Warnings,
	}
	raw, err := json.MarshalIndent(summary, "", "  ")
	if err != nil {
		return "", err
	}
	out := string(raw)
	if len(out) > 60000 {
		out = aiClip(out, 60000) + "\n…(обрезано)"
	}
	return out, nil
}

func (s *StudioService) aiToolGoDoc(ctx context.Context, args map[string]any) (string, error) {
	symbol := strings.TrimSpace(aiArgString(args, "symbol"))
	if symbol == "" {
		return "", errors.New("параметр symbol пуст, например fmt.Println или ./internal/app.Service")
	}
	if len(symbol) > 200 {
		return "", errors.New("слишком длинный symbol")
	}
	cmdArgs := []string{"doc"}
	if aiArgBool(args, "all") {
		cmdArgs = append(cmdArgs, "-all")
	}
	cmdArgs = append(cmdArgs, symbol)
	return s.aiRunGoCommand(ctx, 40*time.Second, "go", cmdArgs...)
}

func (s *StudioService) aiToolFetchURL(ctx context.Context, args map[string]any) (string, error) {
	raw := strings.TrimSpace(aiArgString(args, "url"))
	if raw == "" {
		return "", errors.New("параметр url пуст")
	}
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return "", errors.New("нужен http:// или https:// URL")
	}
	cctx, cancel := context.WithTimeout(ctx, 25*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(cctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (compatible; WailsGoStudio/0.1)")
	req.Header.Set("Accept", "text/html,application/xhtml+xml,text/plain,application/json,*/*;q=0.8")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("сетевая ошибка: %w", err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf("HTTP %d: %s", resp.StatusCode, aiErrorText(body))
	}
	ct := strings.ToLower(resp.Header.Get("Content-Type"))
	text := string(body)
	title := ""
	head := text
	if len(head) > 512 {
		head = head[:512]
	}
	if strings.Contains(ct, "html") || strings.Contains(strings.ToLower(head), "<html") {
		if m := aiReTitle.FindStringSubmatch(text); len(m) > 1 {
			title = strings.TrimSpace(html.UnescapeString(m[1]))
		}
		text = aiReScript.ReplaceAllString(text, " ")
		text = aiReStyle.ReplaceAllString(text, " ")
		text = aiReTag.ReplaceAllString(text, "\n")
		text = html.UnescapeString(text)
		lines := strings.Split(text, "\n")
		kept := make([]string, 0, len(lines))
		for _, l := range lines {
			l = strings.TrimSpace(aiReSpaces.ReplaceAllString(l, " "))
			if l != "" {
				kept = append(kept, l)
			}
		}
		text = aiReBlank.ReplaceAllString(strings.Join(kept, "\n"), "\n\n")
	} else {
		text = strings.TrimSpace(text)
	}
	if len(text) > 24000 {
		text = aiClip(text, 24000) + "\n…(обрезано)"
	}
	prefix := "URL: " + u.String() + "\n"
	if title != "" {
		prefix = "Title: " + title + "\n" + prefix
	}
	return prefix + "\n" + text, nil
}

func (s *StudioService) aiRunTool(ctx context.Context, name, rawArgs string) (string, error) {
	var args map[string]any
	if strings.TrimSpace(rawArgs) != "" {
		if err := json.Unmarshal([]byte(rawArgs), &args); err != nil {
			return "", fmt.Errorf("некорректные аргументы инструмента %s: %v", name, err)
		}
	}
	if args == nil {
		args = map[string]any{}
	}
	switch name {
	case "read_file":
		return s.aiToolReadFile(args)
	case "search_text":
		return s.aiToolSearchText(args)
	case "list_files":
		return s.aiToolListFiles(args)
	case "replace_in_file":
		res, err := s.aiToolReplaceInFile(args)
		if err == nil {
			s.emitAIEdit()
		}
		return res, err
	case "create_file":
		res, err := s.aiToolCreateFile(args)
		if err == nil {
			s.emitAIEdit()
		}
		return res, err
	case "go_outline":
		return s.aiToolGoOutline(args)
	case "go_build":
		return s.aiToolGoTargetCmd(ctx, "build", args)
	case "go_vet":
		return s.aiToolGoTargetCmd(ctx, "vet", args)
	case "go_test":
		return s.aiToolGoTest(ctx, args)
	case "wails_build":
		return s.aiRunGoCommand(ctx, 300*time.Second, "wails3", "build")
	case "go_fmt":
		return s.aiToolGoFmt(ctx, args)
	case "go_bindings":
		return s.aiRunGoCommand(ctx, 180*time.Second, "wails3", s.projectBindingsArgs()...)
	case "run_command":
		return s.aiToolRunCommand(ctx, args)
	case "delete_file":
		res, err := s.aiToolDeleteFile(args)
		if err == nil {
			s.emitAIEdit()
		}
		return res, err
	case "multi_edit":
		res, err := s.aiToolMultiEdit(args)
		if err == nil {
			s.emitAIEdit()
		}
		return res, err
	case "project_info":
		return s.aiToolProjectInfo()
	case "go_doc":
		return s.aiToolGoDoc(ctx, args)
	case "fetch_url":
		return s.aiToolFetchURL(ctx, args)
	case "preview_snapshot":
		return s.aiPreviewCommand(ctx, "snapshot", args, 10*time.Second)
	case "preview_click":
		if strings.TrimSpace(aiArgString(args, "selector")) == "" && strings.TrimSpace(aiArgString(args, "text")) == "" {
			return "", errors.New("укажите selector или text для клика в превью")
		}
		return s.aiPreviewCommand(ctx, "click", args, 10*time.Second)
	case "preview_fill":
		if strings.TrimSpace(aiArgString(args, "selector")) == "" && strings.TrimSpace(aiArgString(args, "text")) == "" {
			return "", errors.New("укажите selector или text поля ввода")
		}
		if v, ok := args["value"]; !ok || v == nil {
			return "", errors.New("укажите value для заполнения поля")
		}
		return s.aiPreviewCommand(ctx, "fill", args, 10*time.Second)
	default:
		return "", fmt.Errorf("неизвестный инструмент: %s", name)
	}
}

func (s *StudioService) emitAIEdit() {
	if s.app != nil {
		s.app.Event.Emit("studio:ai-edit", map[string]any{})
	}
}
