package runner

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"sync"
	"time"

	"wailsgo/internal/hidden"
)

type JobEvent struct {
	ID    string `json:"id"`
	Kind  string `json:"kind"`
	Line  string `json:"line,omitempty"`
	Done  bool   `json:"done"`
	OK    bool   `json:"ok"`
	Error string `json:"error,omitempty"`
}

type AndroidDevice struct {
	Serial string `json:"serial"`
	State  string `json:"state"`
	Model  string `json:"model"`
	IsEmu  bool   `json:"isEmulator"`
}

type job struct {
	id     string
	kind   string
	cancel context.CancelFunc
}

type Runner struct {
	mu    sync.Mutex
	jobs  map[string]*job
	emit  func(JobEvent)
	seq   int
	procs []*exec.Cmd
}

func New() *Runner {
	return &Runner{jobs: map[string]*job{}}
}

func (r *Runner) SetEmitter(fn func(JobEvent)) {
	r.mu.Lock()
	r.emit = fn
	r.mu.Unlock()
}

func (r *Runner) emitEvent(ev JobEvent) {
	r.mu.Lock()
	fn := r.emit
	r.mu.Unlock()
	if fn != nil {
		fn(ev)
	}
}

func (r *Runner) StartJob(kind string, fn func(ctx context.Context, log func(string)) error) string {
	r.mu.Lock()
	r.seq++
	id := fmt.Sprintf("job-%d", r.seq)
	ctx, cancel := context.WithCancel(context.Background())
	j := &job{id: id, kind: kind, cancel: cancel}
	r.jobs[id] = j
	r.mu.Unlock()
	go func() {
		log := func(line string) {
			for _, l := range strings.Split(strings.TrimRight(line, "\r\n"), "\n") {
				if strings.TrimSpace(l) == "" {
					continue
				}
				r.emitEvent(JobEvent{ID: id, Kind: kind, Line: l})
			}
		}
		err := fn(ctx, log)
		r.mu.Lock()
		delete(r.jobs, id)
		r.mu.Unlock()
		ev := JobEvent{ID: id, Kind: kind, Done: true, OK: err == nil}
		if err != nil {
			ev.Error = err.Error()
		}
		r.emitEvent(ev)
	}()
	return id
}

func (r *Runner) StopJob(id string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if j, ok := r.jobs[id]; ok {
		j.cancel()
		delete(r.jobs, id)
	}
}

func (r *Runner) StopAll() {
	r.mu.Lock()
	defer r.mu.Unlock()
	for id, j := range r.jobs {
		j.cancel()
		delete(r.jobs, id)
	}
	for _, p := range r.procs {
		killTree(p)
	}
	r.procs = nil
}

func killTree(cmd *exec.Cmd) {
	if cmd == nil || cmd.Process == nil {
		return
	}
	if runtime.GOOS == "windows" {
		_ = hidden.Cmd(context.Background(), "taskkill", "/PID", fmt.Sprintf("%d", cmd.Process.Pid), "/T", "/F").Run()
		return
	}
	_ = cmd.Process.Kill()
}

// runStreaming runs a command, streaming its output lines to log.
func (r *Runner) runStreaming(ctx context.Context, dir string, log func(string), name string, args ...string) error {
	return r.runStreamingEnv(ctx, dir, log, nil, name, args...)
}

func (r *Runner) runStreamingEnv(ctx context.Context, dir string, log func(string), extraEnv []string, name string, args ...string) error {
	cmd := hidden.Cmd(ctx, name, args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "NO_COLOR=1", "FORCE_COLOR=0")
	cmd.Env = append(cmd.Env, extraEnv...)
	stdout, _ := cmd.StdoutPipe()
	stderr, _ := cmd.StderrPipe()
	if err := cmd.Start(); err != nil {
		return err
	}
	r.mu.Lock()
	r.procs = append(r.procs, cmd)
	r.mu.Unlock()
	var wg sync.WaitGroup
	pipe := func(rd io.Reader) {
		defer wg.Done()
		sc := bufio.NewScanner(rd)
		sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
		for sc.Scan() {
			log(sc.Text())
		}
	}
	wg.Add(2)
	go pipe(stdout)
	go pipe(stderr)
	wg.Wait()
	err := cmd.Wait()
	if ctx.Err() != nil {
		killTree(cmd)
	}
	return err
}

func findADB() string {
	if p, err := exec.LookPath("adb"); err == nil {
		return p
	}
	for _, env := range []string{"ANDROID_HOME", "ANDROID_SDK_ROOT"} {
		if root := os.Getenv(env); root != "" {
			p := filepath.Join(root, "platform-tools", "adb.exe")
			if _, err := os.Stat(p); err == nil {
				return p
			}
			p2 := filepath.Join(root, "platform-tools", "adb")
			if _, err := os.Stat(p2); err == nil {
				return p2
			}
		}
	}
	return "adb"
}

