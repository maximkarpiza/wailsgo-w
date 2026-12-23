package preview

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"sync"
	"time"

	"wailsgo/internal/hidden"
)

type Options struct {
	ProjectRoot    string
	FrontendDir    string
	FrontendRel    string
	EngineDir      string
	ViteConfig     string
	PackageManager string
	AppName        string
}

type Session struct {
	ID          string   `json:"id"`
	Target      string   `json:"target"`
	URL         string   `json:"url"`
	Port        int      `json:"port"`
	VitePort    int      `json:"vitePort"`
	BackendPort int      `json:"backendPort,omitempty"`
	Backend     string   `json:"backend"`
	Warning     string   `json:"warning,omitempty"`
	Logs        []string `json:"logs"`
}

type logBuffer struct {
	mu    sync.Mutex
	lines []string
}

func (l *logBuffer) add(prefix, line string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.lines = append(l.lines, prefix+line)
	if len(l.lines) > 400 {
		l.lines = l.lines[len(l.lines)-400:]
	}
}

func (l *logBuffer) tail(n int) []string {
	l.mu.Lock()
	defer l.mu.Unlock()
	if len(l.lines) <= n {
		return append([]string(nil), l.lines...)
	}
	return append([]string(nil), l.lines[len(l.lines)-n:]...)
}

type proc struct {
	cmd  *exec.Cmd
	port int
	done chan struct{}
}

type proxyServer struct {
	server  *http.Server
	port    int
	target  string
	backend int
}

type Manager struct {
	mu           sync.Mutex
	opts         Options
	ctx          context.Context
	cancel       context.CancelFunc
	vite         *proc
	backend      *proc
	backendWarn  string
	proxies      map[string]*proxyServer
	logs         *logBuffer
	inspectorJS  string
	started      bool
	configPath   string
	backendBin   string
	backendPort  int
	backendReady bool
}

func NewManager(opts Options) *Manager {
	ctx, cancel := context.WithCancel(context.Background())
	m := &Manager{opts: opts, ctx: ctx, cancel: cancel, proxies: map[string]*proxyServer{}, logs: &logBuffer{}}
	if data, err := os.ReadFile(filepath.Join(opts.EngineDir, "inspector.js")); err == nil {
		m.inspectorJS = string(data)
	}
	return m
}

func freePort() (int, error) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return 0, err
	}
	defer l.Close()
	return l.Addr().(*net.TCPAddr).Port, nil
}

func (m *Manager) readPipe(r io.Reader, prefix string) {
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for sc.Scan() {
		m.logs.add(prefix, sc.Text())
	}
}

func (m *Manager) Start(target, entryURL string) (*Session, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if !m.started {
		if err := m.startViteLocked(); err != nil {
			return nil, err
		}
		if err := m.startBackendLocked(); err != nil {
			m.backendWarn = err.Error()
		}
		m.started = true
	}
	if target == "" {
		target = "windows"
	}
	px, ok := m.proxies[target]
	if !ok {
		p, err := m.startProxyLocked(target)
		if err != nil {
			return nil, err
		}
		px = p
		m.proxies[target] = p
	}
	if entryURL == "" {
		entryURL = "/"
	}
	if !strings.HasPrefix(entryURL, "/") {
		entryURL = "/" + entryURL
	}
	s := &Session{
		ID:          target,
		Target:      target,
		URL:         fmt.Sprintf("http://127.0.0.1:%d%s", px.port, entryURL),
		Port:        px.port,
		VitePort:    m.vite.port,
		BackendPort: m.backendPort,
		Backend:     "none",
		Warning:     m.backendWarn,
		Logs:        m.logs.tail(120),
	}
	if m.backendReady {
		s.Backend = "real"
	}
	return s, nil
}

