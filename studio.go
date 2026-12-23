package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/wailsapp/wails/v3/pkg/application"

	"wailsgo/internal/preview"
	"wailsgo/internal/project"
	"wailsgo/internal/rewrite"
	"wailsgo/internal/runner"
)

type PreviewRequest struct {
	Target string `json:"target"`
	Window string `json:"window,omitempty"`
}

type ImportInfo struct {
	Path  string   `json:"path"`
	Names []string `json:"names"`
}

type EditRequest struct {
	Op         string      `json:"op"`
	File       string      `json:"file"`
	ID         string      `json:"id,omitempty"`
	TargetID   string      `json:"targetId,omitempty"`
	Name       string      `json:"name,omitempty"`
	Value      string      `json:"value,omitempty"`
	HTML       string      `json:"html,omitempty"`
	Position   string      `json:"position,omitempty"`
	Event      string      `json:"event,omitempty"`
	Call       string      `json:"call,omitempty"`
	ImportInfo *ImportInfo `json:"importInfo,omitempty"`
	Template   string      `json:"template,omitempty"`
	Selector   string      `json:"selector,omitempty"`
	SelfClose  *bool       `json:"selfClosing,omitempty"`
}

type EditResponse struct {
	OK               bool               `json:"ok"`
	File             string             `json:"file"`
	Message          string             `json:"message"`
	TypeCheck        *rewrite.TypeCheck `json:"typeCheck,omitempty"`
	Files            []string           `json:"files,omitempty"`
	CreatedComponent string             `json:"createdComponent,omitempty"`
}

type WindowOptionsUpdate struct {
	File   string         `json:"file"`
	Offset int            `json:"offset"`
	Values map[string]any `json:"values"`
}

type AndroidRunRequest struct {
	Device        string `json:"device"`
	AVD           string `json:"avd"`
	StartEmulator bool   `json:"startEmulator"`
}

type JobStart struct {
	ID string `json:"id"`
}

type UndoResult struct {
	OK      bool   `json:"ok"`
	File    string `json:"file"`
	Message string `json:"message"`
}

type AndroidEnv struct {
	Devices []runner.AndroidDevice `json:"devices"`
	AVDs    []string               `json:"avds"`
	ADB     bool                   `json:"adb"`
	Warning string                 `json:"warning,omitempty"`
}

type snapshot struct {
	path    string
	before  []byte
	after   []byte
	created bool
	deleted bool
}

type StudioService struct {
	mu             sync.Mutex
	app            *application.App
	runner         *runner.Runner
	info           *project.ProjectInfo
	preview        *preview.Manager
	engineDir      string
	initialProject string
	undoStack      []snapshot
	redoStack      []snapshot
	backupStop     chan struct{}
	backupLast     map[string]string
	aiSeq          int
	aiCancels      map[string]context.CancelFunc
	aiLoginSeq     int
	aiLogins       map[string]context.CancelFunc
	displayMu      sync.Mutex
	displaySeq     int
	displayID      string
	displayCancel  context.CancelFunc
	previewCmdMu   sync.Mutex
	previewCmdSeq  int
	previewCmds    map[string]chan previewCommandResult
}

func NewStudioService() *StudioService {
	return &StudioService{}
}

func (s *StudioService) SetApp(app *application.App) {
	s.app = app
}

func (s *StudioService) SetRunner(r *runner.Runner) {
	s.runner = r
}

// SetInitialProject sets a project folder passed on the command line.
func (s *StudioService) SetInitialProject(path string) {
	s.mu.Lock()
	s.initialProject = path
	s.mu.Unlock()
}

// InitialProject returns and clears the project folder passed on the command line.
func (s *StudioService) InitialProject() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	p := s.initialProject
	s.initialProject = ""
	return p
}

func (s *StudioService) ensureProject() error {
	if s.info == nil {
		return errors.New("проект не открыт")
	}
	return nil
}

func (s *StudioService) frontendAbs() string {
	return filepath.Join(s.info.Path, filepath.FromSlash(s.info.FrontendDir))
}

func (s *StudioService) Shutdown() {
	s.cancelDisplayAnalysis()
	s.failPreviewCommands("приложение закрывается")
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.preview != nil {
		s.preview.Stop("")
	}
	if s.runner != nil {
		s.runner.StopAll()
	}
	s.stopBackupLoopLocked()
}

// PickProjectFolder opens the native folder picker and returns the selected path.
func (s *StudioService) PickProjectFolder() (string, error) {
	app := s.app
	if app == nil {
		app = application.Get()
	}
	if app == nil {
		return "", errors.New("приложение ещё не готово")
	}
	path, err := app.Dialog.OpenFile().
		CanChooseDirectories(true).
		CanChooseFiles(false).
		SetTitle("Выберите папку Wails-проекта").
		PromptForSingleSelection()
	if err != nil {
		return "", err
	}
	return path, nil
}

