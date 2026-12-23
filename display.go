package main

import (
	"context"
	"crypto/sha1"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"wailsgo/internal/project"
)

type DisplayStep struct {
	ClickText     string `json:"clickText,omitempty"`
	ClickSelector string `json:"clickSelector,omitempty"`
	Optional      bool   `json:"optional,omitempty"`
}

type DisplayPanel struct {
	Name             string        `json:"name"`
	Kind             string        `json:"kind,omitempty"` // panel | dialog | map | popup | screen
	HowToOpen        string        `json:"howToOpen,omitempty"`
	ClickText        string        `json:"clickText,omitempty"`
	ClickSelector    string        `json:"clickSelector,omitempty"`
	Steps            []DisplayStep `json:"steps,omitempty"`
	InitiallyVisible bool          `json:"initiallyVisible,omitempty"`
}

type DisplayBreakpoint struct {
	MaxWidth int    `json:"maxWidth"`
	Note     string `json:"note,omitempty"`
}

const displayProfileSchema = 2

type DisplayProfile struct {
	Schema       int                 `json:"schema,omitempty"`
	ProjectPath  string              `json:"projectPath,omitempty"`
	Fingerprint  string              `json:"fingerprint,omitempty"`
	GeneratedAt  int64               `json:"generatedAt,omitempty"`
	Summary      string              `json:"summary,omitempty"`
	WindowWidth  int                 `json:"windowWidth,omitempty"`
	WindowHeight int                 `json:"windowHeight,omitempty"`
	MinWidth     int                 `json:"minWidth,omitempty"`
	MinHeight    int                 `json:"minHeight,omitempty"`
	Zoom         int                 `json:"zoom,omitempty"`
	Fit          bool                `json:"fit,omitempty"`
	StartScreen  string              `json:"startScreen,omitempty"`
	Breakpoints  []DisplayBreakpoint `json:"breakpoints,omitempty"`
	Panels       []DisplayPanel      `json:"panels,omitempty"`
	Notes        []string            `json:"notes,omitempty"`
}

type DisplayProfileStart struct {
	ID string `json:"id"`
}

type DisplayProfileEvent struct {
	ID      string          `json:"id,omitempty"`
	State   string          `json:"state"` // running | done | error
	Cached  bool            `json:"cached,omitempty"`
	Error   string          `json:"error,omitempty"`
	Message string          `json:"message,omitempty"`
	Profile *DisplayProfile `json:"profile,omitempty"`
}

const displayAnalysisSystemPrompt = `Ты анализируешь Wails-проект, чтобы студия правильно показала его в превью.
Используй только read-only инструменты: read_file, search_text, list_files, project_info, go_outline.
Верни ТОЛЬКО JSON-объект без markdown по схеме:
{
  "summary": "краткое описание интерфейса и как им пользоваться",
  "windowWidth": 1200, "windowHeight": 800,
  "minWidth": 0, "minHeight": 0,
  "zoom": 100, "fit": false,
  "startScreen": "/",
  "breakpoints": [{"maxWidth": 768, "note": "..."}],
  "panels": [{"name": "...", "kind": "panel|dialog|map|popup|screen", "howToOpen": "...", "clickText": "...", "clickSelector": "...", "steps": [{"clickText": "...", "clickSelector": "...", "optional": false}], "initiallyVisible": false}],
  "notes": ["..."]
}
Правила:
- Не трать много раундов на исследование: обычно достаточно 2–4 вызовов инструментов (main.go, index.html/стили/логика). Как только данных достаточно — сразу верни итоговый JSON без вызовов инструментов.
- windowWidth/windowHeight — реальные размеры главного окна из main.go. Сканер проекта мог показать дефолт 1024x768; если размеры заданы переменными или функцией (например windowSize), проверь main.go и хелперы и возьми настоящие значения.
- breakpoints — из CSS media queries, которые реально влияют на раскладку.
- panels — скрытые и всплывающие панели, диалоги, карты, вкладки: name, kind (panel|dialog|map|popup|screen), howToOpen (как пользователь открывает), clickText (видимый текст/подпись/aria-label/title кнопки), clickSelector (реальный CSS-селектор), initiallyVisible. Для скрытой панели без кнопки опиши в howToOpen, как её открыть.
- steps — последовательность кликов ОТ СТАРТОВОГО ЭКРАНА, чтобы открыть панель/диалог/вкладку. Если панель открывается одной кнопкой — достаточно одного шага или можно не указывать steps (тогда используется clickText/clickSelector). Если для открытия нужно сначала открыть другой экран/вкладку/диалог — перечисли все шаги по порядку (например: [{clickText:"Настройки",clickSelector:"#open-settings"},{clickText:"Уточнения и синонимы",clickSelector:".tab[data-tab=\"synonyms\"]"}]). Шаги, которые нужны только для закрытия/возврата и могут отсутствовать, помечай optional: true. Для шагов нужны реальные видимые тексты или CSS-селекторы из проекта.
- clickText, clickSelector и steps должны ссылаться только на реально существующие в проекте тексты и селекторы.`