func findEmulator() string {
	if p, err := exec.LookPath("emulator"); err == nil {
		return p
	}
	for _, env := range []string{"ANDROID_HOME", "ANDROID_SDK_ROOT"} {
		if root := os.Getenv(env); root != "" {
			p := filepath.Join(root, "emulator", "emulator.exe")
			if _, err := os.Stat(p); err == nil {
				return p
			}
			p2 := filepath.Join(root, "emulator", "emulator")
			if _, err := os.Stat(p2); err == nil {
				return p2
			}
		}
	}
	return "emulator"
}

func (r *Runner) ListAndroidDevices() ([]AndroidDevice, error) {
	adb := findADB()
	out, err := hidden.Cmd(context.Background(), adb, "devices", "-l").Output()
	if err != nil {
		return nil, fmt.Errorf("adb не выполнился: %w", err)
	}
	devices := []AndroidDevice{}
	for _, line := range strings.Split(string(out), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "List of devices") || strings.HasPrefix(line, "*") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		d := AndroidDevice{Serial: fields[0], State: fields[1], IsEmu: strings.HasPrefix(fields[0], "emulator-")}
		for _, f := range fields[2:] {
			if strings.HasPrefix(f, "model:") {
				d.Model = strings.TrimPrefix(f, "model:")
			}
		}
		devices = append(devices, d)
	}
	return devices, nil
}

func (r *Runner) ListAVDs() ([]string, error) {
	emu := findEmulator()
	out, err := hidden.Cmd(context.Background(), emu, "-list-avds").Output()
	if err != nil {
		return nil, fmt.Errorf("emulator -list-avds не выполнился: %w", err)
	}
	avds := []string{}
	for _, line := range strings.Split(string(out), "\n") {
		line = strings.TrimSpace(line)
		if line != "" && !strings.HasPrefix(line, "INFO") && !strings.HasPrefix(line, "WARNING") {
			avds = append(avds, line)
		}
	}
	return avds, nil
}

var (
	reAppNameTask = regexp.MustCompile(`(?m)^\s*APP_NAME:\s*["']?([^"'\r\n]+)["']?`)
	reAppIDTask   = regexp.MustCompile(`(?m)APP_ID:.*default\s+"([^"]+)"`)
	reAppIDGradle = regexp.MustCompile(`(?m)applicationId\s*=?\s*["']([^"']+)["']`)
)

// DetectAndroidMeta extracts APP_NAME and application id from the project files.
func DetectAndroidMeta(projectRoot, fallbackName string) (appName, appID string) {
	appName = fallbackName
	appID = "com.wails.app"
	if data, err := os.ReadFile(filepath.Join(projectRoot, "Taskfile.yml")); err == nil {
		if m := reAppNameTask.FindSubmatch(data); len(m) > 1 {
			appName = strings.TrimSpace(string(m[1]))
		}
	}
	if data, err := os.ReadFile(filepath.Join(projectRoot, "build", "android", "Taskfile.yml")); err == nil {
		if m := reAppIDTask.FindSubmatch(data); len(m) > 1 {
			appID = string(m[1])
		}
	}
	if data, err := os.ReadFile(filepath.Join(projectRoot, "build", "android", "app", "build.gradle")); err == nil {
		if m := reAppIDGradle.FindSubmatch(data); len(m) > 1 {
			appID = string(m[1])
		}
	}
	if appName == "" {
		appName = "app"
	}
	return appName, appID
}

// StartRealApp builds the frontend and the app binary, then launches it detached.
func (r *Runner) StartRealApp(projectRoot, frontendDir, appName string) string {
	return r.StartJob("app", func(ctx context.Context, log func(string)) error {
		log("Сборка фронтенда (vite build)...")
		if err := r.runStreaming(ctx, frontendDir, log, "cmd.exe", "/d", "/s", "/c", "npx vite build"); err != nil {
			return fmt.Errorf("сборка фронтенда не удалась: %w", err)
		}
		outDir := filepath.Join(os.TempDir(), "wailsgo-run")
		_ = os.MkdirAll(outDir, 0o755)
		exe := filepath.Join(outDir, "app.exe")
		log("Сборка приложения (go build)...")
		if err := r.runStreaming(ctx, projectRoot, log, "go", "build", "-o", exe, "."); err != nil {
			return fmt.Errorf("сборка приложения не удалась: %w", err)
		}
		log("Запуск приложения...")
		cmd := exec.Command(exe)
		cmd.Dir = projectRoot
		if err := cmd.Start(); err != nil {
			return fmt.Errorf("не удалось запустить приложение: %w", err)
		}
		r.mu.Lock()
		r.procs = append(r.procs, cmd)
		r.mu.Unlock()
		log(fmt.Sprintf("Приложение запущено (PID %d)", cmd.Process.Pid))
		go func() { _ = cmd.Wait() }()
		return nil
	})
}