// OpenProject scans a Wails 3 project folder and returns its structure.
func (s *StudioService) OpenProject(path string) (*project.ProjectInfo, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if strings.TrimSpace(path) == "" {
		return nil, errors.New("не указан путь к проекту")
	}
	if s.preview != nil {
		s.preview.Stop("")
		s.preview = nil
	}
	if s.runner != nil {
		s.runner.StopAll()
	}
	s.stopBackupLoopLocked()
	s.info = nil
	s.undoStack = nil
	s.redoStack = nil

	info, err := project.Scan(path)
	if err != nil {
		return nil, err
	}
	engineDir, err := rewrite.FindEngineDir()
	if err != nil {
		info.Warnings = append(info.Warnings, "Node-движок не найден: "+err.Error())
	}
	s.engineDir = engineDir
	s.info = info
	if engineDir != "" {
		s.preview = preview.NewManager(preview.Options{
			ProjectRoot:    info.Path,
			FrontendDir:    filepath.Join(info.Path, filepath.FromSlash(info.FrontendDir)),
			FrontendRel:    info.FrontendDir,
			EngineDir:      engineDir,
			ViteConfig:     info.ViteConfig,
			PackageManager: info.PackageManager,
			AppName:        info.Name,
		})
	}
	s.startBackupLoopLocked()
	return info, nil
}

// StartPreview starts the instrumented Vite dev server, real Go backend (server mode) and proxy for the target.
func (s *StudioService) StartPreview(req PreviewRequest) (*preview.Session, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.ensureProject(); err != nil {
		return nil, err
	}
	if s.preview == nil {
		return nil, errors.New("Node-движок не найден — превью недоступно")
	}
	target := req.Target
	if target == "" {
		target = "windows"
	}
	entry := "/"
	if target == "windows" && req.Window != "" {
		for _, w := range s.info.Windows {
			if w.Name == req.Window {
				if w.URL != "" {
					entry = w.URL
				}
				break
			}
		}
	}
	return s.preview.Start(target, entry)
}

func (s *StudioService) StopPreview(target string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.preview != nil {
		s.preview.Stop(target)
	}
	return nil
}

func (s *StudioService) GetPreviewLogs() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.preview == nil {
		return []string{}
	}
	return s.preview.Logs()
}

func (s *StudioService) readSnapshot(abs string) ([]byte, error) {
	return os.ReadFile(abs)
}

// ApplyEdit rewrites a frontend source file through the Node engine and autosaves it.
func (s *StudioService) ApplyEdit(req EditRequest) (*EditResponse, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.ensureProject(); err != nil {
		return nil, err
	}
	if s.engineDir == "" {
		return nil, errors.New("Node-движок не найден")
	}
	frontend := s.frontendAbs()
	abs := filepath.Join(frontend, filepath.FromSlash(req.File))
	before, err := s.readSnapshot(abs)
	if err != nil {
		return nil, fmt.Errorf("не удалось прочитать %s: %w", req.File, err)
	}
	rreq := rewrite.EditRequest{
		Op: req.Op, File: req.File, ID: req.ID, TargetID: req.TargetID, Name: req.Name,
		Value: req.Value, HTML: req.HTML, Position: req.Position, Event: req.Event, Call: req.Call,
		Template: req.Template, Selector: req.Selector, SelfClose: req.SelfClose,
	}
	if req.ImportInfo != nil {
		rreq.ImportInfo = &rewrite.ImportInfo{Path: req.ImportInfo.Path, Names: req.ImportInfo.Names}
	}
	res, err := rewrite.ApplyEdit(context.Background(), s.engineDir, frontend, rreq)
	if err != nil {
		return nil, err
	}
	resp := &EditResponse{OK: res.OK, File: res.File, Message: res.Message, TypeCheck: res.TypeCheck, Files: res.Files, CreatedComponent: res.CreatedComponent}
	if res.OK {
		if after, err := os.ReadFile(abs); err == nil {
			s.pushUndo(snapshot{path: abs, before: before, after: after})
		}
	}
	return resp, nil
}

func (s *StudioService) pushUndo(snap snapshot) {
	s.undoStack = append(s.undoStack, snap)
	if len(s.undoStack) > 100 {
		s.undoStack = s.undoStack[len(s.undoStack)-100:]
	}
	s.redoStack = nil
}

func (s *StudioService) Undo() (*UndoResult, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.undoStack) == 0 {
		return &UndoResult{OK: false, Message: "Нечего отменять"}, nil
	}
	snap := s.undoStack[len(s.undoStack)-1]
	s.undoStack = s.undoStack[:len(s.undoStack)-1]
	if snap.created {
		if err := os.Remove(snap.path); err != nil && !os.IsNotExist(err) {
			return nil, err
		}
	} else if err := os.WriteFile(snap.path, snap.before, 0o644); err != nil {
		return nil, err
	}
	s.redoStack = append(s.redoStack, snap)
	rel, _ := filepath.Rel(s.info.Path, snap.path)
	return &UndoResult{OK: true, File: filepath.ToSlash(rel), Message: "Отменено"}, nil
}