func (m *Manager) startViteLocked() error {
	port, err := freePort()
	if err != nil {
		return err
	}
	cfgName := ".wailsgo.vite.config.mts"
	cfgPath := filepath.Join(m.opts.FrontendDir, cfgName)
	rootPosix := filepath.ToSlash(m.opts.FrontendDir)
	enginePlugin := "file:///" + strings.ReplaceAll(filepath.ToSlash(filepath.Join(m.opts.EngineDir, "vite-plugin-studio.mjs")), " ", "%20")
	var baseImport, baseExpr string
	if m.opts.ViteConfig != "" {
		ext := filepath.Ext(m.opts.ViteConfig)
		baseImport = fmt.Sprintf("import baseConfig from './%s';\n", m.opts.ViteConfig)
		_ = ext
		baseExpr = "const base = typeof baseConfig === 'function' ? await baseConfig(env) : (baseConfig && baseConfig.default ? baseConfig.default : baseConfig);"
	} else {
		baseExpr = "const base = {};"
	}
	cfg := fmt.Sprintf(`import { defineConfig, mergeConfig } from 'vite';
%sconst __studioPluginUrl = %s;
export default defineConfig(async (env) => {
  const mod = await import(/* @vite-ignore */ __studioPluginUrl);
  const studio = mod.default;
  %s
  return mergeConfig(base || {}, {
    plugins: [studio({ root: %s })],
    server: { host: '127.0.0.1', port: %d, strictPort: true },
  });
});
`, baseImport, jsString(enginePlugin), baseExpr, jsString(rootPosix), port)
	if err := os.WriteFile(cfgPath, []byte(cfg), 0o644); err != nil {
		return fmt.Errorf("не удалось записать временный конфиг Vite: %w", err)
	}
	m.configPath = cfgPath
	args := fmt.Sprintf(`npx vite --config %s --port %d --strictPort`, cfgName, port)
	cmd := hidden.Cmd(m.ctx, "cmd.exe", "/d", "/s", "/c", args)
	cmd.Dir = m.opts.FrontendDir
	cmd.Env = append(os.Environ(), "NO_COLOR=1", "FORCE_COLOR=0")
	stdout, _ := cmd.StdoutPipe()
	stderr, _ := cmd.StderrPipe()
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("не удалось запустить Vite: %w", err)
	}
	go m.readPipe(stdout, "[vite] ")
	go m.readPipe(stderr, "[vite] ")
	p := &proc{cmd: cmd, port: port, done: make(chan struct{})}
	go func() {
		_ = cmd.Wait()
		close(p.done)
	}()
	m.vite = p
	deadline := time.Now().Add(90 * time.Second)
	url := fmt.Sprintf("http://127.0.0.1:%d/", port)
	for time.Now().Before(deadline) {
		select {
		case <-p.done:
			return fmt.Errorf("Vite завершился при запуске: %s", strings.Join(m.logs.tail(15), " | "))
		default:
		}
		if resp, err := http.Get(url); err == nil {
			io.Copy(io.Discard, resp.Body)
			resp.Body.Close()
			if resp.StatusCode < 500 {
				return nil
			}
		}
		time.Sleep(250 * time.Millisecond)
	}
	return fmt.Errorf("Vite не ответил за 90 секунд: %s", strings.Join(m.logs.tail(15), " | "))
}

func (m *Manager) startBackendLocked() error {
	distDir := filepath.Join(m.opts.FrontendDir, "dist")
	if st, err := os.Stat(distDir); err != nil || !st.IsDir() {
		// build frontend once so go:embed has something to embed
		cmd := hidden.Cmd(m.ctx, "cmd.exe", "/d", "/s", "/c", "npx vite build")
		cmd.Dir = m.opts.FrontendDir
		cmd.Env = append(os.Environ(), "NO_COLOR=1")
		var out bytes.Buffer
		cmd.Stdout = &out
		cmd.Stderr = &out
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("не удалось собрать frontend для Go-бэкенда: %s", lastLines(out.String(), 6))
		}
	}
	port, err := freePort()
	if err != nil {
		return err
	}
	binDir := filepath.Join(m.opts.ProjectRoot, "bin")
	_ = os.MkdirAll(binDir, 0o755)
	bin := filepath.Join(binDir, ".wailsgo-preview.exe")
	args := []string{"build", "-tags", "server"}
	if modfile, mfErr := m.prepareServerModfileLocked(); mfErr == nil && modfile != "" {
		args = append(args, "-modfile", modfile, "-mod=mod")
	} else if mfErr != nil {
		m.logs.add("[studio] ", "эмуляция событий окна не применена: "+mfErr.Error())
	}
	args = append(args, "-o", bin, ".")
	build := hidden.Cmd(m.ctx, "go", args...)
	build.Dir = m.opts.ProjectRoot
	var out bytes.Buffer
	build.Stdout = &out
	build.Stderr = &out
	if err := build.Run(); err != nil {
		return fmt.Errorf("Go-бэкенд (server-режим) не собрался: %s", lastLines(out.String(), 8))
	}
	cmd := hidden.Cmd(m.ctx, bin)
	cmd.Dir = m.opts.ProjectRoot
	cmd.Env = append(os.Environ(), fmt.Sprintf("WAILS_SERVER_PORT=%d", port), "WAILS_SERVER_HOST=127.0.0.1")
	stdout, _ := cmd.StdoutPipe()
	stderr, _ := cmd.StderrPipe()
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("не удалось запустить Go-бэкенд: %w", err)
	}
	go m.readPipe(stdout, "[go] ")
	go m.readPipe(stderr, "[go] ")
	p := &proc{cmd: cmd, port: port, done: make(chan struct{})}
	go func() {
		_ = cmd.Wait()
		close(p.done)
	}()
	m.backend = p
	m.backendBin = bin
	deadline := time.Now().Add(40 * time.Second)
	health := fmt.Sprintf("http://127.0.0.1:%d/health", port)
	for time.Now().Before(deadline) {
		select {
		case <-p.done:
			return fmt.Errorf("Go-бэкенд завершился при запуске: %s", strings.Join(m.logs.tail(12), " | "))
		default:
		}
		if resp, err := http.Get(health); err == nil {
			io.Copy(io.Discard, resp.Body)
			resp.Body.Close()
			if resp.StatusCode == 200 {
				m.backendPort = port
				m.backendReady = true
				return nil
			}
		}
		time.Sleep(250 * time.Millisecond)
	}
	return fmt.Errorf("Go-бэкенд не ответил на /health: %s", strings.Join(m.logs.tail(12), " | "))
}