// StartGoCommand runs a Go toolchain command in the project root as a background job.
func (r *Runner) StartGoCommand(kind, dir, name string, args ...string) string {
	return r.StartJob(kind, func(ctx context.Context, log func(string)) error {
		log("$ " + name + " " + strings.Join(args, " "))
		if err := r.runStreaming(ctx, dir, log, name, args...); err != nil {
			if ctx.Err() != nil {
				return errors.New("остановлено")
			}
			return err
		}
		log("Готово")
		return nil
	})
}

func findNDK() (string, error) {
	if env := os.Getenv("ANDROID_NDK_HOME"); env != "" {
		if st, err := os.Stat(env); err == nil && st.IsDir() {
			return env, nil
		}
	}
	sdk := os.Getenv("ANDROID_HOME")
	if sdk == "" {
		sdk = os.Getenv("ANDROID_SDK_ROOT")
	}
	if sdk == "" {
		return "", errors.New("не задан ANDROID_HOME — Android SDK не найден")
	}
	entries, err := os.ReadDir(filepath.Join(sdk, "ndk"))
	if err != nil || len(entries) == 0 {
		return "", errors.New("Android NDK не установлен (нет папок в ANDROID_HOME\\ndk)")
	}
	names := make([]string, 0, len(entries))
	for _, e := range entries {
		if e.IsDir() {
			names = append(names, e.Name())
		}
	}
	if len(names) == 0 {
		return "", errors.New("Android NDK не установлен")
	}
	sort.Strings(names)
	return filepath.Join(sdk, "ndk", names[len(names)-1]), nil
}

func androidHostTag() string {
	switch runtime.GOOS {
	case "windows":
		return "windows-x86_64"
	case "darwin":
		return "darwin-x86_64"
	default:
		return "linux-x86_64"
	}
}

func findNDKTool(toolchainBin, base string) (string, error) {
	for _, cand := range []string{base, base + ".cmd", base + ".exe"} {
		p := filepath.Join(toolchainBin, cand)
		if st, err := os.Stat(p); err == nil && !st.IsDir() {
			return p, nil
		}
	}
	return "", fmt.Errorf("в NDK не найден компилятор %s", base)
}

// buildAndroidAPK builds libwails.so with the NDK and assembles a debug APK with Gradle.
func (r *Runner) buildAndroidAPK(ctx context.Context, projectRoot string, log func(string), arch string) (string, error) {
	frontendDir := filepath.Join(projectRoot, "frontend")
	log("Сборка фронтенда (npm run build:dev)...")
	if err := r.runStreaming(ctx, frontendDir, log, "cmd.exe", "/d", "/s", "/c", "npm run build:dev"); err != nil {
		log("build:dev не сработал, пробую npx vite build...")
		if err2 := r.runStreaming(ctx, frontendDir, log, "cmd.exe", "/d", "/s", "/c", "npx vite build"); err2 != nil {
			return "", fmt.Errorf("сборка фронтенда не удалась: %w", err2)
		}
	}
	log("Генерация Android overlay (wails3 android overlay:gen)...")
	if err := r.runStreaming(ctx, projectRoot, log, "wails3", "android", "overlay:gen", "-out", "build/android/overlay.json", "-config", "build/config.yml"); err != nil {
		return "", fmt.Errorf("overlay:gen не удался: %w", err)
	}
	ndk, err := findNDK()
	if err != nil {
		return "", err
	}
	toolchainBin := filepath.Join(ndk, "toolchains", "llvm", "prebuilt", androidHostTag(), "bin")
	var ccBase, cxxBase, goarch, jniDir string
	if arch == "arm64" {
		ccBase, cxxBase, goarch, jniDir = "aarch64-linux-android21-clang", "aarch64-linux-android21-clang++", "arm64", "arm64-v8a"
	} else {
		ccBase, cxxBase, goarch, jniDir = "x86_64-linux-android21-clang", "x86_64-linux-android21-clang++", "amd64", "x86_64"
	}
	cc, err := findNDKTool(toolchainBin, ccBase)
	if err != nil {
		return "", err
	}
	cxx, err := findNDKTool(toolchainBin, cxxBase)
	if err != nil {
		return "", err
	}
	outSo := filepath.Join("build", "android", "app", "src", "main", "jniLibs", jniDir, "libwails.so")
	_ = os.MkdirAll(filepath.Join(projectRoot, filepath.Dir(outSo)), 0o755)
	log("Компиляция Go в libwails.so (" + goarch + ")...")
	env := []string{
		"CGO_ENABLED=1", "GOOS=android", "GOARCH=" + goarch,
		"CC=" + cc, "CXX=" + cxx,
	}
	if err := r.runStreamingEnv(ctx, projectRoot, log, env, "go", "build", "-buildmode=c-shared", "-overlay", "build/android/overlay.json", "-tags", "android,debug", "-buildvcs=false", "-gcflags=all=-l", "-o", outSo); err != nil {
		return "", fmt.Errorf("компиляция libwails.so не удалась: %w", err)
	}
	androidDir := filepath.Join(projectRoot, "build", "android")
	gradlew := "gradlew.bat"
	if _, err := os.Stat(filepath.Join(androidDir, gradlew)); err != nil {
		gradlew = "./gradlew"
	}
	log("Сборка APK (gradle assembleDebug)...")
	if err := r.runStreaming(ctx, androidDir, log, "cmd.exe", "/d", "/s", "/c", gradlew+" assembleDebug --no-daemon"); err != nil {
		return "", fmt.Errorf("gradle assembleDebug не удался: %w", err)
	}
	apk := filepath.Join(projectRoot, "build", "android", "app", "build", "outputs", "apk", "debug", "app-debug.apk")
	if st, err := os.Stat(apk); err != nil || st.IsDir() {
		candidates, _ := filepath.Glob(filepath.Join(projectRoot, "build", "android", "app", "build", "outputs", "apk", "debug", "*.apk"))
		if len(candidates) == 0 {
			return "", fmt.Errorf("APK не найден: %s", apk)
		}
		apk = candidates[0]
	}
	return apk, nil
}

