package main

import (
	"context"
	"errors"
	"fmt"
	"go/format"
	"os"
	"path/filepath"
	"strings"
	"time"

	"wailsgo/internal/hidden"
	"wailsgo/internal/project"
)

type GoFileContent struct {
	Path        string             `json:"path"`
	Content     string             `json:"content"`
	Lines       int                `json:"lines"`
	Package     string             `json:"package,omitempty"`
	Symbols     []project.GoSymbol `json:"symbols,omitempty"`
	FormatError string             `json:"formatError,omitempty"`
}

// GoOutline returns Go packages, files and symbols of the open project.
func (s *StudioService) GoOutline() ([]project.GoPackageInfo, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.ensureProject(); err != nil {
		return nil, err
	}
	return project.ScanGo(s.info.Path)
}

func (s *StudioService) resolveGoPathLocked(rel string) (abs string, disp string, err error) {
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
	abs = filepath.Join(root, filepath.FromSlash(clean))
	if !aiWithin(root, abs) {
		return "", "", errors.New("путь вне проекта")
	}
	if st, statErr := os.Stat(abs); statErr == nil && st.IsDir() {
		return "", "", errors.New("указана папка, а не файл")
	}
	relOut, _ := filepath.Rel(root, abs)
	return abs, filepath.ToSlash(relOut), nil
}

func countLines(text string) int {
	return strings.Count(strings.ReplaceAll(text, "\r\n", "\n"), "\n") + 1
}

// ReadGoFile returns a Go file's content with its outline.
func (s *StudioService) ReadGoFile(rel string) (*GoFileContent, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	abs, disp, err := s.resolveGoPathLocked(rel)
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(abs)
	if err != nil {
		return nil, fmt.Errorf("не удалось прочитать %s: %w", disp, err)
	}
	fi, _ := project.ScanGoFile(s.info.Path, disp)
	content := string(data)
	return &GoFileContent{
		Path:    disp,
		Content: content,
		Lines:   countLines(content),
		Package: fi.Package,
		Symbols: fi.Symbols,
	}, nil
}

// SaveGoFile saves a Go file, formatting it with gofmt when the syntax is valid.
func (s *StudioService) SaveGoFile(rel, content string) (*GoFileContent, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	abs, disp, err := s.resolveGoPathLocked(rel)
	if err != nil {
		return nil, err
	}
	if !strings.HasSuffix(strings.ToLower(abs), ".go") {
		return nil, errors.New("редактор Go сохраняет только файлы .go")
	}
	before, err := os.ReadFile(abs)
	if err != nil {
		return nil, fmt.Errorf("не удалось прочитать %s: %w", disp, err)
	}
	out := content
	formatErr := ""
	if formatted, ferr := format.Source([]byte(content)); ferr != nil {
		formatErr = ferr.Error()
	} else {
		out = string(formatted)
	}
	if out != string(before) {
		if err := os.WriteFile(abs, []byte(out), 0o644); err != nil {
			return nil, err
		}
		s.pushUndo(snapshot{path: abs, before: before, after: []byte(out)})
	}
	fi, _ := project.ScanGoFile(s.info.Path, disp)
	return &GoFileContent{
		Path:        disp,
		Content:     out,
		Lines:       countLines(out),
		Package:     fi.Package,
		Symbols:     fi.Symbols,
		FormatError: formatErr,
	}, nil
}

// GoFormatFile formats a Go file with gofmt and saves it.
func (s *StudioService) GoFormatFile(rel string) (*GoFileContent, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	abs, disp, err := s.resolveGoPathLocked(rel)
	if err != nil {
		return nil, err
	}
	before, err := os.ReadFile(abs)
	if err != nil {
		return nil, fmt.Errorf("не удалось прочитать %s: %w", disp, err)
	}
	formatted, ferr := format.Source(before)
	if ferr != nil {
		return nil, fmt.Errorf("синтаксическая ошибка, gofmt не применён: %v", ferr)
	}
	if string(formatted) != string(before) {
		if err := os.WriteFile(abs, formatted, 0o644); err != nil {
			return nil, err
		}
		s.pushUndo(snapshot{path: abs, before: before, after: formatted})
	}
	fi, _ := project.ScanGoFile(s.info.Path, disp)
	return &GoFileContent{
		Path:    disp,
		Content: string(formatted),
		Lines:   countLines(string(formatted)),
		Package: fi.Package,
		Symbols: fi.Symbols,
	}, nil
}