const serverWindowOnPatch = `func (w *serverWebviewWindow) on(eventID uint) {
	if w == nil || w.parent == nil {
		return
	}
	// WailsGo Studio preview: server mode has no native window, so lifecycle events
	// such as WindowRuntimeReady never fire. Emulate them for the preview backend.
	go func() {
		time.Sleep(150 * time.Millisecond)
		w.parent.emit(events.WindowEventType(eventID))
	}()
}`

const serverWindowRunPatch = `func (w *serverWebviewWindow) run() {
	if w == nil || w.parent == nil {
		return
	}
	// WailsGo Studio preview: server mode has no native window, so WindowRuntimeReady
	// never fires. Deliver it when the window "runs" (after OnWindowEvent callbacks
	// were registered and the app event loop has started).
	go func() {
		time.Sleep(100 * time.Millisecond)
		w.parent.emit(events.Common.WindowRuntimeReady)
	}()
}`

// prepareServerModfileLocked creates an alternate go.mod (via -modfile) that replaces
// the Wails module with a patched copy, so that window lifecycle events such as
// WindowRuntimeReady are delivered in server mode (preview backend).
// The project's own go.mod is never modified.
func (m *Manager) prepareServerModfileLocked() (string, error) {
	// If the project already replaces Wails itself, do not interfere.
	origMod, err := os.ReadFile(filepath.Join(m.opts.ProjectRoot, "go.mod"))
	if err != nil {
		return "", err
	}
	if strings.Contains(string(origMod), "replace github.com/wailsapp/wails/v3") {
		return "", nil
	}
	list := hidden.Cmd(m.ctx, "go", "list", "-m", "-f", "{{.Dir}}", "github.com/wailsapp/wails/v3")
	list.Dir = m.opts.ProjectRoot
	out, err := list.Output()
	if err != nil {
		return "", fmt.Errorf("go list: %w", err)
	}
	modDir := strings.TrimSpace(string(out))
	if modDir == "" {
		return "", errors.New("модуль wails/v3 не найден")
	}
	srcPath := filepath.Join(modDir, "pkg", "application", "application_server.go")
	data, err := os.ReadFile(srcPath)
	if err != nil {
		return "", err
	}
	reOn := regexp.MustCompile(`func \(w \*serverWebviewWindow\) on\(eventID uint\)\s*\{\}`)
	reRun := regexp.MustCompile(`func \(w \*serverWebviewWindow\) run\(\)\s*\{\}`)
	if !reOn.Match(data) || !reRun.Match(data) {
		return "", errors.New("сигнатуры serverWebviewWindow.on/run не найдены")
	}
	patched := reOn.ReplaceAllString(string(data), serverWindowOnPatch)
	patched = reRun.ReplaceAllString(patched, serverWindowRunPatch)
	if !strings.Contains(patched, "wails/v3/pkg/events") {
		patched = strings.Replace(patched, "\"time\"", "\"time\"\n\n\t\"github.com/wailsapp/wails/v3/pkg/events\"", 1)
	}

	tmpDir := filepath.Join(os.TempDir(), "wailsgo-backend")
	if err := os.MkdirAll(tmpDir, 0o755); err != nil {
		return "", err
	}
	patchedModDir := filepath.Join(tmpDir, "wailsmod")
	marker := filepath.Join(patchedModDir, ".studio-moddir")
	if b, err := os.ReadFile(marker); err != nil || strings.TrimSpace(string(b)) != modDir {
		_ = os.RemoveAll(patchedModDir)
		if err := copyModuleDir(modDir, patchedModDir); err != nil {
			return "", fmt.Errorf("копирование модуля wails: %w", err)
		}
		_ = os.WriteFile(marker, []byte(modDir), 0o644)
	}
	dstServer := filepath.Join(patchedModDir, "pkg", "application", "application_server.go")
	_ = os.Chmod(dstServer, 0o644)
	if err := os.WriteFile(dstServer, []byte(patched), 0o644); err != nil {
		return "", err
	}

	// Alternate go.mod/go.sum next to each other (same base name).
	altMod := filepath.Join(tmpDir, "preview.mod")
	altSum := filepath.Join(tmpDir, "preview.sum")
	replaceLine := fmt.Sprintf("\nreplace github.com/wailsapp/wails/v3 => %s\n", filepath.ToSlash(patchedModDir))
	if err := os.WriteFile(altMod, append(append([]byte(nil), origMod...), []byte(replaceLine)...), 0o644); err != nil {
		return "", err
	}
	if sum, err := os.ReadFile(filepath.Join(m.opts.ProjectRoot, "go.sum")); err == nil {
		_ = os.WriteFile(altSum, sum, 0o644)
	} else {
		_ = os.WriteFile(altSum, nil, 0o644)
	}
	return altMod, nil
}