// StartAndroid builds the Android APK, installs it on the selected device/emulator and launches it.
func (r *Runner) StartAndroid(projectRoot, appName, appID, device, avd string, startEmulator bool) string {
	return r.StartJob("android", func(ctx context.Context, log func(string)) error {
		adb := findADB()
		devices, err := r.ListAndroidDevices()
		if err != nil {
			return err
		}
		serial := device
		if serial == "" {
			for _, d := range devices {
				if d.State == "device" {
					serial = d.Serial
					break
				}
			}
		}
		if serial == "" {
			if !startEmulator || avd == "" {
				return errors.New("нет подключённого Android-устройства или эмулятора (проверьте adb devices)")
			}
			log("Запуск эмулятора " + avd + "...")
			emu := findEmulator()
			cmd := exec.Command(emu, "-avd", avd, "-no-snapshot-save", "-no-boot-anim")
			if err := cmd.Start(); err != nil {
				return fmt.Errorf("не удалось запустить эмулятор: %w", err)
			}
			r.mu.Lock()
			r.procs = append(r.procs, cmd)
			r.mu.Unlock()
			deadline := time.Now().Add(240 * time.Second)
			for time.Now().Before(deadline) {
				ds, _ := r.ListAndroidDevices()
				for _, d := range ds {
					if d.State == "device" {
						serial = d.Serial
						break
					}
				}
				if serial != "" {
					break
				}
				time.Sleep(2 * time.Second)
			}
			if serial == "" {
				return errors.New("эмулятор не появился в adb за 240 секунд")
			}
			log("Эмулятор запущен: " + serial)
		} else {
			log("Устройство: " + serial)
		}
		serialArch := "arm64"
		if strings.HasPrefix(serial, "emulator-") {
			serialArch = "amd64"
		}
		apk, err := r.buildAndroidAPK(ctx, projectRoot, log, serialArch)
		if err != nil {
			return err
		}
		log("Установка APK: " + apk)
		install := hidden.Cmd(ctx, adb, "-s", serial, "install", "-r", apk)
		if out, err := install.CombinedOutput(); err != nil {
			log(string(out))
			log("Повторная установка с удалением старой версии...")
			_ = hidden.Cmd(ctx, adb, "-s", serial, "uninstall", appID).Run()
			install2 := hidden.Cmd(ctx, adb, "-s", serial, "install", apk)
			if out2, err2 := install2.CombinedOutput(); err2 != nil {
				return fmt.Errorf("adb install не удался: %v: %s", err2, strings.TrimSpace(string(out2)))
			}
		} else if strings.TrimSpace(string(out)) != "" {
			log(string(out))
		}
		component := appID + "/com.wails.app.MainActivity"
		log("Запуск " + component)
		start := hidden.Cmd(ctx, adb, "-s", serial, "shell", "am", "start", "-n", component)
		if out, err := start.CombinedOutput(); err != nil {
			return fmt.Errorf("am start не удался: %v: %s", err, strings.TrimSpace(string(out)))
		}
		log("Готово: приложение запущено на " + serial)
		return nil
	})
}
