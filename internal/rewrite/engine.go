package rewrite

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"wailsgo/internal/hidden"
)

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

type TypeCheck struct {
	Skipped bool   `json:"skipped"`
	OK      bool   `json:"ok"`
	Output  string `json:"output"`
}

type EditResult struct {
	OK               bool       `json:"ok"`
	File             string     `json:"file"`
	Message          string     `json:"message"`
	TypeCheck        *TypeCheck `json:"typeCheck,omitempty"`
	Files            []string   `json:"files,omitempty"`
	CreatedComponent string     `json:"createdComponent,omitempty"`
}

// FindEngineDir locates the Node engine directory relative to the editor binary or cwd.
func FindEngineDir() (string, error) {
	if env := os.Getenv("WAILS_STUDIO_ENGINE"); env != "" {
		if st, err := os.Stat(filepath.Join(env, "cli.mjs")); err == nil && !st.IsDir() {
			return env, nil
		}
	}
	hasCLI := func(dir string) bool {
		st, err := os.Stat(filepath.Join(dir, "cli.mjs"))
		return err == nil && !st.IsDir()
	}
	var starts []string
	if exe, err := os.Executable(); err == nil {
		starts = append(starts, filepath.Dir(exe))
	}
	if wd, err := os.Getwd(); err == nil {
		starts = append(starts, wd)
	}
	for _, start := range starts {
		dir := start
		for i := 0; i < 6; i++ {
			cand := filepath.Join(dir, "engine")
			if hasCLI(cand) {
				abs, _ := filepath.Abs(cand)
				return abs, nil
			}
			parent := filepath.Dir(dir)
			if parent == dir {
				break
			}
			dir = parent
		}
	}
	return "", errors.New("не найдена папка engine (cli.mjs) рядом с редактором")
}

// ApplyEdit invokes the Node engine to rewrite a frontend source file.
func ApplyEdit(ctx context.Context, engineDir, frontendRoot string, req EditRequest) (*EditResult, error) {
	payload := map[string]any{"root": frontendRoot}
	raw, err := json.Marshal(req)
	if err != nil {
		return nil, err
	}
	var m map[string]any
	_ = json.Unmarshal(raw, &m)
	for k, v := range m {
		if k == "selfClosing" {
			continue
		}
		payload[k] = v
	}
	if req.Template != "" {
		payload["template"] = req.Template
	}
	if req.SelfClose != nil {
		payload["selfClosing"] = *req.SelfClose
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	cctx, cancel := context.WithTimeout(ctx, 90*time.Second)
	defer cancel()
	cmd := hidden.Cmd(cctx, "node", filepath.Join(engineDir, "cli.mjs"))
	cmd.Dir = engineDir
	cmd.Stdin = bytes.NewReader(body)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	runErr := cmd.Run()
	outStr := strings.TrimSpace(stdout.String())
	if outStr == "" {
		msg := strings.TrimSpace(stderr.String())
		if runErr != nil {
			return nil, fmt.Errorf("движок не ответил: %v: %s", runErr, msg)
		}
		return nil, fmt.Errorf("движок вернул пустой ответ: %s", msg)
	}
	var res EditResult
	if err := json.Unmarshal([]byte(outStr), &res); err != nil {
		return nil, fmt.Errorf("некорректный ответ движка: %v (%s)", err, truncate(outStr, 300))
	}
	return &res, nil
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "…"
}