func (s *StudioService) Redo() (*UndoResult, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.redoStack) == 0 {
		return &UndoResult{OK: false, Message: "Нечего повторять"}, nil
	}
	snap := s.redoStack[len(s.redoStack)-1]
	s.redoStack = s.redoStack[:len(s.redoStack)-1]
	if snap.deleted {
		if err := os.Remove(snap.path); err != nil && !os.IsNotExist(err) {
			return nil, err
		}
	} else if err := os.WriteFile(snap.path, snap.after, 0o644); err != nil {
		return nil, err
	}
	s.undoStack = append(s.undoStack, snap)
	rel, _ := filepath.Rel(s.info.Path, snap.path)
	return &UndoResult{OK: true, File: filepath.ToSlash(rel), Message: "Повторено"}, nil
}

// UpdateWindowOptions edits a window options literal in Go source and rescans the project.
func (s *StudioService) UpdateWindowOptions(req WindowOptionsUpdate) (*project.ProjectInfo, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.ensureProject(); err != nil {
		return nil, err
	}
	abs := filepath.Join(s.info.Path, filepath.FromSlash(req.File))
	before, err := s.readSnapshot(abs)
	if err != nil {
		return nil, fmt.Errorf("не удалось прочитать %s: %w", req.File, err)
	}
	if err := rewrite.UpdateWindowOptions(s.info.Path, req.File, req.Offset, req.Values); err != nil {
		return nil, err
	}
	if after, err := os.ReadFile(abs); err == nil {
		s.pushUndo(snapshot{path: abs, before: before, after: after})
	}
	info, err := project.Scan(s.info.Path)
	if err != nil {
		return nil, err
	}
	s.info = info
	return info, nil
}

func (s *StudioService) RescanProject() (*project.ProjectInfo, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.ensureProject(); err != nil {
		return nil, err
	}
	info, err := project.Scan(s.info.Path)
	if err != nil {
		return nil, err
	}
	s.info = info
	return info, nil
}

func (s *StudioService) AndroidEnvironment() (*AndroidEnv, error) {
	env := &AndroidEnv{Devices: []runner.AndroidDevice{}, AVDs: []string{}}
	if s.runner == nil {
		return env, nil
	}
	devices, err := s.runner.ListAndroidDevices()
	if err != nil {
		env.Warning = err.Error()
	} else {
		env.Devices = devices
		env.ADB = true
	}
	avds, err := s.runner.ListAVDs()
	if err != nil {
		if env.Warning != "" {
			env.Warning += "; " + err.Error()
		} else {
			env.Warning = err.Error()
		}
	} else {
		env.AVDs = avds
	}
	return env, nil
}

// RunOnAndroid builds the Android APK, installs and launches it on a device or emulator.
func (s *StudioService) RunOnAndroid(req AndroidRunRequest) (*JobStart, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.ensureProject(); err != nil {
		return nil, err
	}
	if s.runner == nil {
		return nil, errors.New("раннер не инициализирован")
	}
	appName, appID := runner.DetectAndroidMeta(s.info.Path, s.info.Name)
	id := s.runner.StartAndroid(s.info.Path, appName, appID, req.Device, req.AVD, req.StartEmulator)
	return &JobStart{ID: id}, nil
}

// LaunchRealApp builds and launches the real project application for final verification.
func (s *StudioService) LaunchRealApp() (*JobStart, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.ensureProject(); err != nil {
		return nil, err
	}
	if s.runner == nil {
		return nil, errors.New("раннер не инициализирован")
	}
	id := s.runner.StartRealApp(s.info.Path, s.frontendAbs(), s.info.Name)
	return &JobStart{ID: id}, nil
}

// OpenPreviewURL opens a URL (for example the preview proxy) in the system browser.
func (s *StudioService) OpenPreviewURL(url string) error {
	if strings.TrimSpace(url) == "" {
		return errors.New("пустой URL")
	}
	app := s.app
	if app == nil {
		app = application.Get()
	}
	if app == nil {
		return errors.New("приложение ещё не готово")
	}
	return app.Browser.OpenURL(url)
}

// CopyToClipboard copies text to the system clipboard.
func (s *StudioService) CopyToClipboard(text string) error {
	app := s.app
	if app == nil {
		app = application.Get()
	}
	if app == nil {
		return errors.New("приложение ещё не готово")
	}
	if app.Clipboard.SetText(text) {
		return nil
	}
	return errors.New("не удалось скопировать в буфер обмена")
}

func (s *StudioService) StopJob(id string) error {
	if s.runner != nil {
		s.runner.StopJob(id)
	}
	return nil
}

func (s *StudioService) CloseProject() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.preview != nil {
		s.preview.Stop("")
		s.preview = nil
	}
	if s.runner != nil {
		s.runner.StopAll()
	}
	s.stopBackupLoopLocked()
	s.info = nil
	s.undoStack = nil
	s.redoStack = nil
	return nil
}
