package project

import (
	"os"
	"testing"
)

func scanIfExists(t *testing.T, path string) *ProjectInfo {
	t.Helper()
	if _, err := os.Stat(path); err != nil {
		t.Skipf("проект %s недоступен", path)
	}
	info, err := Scan(path)
	if err != nil {
		t.Fatalf("Scan(%s): %v", path, err)
	}
	return info
}

func findWindow(info *ProjectInfo, name string) *WindowInfo {
	for i := range info.Windows {
		if info.Windows[i].Name == name {
			return &info.Windows[i]
		}
	}
	return nil
}

func TestScanEyecare(t *testing.T) {
	info := scanIfExists(t, `C:\projects\eyecare`)
	if info.Stack != "vanilla" {
		t.Errorf("stack = %q, want vanilla", info.Stack)
	}
	if info.WailsVersion != "v3.1.0" {
		t.Errorf("wails = %q", info.WailsVersion)
	}
	if len(info.Windows) != 1 {
		t.Fatalf("windows = %d, want 1", len(info.Windows))
	}
	w := info.Windows[0]
	if w.Title != "EyeCare" || w.Width != 460 || w.Height != 480 {
		t.Errorf("window = %+v", w)
	}
	if w.Offset == 0 || w.File == "" {
		t.Errorf("window source location missing: %+v", w)
	}
	if len(info.Services) == 0 {
		t.Errorf("no services found")
	}
}

func TestScanPogodaMultiWindow(t *testing.T) {
	info := scanIfExists(t, `C:\projects\pogoda-w`)
	if info.Stack != "vue" {
		t.Errorf("stack = %q, want vue", info.Stack)
	}
	if len(info.Windows) < 2 {
		t.Fatalf("windows = %d, want >=2: %+v", len(info.Windows), info.Windows)
	}
	main := findWindow(info, "main")
	settings := findWindow(info, "settings")
	if main == nil || settings == nil {
		t.Fatalf("expected windows main & settings, got %+v", info.Windows)
	}
	if settings.URL != "/#/settings" {
		t.Errorf("settings URL = %q", settings.URL)
	}
	if !settings.Frameless {
		t.Errorf("settings should be frameless")
	}
}

func TestScanWaterdeliveryGo(t *testing.T) {
	info := scanIfExists(t, `C:\projects\waterdelivery-go`)
	if info.Stack != "vue" {
		t.Errorf("stack = %q, want vue", info.Stack)
	}
	if !info.HasTailwind {
		t.Errorf("expected HasTailwind")
	}
	if info.PackageManager != "npm" && info.PackageManager != "pnpm" {
		t.Errorf("packageManager = %q", info.PackageManager)
	}
	foundAndroid := false
	for _, tg := range info.Targets {
		if tg.ID == "android" {
			foundAndroid = tg.Available
			if tg.MobileEntry == "" {
				t.Errorf("expected mobile entry, got empty")
			}
		}
	}
	if !foundAndroid {
		t.Errorf("android target not available: %+v", info.Targets)
	}
	if len(info.Bindings) == 0 {
		t.Errorf("expected bindings")
	}
}

func TestScanDoramaReact(t *testing.T) {
	info := scanIfExists(t, `C:\projects\dorama-w`)
	if info.Stack != "react" {
		t.Errorf("stack = %q, want react", info.Stack)
	}
}

func TestScanSuperreaderImperative(t *testing.T) {
	info := scanIfExists(t, `C:\projects\superreader`)
	if !info.HasImperativeDOM {
		t.Errorf("expected HasImperativeDOM for superreader")
	}
}

func TestScanDoramaScreens(t *testing.T) {
	info := scanIfExists(t, `C:\projects\dorama-w`)
	if info.RouterMode != "hash" {
		t.Errorf("routerMode = %q, want hash", info.RouterMode)
	}
	want := map[string]string{
		"/doramas":   "Дорамы",
		"/series":    "Сериалы",
		"/library":   "Библиотека",
		"/downloads": "Загрузки",
		"/settings":  "Настройки",
	}
	got := map[string]string{}
	for _, s := range info.Screens {
		got[s.Path] = s.Label
		t.Logf("screen: %s — %s", s.Path, s.Label)
	}
	for p, label := range want {
		if got[p] != label {
			t.Errorf("screen %s label = %q, want %q", p, got[p], label)
		}
	}
}

func TestScanPogodaScreens(t *testing.T) {
	info := scanIfExists(t, `C:\projects\pogoda-w`)
	for _, s := range info.Screens {
		t.Logf("pogoda screen: %s — %s", s.Path, s.Label)
	}
	found := false
	for _, s := range info.Screens {
		if s.Path == "/settings" {
			found = true
		}
	}
	if !found {
		t.Errorf("expected /settings screen in pogoda-w, got %+v", info.Screens)
	}
}