// projectBindingsArgs mirrors the project's own `wails3 generate bindings` flags
// (for example -ts -i from build/Taskfile.yml) so regenerated bindings keep the
// same language and layout as before.
func (s *StudioService) projectBindingsArgs() []string {
	args := []string{"generate", "bindings"}
	if s.info == nil {
		return args
	}
	for _, rel := range []string{"build/Taskfile.yml", "Taskfile.yml"} {
		data, err := os.ReadFile(filepath.Join(s.info.Path, filepath.FromSlash(rel)))
		if err != nil {
			continue
		}
		for _, line := range strings.Split(string(data), "\n") {
			if !strings.Contains(line, "generate bindings") {
				continue
			}
			fields := strings.Fields(line)
			has := func(f string) bool {
				for _, x := range fields {
					if strings.Trim(x, `"'`) == f {
						return true
					}
				}
				return false
			}
			if has("-clean=true") {
				args = append(args, "-clean=true")
			}
			if has("-ts") {
				args = append(args, "-ts")
			}
			if has("-i") {
				args = append(args, "-i")
			}
			return args
		}
	}
	return args
}

// goDefaultTargetsLocked returns project package patterns for build/vet/test,
// skipping Wails template packages under build/ (e.g. build/ios has package main
// without a main function, so `go build ./...` fails on it).
func (s *StudioService) goDefaultTargetsLocked(ctx context.Context) []string {
	if s.info == nil {
		return []string{"./..."}
	}
	cctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	cmd := hidden.Cmd(cctx, "go", "list", "./...")
	cmd.Dir = s.info.Path
	cmd.Env = append(os.Environ(), "NO_COLOR=1", "FORCE_COLOR=0")
	out, err := cmd.Output()
	if err != nil {
		return []string{"./..."}
	}
	var pkgs []string
	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if strings.Contains(line, "/build/") || strings.HasSuffix(line, "/build") {
			continue
		}
		pkgs = append(pkgs, line)
	}
	if len(pkgs) == 0 {
		return []string{"./..."}
	}
	return pkgs
}

func (s *StudioService) goDefaultTargets(ctx context.Context) []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.goDefaultTargetsLocked(ctx)
}

func (s *StudioService) isWailsProjectLocked() bool {
	if s.info == nil {
		return false
	}
	if data, err := os.ReadFile(filepath.Join(s.info.Path, "go.mod")); err == nil &&
		strings.Contains(string(data), "github.com/wailsapp/wails") {
		return true
	}
	if _, err := os.Stat(filepath.Join(s.info.Path, "build", "config.yml")); err == nil {
		return true
	}
	return false
}

// resolveGoAction maps an action name to a command. For Wails projects "build"
// runs the full `wails3 build` (frontend, bindings, Go, resources); "go-build"
// is always the quick Go-only compile check.
func (s *StudioService) resolveGoAction(action string) (kind, name string, args []string, err error) {
	if s.info == nil {
		return "", "", nil, errors.New("проект не открыт")
	}
	switch strings.TrimSpace(strings.ToLower(action)) {
	case "build":
		if s.isWailsProjectLocked() {
			return "wails-build", "wails3", []string{"build"}, nil
		}
		return "go-build", "go", append([]string{"build"}, s.goDefaultTargetsLocked(context.Background())...), nil
	case "go-build":
		return "go-build", "go", append([]string{"build"}, s.goDefaultTargetsLocked(context.Background())...), nil
	case "wails-build":
		return "wails-build", "wails3", []string{"build"}, nil
	case "vet":
		return "go-vet", "go", append([]string{"vet"}, s.goDefaultTargetsLocked(context.Background())...), nil
	case "test":
		return "go-test", "go", append([]string{"test"}, s.goDefaultTargetsLocked(context.Background())...), nil
	case "fmt":
		return "go-fmt", "go", []string{"fmt", "./..."}, nil
	case "tidy":
		return "go-tidy", "go", []string{"mod", "tidy"}, nil
	case "generate":
		return "go-generate", "go", []string{"generate", "./..."}, nil
	case "bindings":
		return "bindings", "wails3", s.projectBindingsArgs(), nil
	}
	return "", "", nil, fmt.Errorf("неизвестное действие Go: %s", action)
}

// RunGoAction starts a Go/Wails toolchain task as a job.
func (s *StudioService) RunGoAction(action string) (*JobStart, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.ensureProject(); err != nil {
		return nil, err
	}
	if s.runner == nil {
		return nil, errors.New("раннер не инициализирован")
	}
	kind, name, args, err := s.resolveGoAction(action)
	if err != nil {
		return nil, err
	}
	id := s.runner.StartGoCommand(kind, s.info.Path, name, args...)
	return &JobStart{ID: id}, nil
}