var aiReadOnlyToolNames = map[string]bool{
	"read_file":    true,
	"search_text":  true,
	"list_files":   true,
	"project_info": true,
	"go_outline":   true,
}

func aiReadOnlyToolDefinitions() []map[string]any {
	out := make([]map[string]any, 0, len(aiReadOnlyToolNames))
	for _, def := range aiToolDefinitions() {
		fn, ok := def["function"].(map[string]any)
		if !ok {
			continue
		}
		name, _ := fn["name"].(string)
		if aiReadOnlyToolNames[name] {
			out = append(out, def)
		}
	}
	return out
}

func (s *StudioService) aiRunReadOnlyTool(name, rawArgs string) (string, error) {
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
	case "project_info":
		return s.aiToolProjectInfo()
	case "go_outline":
		return s.aiToolGoOutline(args)
	default:
		return "", fmt.Errorf("инструмент недоступен в режиме анализа: %s", name)
	}
}

func displayProfilesDir() string {
	dir, err := os.UserConfigDir()
	if err != nil || dir == "" {
		dir = os.TempDir()
	}
	return filepath.Join(dir, "WailsGoStudio", "profiles")
}

func displayProfileCacheFile(dir, projectPath string) string {
	sum := sha1.Sum([]byte(projectPath))
	return filepath.Join(dir, fmt.Sprintf("%x.json", sum))
}

func displaySaveProfile(dir, projectPath string, p *DisplayProfile) error {
	if p == nil {
		return errors.New("пустой профиль отображения")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	raw, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(displayProfileCacheFile(dir, projectPath), raw, 0o644)
}

func displayLoadProfile(dir, projectPath string) (*DisplayProfile, error) {
	raw, err := os.ReadFile(displayProfileCacheFile(dir, projectPath))
	if err != nil {
		return nil, err
	}
	var p DisplayProfile
	if err := json.Unmarshal(raw, &p); err != nil {
		return nil, err
	}
	if p.ProjectPath == "" {
		p.ProjectPath = projectPath
	}
	return &p, nil
}

func displaySkipDir(name string) bool {
	switch name {
	case "node_modules", "dist", "build", ".git", ".task":
		return true
	}
	return false
}

func displayProjectFingerprint(info *project.ProjectInfo) string {
	if info == nil {
		return ""
	}
	root := info.Path
	frontendRel := strings.TrimSpace(info.FrontendDir)
	if frontendRel == "" {
		frontendRel = "frontend"
	}
	frontendAbs := filepath.Join(root, filepath.FromSlash(frontendRel))

	paths := map[string]string{}
	addFile := func(abs string) {
		st, err := os.Stat(abs)
		if err != nil || st.IsDir() {
			return
		}
		name := filepath.Base(abs)
		if name == ".wailsgo.vite.config.mts" ||
			name == ".wailsstudio.vite.config.mts" ||
			strings.Contains(name, ".vite.config.mts.timestamp-") ||
			strings.HasSuffix(name, ".syso") {
			return
		}
		rel, err := filepath.Rel(root, abs)
		if err != nil {
			return
		}
		paths[filepath.ToSlash(rel)] = abs
	}
	addFile(filepath.Join(root, "main.go"))
	addFile(filepath.Join(root, "go.mod"))
	addFile(filepath.Join(frontendAbs, "index.html"))
	addFile(filepath.Join(frontendAbs, "package.json"))
	if entries, err := os.ReadDir(frontendAbs); err == nil {
		for _, e := range entries {
			if e.IsDir() || displaySkipDir(e.Name()) {
				continue
			}
			addFile(filepath.Join(frontendAbs, e.Name()))
		}
	}
	srcDir := filepath.Join(frontendAbs, "src")
	_ = filepath.WalkDir(srcDir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() {
			if p != srcDir && displaySkipDir(d.Name()) {
				return filepath.SkipDir
			}
			return nil
		}
		addFile(p)
		return nil
	})

	rels := make([]string, 0, len(paths))
	for rel := range paths {
		rels = append(rels, rel)
	}
	sort.Strings(rels)
	if len(rels) > 400 {
		rels = rels[:400]
	}
	h := sha1.New()
	io.WriteString(h, filepath.ToSlash(root)+"\n")
	for _, rel := range rels {
		abs := paths[rel]
		st, err := os.Stat(abs)
		if err != nil {
			continue
		}
		io.WriteString(h, rel+"\n")
		if st.Size() < 512*1024 {
			raw, err := os.ReadFile(abs)
			if err != nil {
				continue
			}
			sum := sha1.Sum(raw)
			fmt.Fprintf(h, "%x\n", sum)
		} else {
			fmt.Fprintf(h, "size:%d mtime:%d\n", st.Size(), st.ModTime().UnixNano())
		}
	}
	return fmt.Sprintf("%x", h.Sum(nil))
}