func copyModuleDir(src, dst string) error {
	skipDirs := map[string]bool{"examples": true, "test": true, "tests": true, ".git": true, "node_modules": true}
	return filepath.WalkDir(src, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, p)
		if err != nil {
			return err
		}
		if rel == "." {
			return os.MkdirAll(dst, 0o755)
		}
		if d.IsDir() {
			if skipDirs[d.Name()] {
				return filepath.SkipDir
			}
			return os.MkdirAll(filepath.Join(dst, rel), 0o755)
		}
		in, err := os.Open(p)
		if err != nil {
			return err
		}
		defer in.Close()
		out, err := os.Create(filepath.Join(dst, rel))
		if err != nil {
			return err
		}
		defer out.Close()
		_, err = io.Copy(out, in)
		return err
	})
}

func (m *Manager) startProxyLocked(target string) (*proxyServer, error) {
	port, err := freePort()
	if err != nil {
		return nil, err
	}
	viteURL, _ := url.Parse(fmt.Sprintf("http://127.0.0.1:%d", m.vite.port))
	var backendURL *url.URL
	if m.backendReady && m.backendPort > 0 {
		backendURL, _ = url.Parse(fmt.Sprintf("http://127.0.0.1:%d", m.backendPort))
	}
	viteProxy := httputil.NewSingleHostReverseProxy(viteURL)
	origDirector := viteProxy.Director
	viteProxy.Director = func(r *http.Request) {
		origDirector(r)
		r.Header.Del("Accept-Encoding")
	}
	var snippet string
	viteProxy.ModifyResponse = func(resp *http.Response) error {
		ct := strings.ToLower(resp.Header.Get("Content-Type"))
		if !strings.Contains(ct, "text/html") {
			return nil
		}
		body, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			return err
		}
		injected := injectHTML(body, snippet)
		resp.Body = io.NopCloser(bytes.NewReader(injected))
		resp.ContentLength = int64(len(injected))
		resp.Header.Set("Content-Length", fmt.Sprintf("%d", len(injected)))
		resp.Header.Del("Content-Encoding")
		return nil
	}
	var backendProxy *httputil.ReverseProxy
	if backendURL != nil {
		backendProxy = httputil.NewSingleHostReverseProxy(backendURL)
		bOrig := backendProxy.Director
		backendProxy.Director = func(r *http.Request) {
			bOrig(r)
			// Wails server mode compares Origin with Host; the proxy keeps the browser's Host.
			r.Header.Set("Origin", "http://"+r.Host)
			r.Header.Set("Referer", "http://"+r.Host+"/")
		}
	}
	snippet = m.injectionSnippet(target, backendProxy != nil)
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/wails/") {
			if backendProxy == nil {
				http.Error(w, `{"error":"Go-бэкенд недоступен"}`, http.StatusBadGateway)
				return
			}
			backendProxy.ServeHTTP(w, r)
			return
		}
		viteProxy.ServeHTTP(w, r)
	})
	ln, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", port))
	if err != nil {
		return nil, err
	}
	srv := &http.Server{Handler: handler}
	ps := &proxyServer{server: srv, port: port, target: target}
	if m.backendReady {
		ps.backend = m.backendPort
	}
	go func() {
		_ = srv.Serve(ln)
	}()
	return ps, nil
}

func (m *Manager) injectionSnippet(target string, hasBackend bool) string {
	cfg := map[string]string{"target": target}
	cfgJSON, _ := json.Marshal(cfg)
	var b strings.Builder
	b.WriteString("<script>window.__STUDIO_TARGET__=")
	b.Write(cfgJSON)
	b.WriteString(";")
	if target == "android" {
		b.WriteString(`(function(){try{Object.defineProperty(navigator,'userAgent',{get:function(){return 'Mozilla/5.0 (Linux; Android 14; Pixel 8) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/126.0.0.0 Mobile Safari/537.36';}});}catch(e){}})();`)
	}
	b.WriteString(`window.__studioMark = window.__studioMark || function(el,id){try{if(el&&el.setAttribute)el.setAttribute('data-studio-id',id);}catch(e){}return el;};`)
	b.WriteString("</script>\n")
	if hasBackend {
		// Wails server mode normally injects this script itself; the preview page is served by Vite, so add it here
		// to receive events emitted from the real Go backend over WebSocket.
		b.WriteString(`<script src="/wails/custom.js"></script>` + "\n")
	}
	b.WriteString("<script>\n")
	b.WriteString(m.inspectorJS)
	b.WriteString("\n</script>")
	return b.String()
}

func injectHTML(html []byte, snippet string) []byte {
	s := string(html)
	lower := strings.ToLower(s)
	idx := strings.Index(lower, "<head")
	if idx >= 0 {
		if end := strings.Index(s[idx:], ">"); end >= 0 {
			pos := idx + end + 1
			return []byte(s[:pos] + "\n" + snippet + s[pos:])
		}
	}
	if idx := strings.Index(lower, "<html"); idx >= 0 {
		if end := strings.Index(s[idx:], ">"); end >= 0 {
			pos := idx + end + 1
			return []byte(s[:pos] + "\n" + snippet + s[pos:])
		}
	}
	return []byte(snippet + s)
}

func (m *Manager) Stop(target string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if target != "" {
		if px, ok := m.proxies[target]; ok {
			_ = px.server.Close()
			delete(m.proxies, target)
		}
		return
	}
	for k, px := range m.proxies {
		_ = px.server.Close()
		delete(m.proxies, k)
	}
	if m.vite != nil {
		killTree(m.vite.cmd)
		m.vite = nil
	}
	if m.backend != nil {
		killTree(m.backend.cmd)
		m.backend = nil
	}
	if m.backendBin != "" {
		_ = os.Remove(m.backendBin)
		m.backendBin = ""
	}
	m.backendReady = false
	m.started = false
	if m.configPath != "" {
		_ = os.Remove(m.configPath)
		m.configPath = ""
	}
}

func (m *Manager) Logs() []string {
	return m.logs.tail(150)
}

func killTree(cmd *exec.Cmd) {
	if cmd == nil || cmd.Process == nil {
		return
	}
	if runtime.GOOS == "windows" {
		k := hidden.Cmd(context.Background(), "taskkill", "/PID", fmt.Sprintf("%d", cmd.Process.Pid), "/T", "/F")
		_ = k.Run()
		return
	}
	_ = cmd.Process.Kill()
}

func lastLines(s string, n int) string {
	lines := strings.Split(strings.TrimSpace(s), "\n")
	if len(lines) > n {
		lines = lines[len(lines)-n:]
	}
	return strings.TrimSpace(strings.Join(lines, " | "))
}

func jsString(s string) string {
	b, _ := json.Marshal(s)
	return string(b)
}

var ErrNoProject = errors.New("проект не открыт")