func (s *StudioService) currentProjectInfo() *project.ProjectInfo {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.info
}

func displayCachedProfile(info *project.ProjectInfo, fingerprint string) *DisplayProfile {
	if info == nil {
		return nil
	}
	p, err := displayLoadProfile(displayProfilesDir(), info.Path)
	if err != nil || p == nil {
		return nil
	}
	if p.Fingerprint == "" || p.Fingerprint != fingerprint || p.Schema != displayProfileSchema {
		return nil
	}
	return p
}

// GetDisplayProfile returns the cached display profile if it matches the current project files.
func (s *StudioService) GetDisplayProfile() (*DisplayProfile, error) {
	info := s.currentProjectInfo()
	if info == nil {
		return nil, errors.New("проект не открыт")
	}
	fingerprint := displayProjectFingerprint(info)
	return displayCachedProfile(info, fingerprint), nil
}

// AnalyzeDisplayProfile starts an AI analysis of the project UI and emits "studio:display-profile" events.
func (s *StudioService) AnalyzeDisplayProfile(force bool) (*DisplayProfileStart, error) {
	info := s.currentProjectInfo()
	if info == nil {
		return nil, errors.New("проект не открыт")
	}
	cfg := loadAIConfig()
	token, orgID, err := aiResolveAuth(&cfg)
	if err != nil {
		if cfg.Provider == aiProviderOpenCodeGo && cfg.AuthMode == aiAuthOAuth {
			return nil, fmt.Errorf("не настроен ИИ: %w", err)
		}
		return nil, errors.New("не настроен ИИ: войдите в OpenCode через браузер или укажите API-ключ в настройках ассистента")
	}
	if cfg.Model == "" {
		return nil, errors.New("не выбрана модель ИИ")
	}
	if cfg.BaseURL == "" {
		return nil, errors.New("не указан Base URL ИИ")
	}
	fingerprint := displayProjectFingerprint(info)
	if !force {
		if p := displayCachedProfile(info, fingerprint); p != nil {
			s.emitDisplayProfile(DisplayProfileEvent{ID: "cached", State: "done", Cached: true, Profile: p})
			return &DisplayProfileStart{ID: "cached"}, nil
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	s.displayMu.Lock()
	if s.displayCancel != nil {
		s.displayCancel()
	}
	s.displaySeq++
	id := fmt.Sprintf("display-%d", s.displaySeq)
	s.displayID = id
	s.displayCancel = cancel
	s.displayMu.Unlock()

	s.emitDisplayProfile(DisplayProfileEvent{ID: id, State: "running"})
	go s.runDisplayAnalysis(ctx, cancel, id, cfg, token, orgID, info, fingerprint)
	return &DisplayProfileStart{ID: id}, nil
}

// CancelDisplayAnalysis cancels an in-flight display profile analysis.
func (s *StudioService) CancelDisplayAnalysis() error {
	s.cancelDisplayAnalysis()
	return nil
}

func (s *StudioService) cancelDisplayAnalysis() {
	s.displayMu.Lock()
	cancel := s.displayCancel
	if cancel != nil {
		s.displayCancel = nil
		s.displayID = ""
	}
	s.displayMu.Unlock()
	if cancel != nil {
		cancel()
	}
}

func (s *StudioService) emitDisplayProfile(ev DisplayProfileEvent) {
	if s.app != nil {
		s.app.Event.Emit("studio:display-profile", ev)
	}
}

func (s *StudioService) runDisplayAnalysis(ctx context.Context, cancel context.CancelFunc, id string, cfg AIConfig, token, orgID string, info *project.ProjectInfo, fingerprint string) {
	defer func() {
		cancel()
		s.displayMu.Lock()
		if s.displayID == id {
			s.displayCancel = nil
			s.displayID = ""
		}
		s.displayMu.Unlock()
	}()
	p, err := s.analyzeDisplayProfileWithAI(ctx, id, cfg, token, orgID, info)
	if err != nil {
		msg := err.Error()
		if ctx.Err() != nil {
			if errors.Is(ctx.Err(), context.DeadlineExceeded) {
				msg = "анализ проекта не завершён за 120 с"
			} else {
				msg = "анализ отменён"
			}
		}
		s.emitDisplayProfile(DisplayProfileEvent{ID: id, State: "error", Error: msg})
		return
	}
	p.Schema = displayProfileSchema
	p.ProjectPath = info.Path
	p.Fingerprint = fingerprint
	p.GeneratedAt = time.Now().UnixMilli()
	_ = displaySaveProfile(displayProfilesDir(), info.Path, p)
	s.emitDisplayProfile(DisplayProfileEvent{ID: id, State: "done", Profile: p})
}

func displayAnalysisUserMessage(info *project.ProjectInfo) string {
	type serviceSummary struct {
		Name    string   `json:"name"`
		Type    string   `json:"type,omitempty"`
		Methods []string `json:"methods,omitempty"`
	}
	services := make([]serviceSummary, 0, len(info.Services))
	for _, svc := range info.Services {
		sm := serviceSummary{Name: svc.Name, Type: svc.Type}
		for _, m := range svc.Methods {
			sm.Methods = append(sm.Methods, m.Name)
		}
		services = append(services, sm)
	}
	summary := map[string]any{
		"name":        info.Name,
		"description": info.Description,
		"stack":       info.Stack,
		"language":    info.Language,
		"frontendDir": info.FrontendDir,
		"windows":     info.Windows,
		"windowsNote": "размеры окон из сканера могут быть неточными (дефолт 1024x768) — проверь main.go и хелперы, например windowSize",
		"screens":     info.Screens,
		"routerMode":  info.RouterMode,
		"stylesheets": info.Stylesheets,
		"entryFiles":  info.EntryFiles,
		"goFiles":     info.GoFiles,
		"services":    services,
		"warnings":    info.Warnings,
	}
	raw, _ := json.MarshalIndent(summary, "", "  ")
	toolNames := make([]string, 0, len(aiReadOnlyToolNames))
	for _, def := range aiReadOnlyToolDefinitions() {
		fn, _ := def["function"].(map[string]any)
		if name, ok := fn["name"].(string); ok {
			toolNames = append(toolNames, name)
		}
	}
	return "Краткая сводка проекта (JSON):\n" + string(raw) + "\n\nДоступные инструменты чтения: " + strings.Join(toolNames, ", ") + "."
}

func (s *StudioService) analyzeDisplayProfileWithAI(ctx context.Context, id string, cfg AIConfig, token, orgID string, info *project.ProjectInfo) (*DisplayProfile, error) {
	messages := []map[string]any{
		{"role": "system", "content": displayAnalysisSystemPrompt},
		{"role": "user", "content": displayAnalysisUserMessage(info)},
	}
	tools := aiReadOnlyToolDefinitions()
	useTools := true
	useReasoning := cfg.ReasoningEffort != "" && cfg.ReasoningEffort != "auto"
	finalText := ""
	lastText := ""
	const maxRounds = 5
	for round := 0; round < maxRounds; round++ {
		effort := ""
		if useReasoning {
			// The analysis is a bounded, schema-driven task: lower reasoning
			// keeps the whole run comfortably within the timeout.
			effort = cfg.ReasoningEffort
			if effort == "high" || effort == "medium" {
				effort = "low"
			}
		}
		text, calls, err, toolsUnsupported, reasoningUnsupported := s.aiStreamRoundWithTools(ctx, id, cfg, token, orgID, "display", messages, useTools, tools, effort)
		if err != nil {
			if ctx.Err() != nil {
				return nil, ctx.Err()
			}
			return nil, err
		}
		if reasoningUnsupported && useReasoning {
			useReasoning = false
			round--
			continue
		}
		if toolsUnsupported && useTools {
			useTools = false
			round--
			continue
		}
		if strings.TrimSpace(text) != "" {
			lastText = text
		}
		if len(calls) == 0 {
			finalText = text
			break
		}
		if p, perr := parseDisplayProfileJSON(text); perr == nil && displayProfileHasData(p) {
			finalText = text
			break
		}
		tcList := make([]map[string]any, 0, len(calls))
		for _, c := range calls {
			tcList = append(tcList, map[string]any{
				"id":   c.ID,
				"type": "function",
				"function": map[string]any{
					"name":      c.Name,
					"arguments": c.Args,
				},
			})
		}
		messages = append(messages, map[string]any{
			"role":       "assistant",
			"content":    text,
			"tool_calls": tcList,
		})
		for _, c := range calls {
			if ctx.Err() != nil {
				return nil, ctx.Err()
			}
			result, execErr := s.aiRunReadOnlyTool(c.Name, c.Args)
			if execErr != nil {
				result = "Ошибка: " + execErr.Error()
			}
			if len(result) > 20000 {
				result = aiClip(result, 20000) + "\n…(результат обрезан)"
			}
			messages = append(messages, map[string]any{
				"role":         "tool",
				"tool_call_id": c.ID,
				"content":      result,
			})
		}
	}
	// The model may still be calling tools when the round budget runs out (or
	// return an empty answer): ask for the final JSON once, without tools.
	if strings.TrimSpace(finalText) == "" {
		messages = append(messages, map[string]any{
			"role":    "user",
			"content": "Инструменты больше недоступны. Верни ТОЛЬКО итоговый JSON-объект профиля отображения по схеме из системного сообщения — без markdown, без пояснений и без вызовов инструментов.",
		})
		text, _, err, _, _ := s.aiStreamRoundWithTools(ctx, id, cfg, token, orgID, "display", messages, false, nil, "")
		if err != nil {
			if ctx.Err() != nil {
				return nil, ctx.Err()
			}
			return nil, err
		}
		if strings.TrimSpace(text) != "" {
			finalText = text
		} else {
			finalText = lastText
		}
	}
	if strings.TrimSpace(finalText) == "" {
		return nil, errors.New("ИИ не вернул профиль отображения")
	}
	p, err := parseDisplayProfileJSON(finalText)
	if err != nil {
		if strings.TrimSpace(lastText) != "" && lastText != finalText {
			if p2, err2 := parseDisplayProfileJSON(lastText); err2 == nil {
				p, err = p2, nil
			}
		}
		if err != nil {
			// One more attempt: point out the format error and ask for pure JSON.
			messages = append(messages,
				map[string]any{"role": "assistant", "content": finalText},
				map[string]any{"role": "user", "content": "Ответ не является корректным JSON-объектом профиля (" + err.Error() + "). Верни ТОЛЬКО JSON-объект по схеме из системного сообщения, без markdown и пояснений."},
			)
			text2, _, err2, _, _ := s.aiStreamRoundWithTools(ctx, id, cfg, token, orgID, "display", messages, false, nil, "")
			if err2 != nil {
				return nil, err
			}
			p2, perr := parseDisplayProfileJSON(text2)
			if perr != nil {
				return nil, perr
			}
			p = p2
		}
	}
	sanitizeDisplayProfile(p)
	return p, nil
}

func displayProfileHasData(p *DisplayProfile) bool {
	if p == nil {
		return false
	}
	return p.Summary != "" || p.WindowWidth > 0 || len(p.Panels) > 0 || len(p.Breakpoints) > 0 || len(p.Notes) > 0 || p.StartScreen != ""
}

func parseDisplayProfileJSON(text string) (*DisplayProfile, error) {
	s := strings.TrimSpace(text)
	s = strings.ReplaceAll(s, "```json", "")
	s = strings.ReplaceAll(s, "```JSON", "")
	s = strings.ReplaceAll(s, "```", "")
	start := strings.Index(s, "{")
	end := strings.LastIndex(s, "}")
	if start < 0 || end < start {
		return nil, errors.New("ИИ вернул ответ без JSON-объекта")
	}
	var p DisplayProfile
	if err := json.Unmarshal([]byte(s[start:end+1]), &p); err != nil {
		return nil, fmt.Errorf("не удалось разобрать профиль отображения: %v", err)
	}
	return &p, nil
}

func displayClipRunes(s string, max int) string {
	s = strings.TrimSpace(s)
	if max <= 0 || s == "" {
		return ""
	}
	r := []rune(s)
	if len(r) > max {
		return string(r[:max])
	}
	return s
}

func sanitizeDisplayProfile(p *DisplayProfile) {
	if p == nil {
		return
	}
	if p.WindowWidth < 320 || p.WindowWidth > 4096 {
		p.WindowWidth = 0
	}
	if p.WindowHeight < 240 || p.WindowHeight > 3000 {
		p.WindowHeight = 0
	}
	if p.MinWidth < 200 || p.MinWidth > 4096 {
		p.MinWidth = 0
	}
	if p.MinHeight < 200 || p.MinHeight > 3000 {
		p.MinHeight = 0
	}
	if p.Zoom < 25 || p.Zoom > 200 {
		p.Zoom = 0
	}
	p.StartScreen = strings.TrimSpace(p.StartScreen)
	if !strings.HasPrefix(p.StartScreen, "/") {
		p.StartScreen = ""
	}
	p.Summary = displayClipRunes(p.Summary, 600)

	var breakpoints []DisplayBreakpoint
	seenWidths := map[int]bool{}
	for _, b := range p.Breakpoints {
		if b.MaxWidth < 200 || b.MaxWidth > 4000 || seenWidths[b.MaxWidth] {
			continue
		}
		seenWidths[b.MaxWidth] = true
		b.Note = displayClipRunes(b.Note, 200)
		breakpoints = append(breakpoints, b)
		if len(breakpoints) >= 12 {
			break
		}
	}
	p.Breakpoints = breakpoints

	var panels []DisplayPanel
	for _, pn := range p.Panels {
		name := displayClipRunes(pn.Name, 80)
		if name == "" {
			continue
		}
		pn.Name = name
		kind := strings.ToLower(strings.TrimSpace(pn.Kind))
		if kind == "" {
			kind = "panel"
		}
		pn.Kind = displayClipRunes(kind, 20)
		pn.HowToOpen = displayClipRunes(pn.HowToOpen, 300)
		pn.ClickText = displayClipRunes(pn.ClickText, 80)
		sel := strings.TrimSpace(pn.ClickSelector)
		if strings.ContainsAny(sel, "\r\n") {
			sel = ""
		}
		pn.ClickSelector = displayClipRunes(sel, 200)
		var steps []DisplayStep
		for _, st := range pn.Steps {
			st.ClickText = displayClipRunes(st.ClickText, 80)
			sel := strings.TrimSpace(st.ClickSelector)
			if strings.ContainsAny(sel, "\r\n") {
				sel = ""
			}
			st.ClickSelector = displayClipRunes(sel, 200)
			if st.ClickText == "" && st.ClickSelector == "" {
				continue
			}
			steps = append(steps, st)
			if len(steps) >= 8 {
				break
			}
		}
		pn.Steps = steps
		panels = append(panels, pn)
		if len(panels) >= 24 {
			break
		}
	}
	p.Panels = panels

	var notes []string
	for _, n := range p.Notes {
		n = displayClipRunes(n, 240)
		if n == "" {
			continue
		}
		notes = append(notes, n)
		if len(notes) >= 20 {
			break
		}
	}
	p.Notes = notes
}
