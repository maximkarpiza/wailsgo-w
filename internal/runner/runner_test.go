package runner

import (
	"context"
	"os"
	"testing"
)

func TestDetectAndroidMeta(t *testing.T) {
	root := t.TempDir()
	_ = os.MkdirAll(root+"/build/android/app", 0o755)
	_ = os.WriteFile(root+"/Taskfile.yml", []byte("vars:\n  APP_NAME: \"MyApp\"\n"), 0o644)
	_ = os.WriteFile(root+"/build/android/Taskfile.yml", []byte("vars:\n  APP_ID: '{{.APP_ID | default \"com.example.myapp\"}}'\n"), 0o644)
	_ = os.WriteFile(root+"/build/android/app/build.gradle", []byte("android {\n  namespace 'com.example.myapp'\n  defaultConfig {\n    applicationId \"com.example.myapp\"\n  }\n}\n"), 0o644)
	name, id := DetectAndroidMeta(root, "fallback")
	if name != "MyApp" {
		t.Errorf("appName = %q, want MyApp", name)
	}
	if id != "com.example.myapp" {
		t.Errorf("appID = %q, want com.example.myapp", id)
	}
}

func TestDetectAndroidMetaRealProject(t *testing.T) {
	root := `C:\projects\waterdelivery-go`
	if _, err := os.Stat(root); err != nil {
		t.Skip("waterdelivery-go недоступен")
	}
	name, id := DetectAndroidMeta(root, "fallback")
	t.Logf("waterdelivery-go: appName=%q appID=%q", name, id)
	if name == "fallback" || name == "" {
		t.Errorf("expected real APP_NAME, got %q", name)
	}
	if id == "" {
		t.Errorf("expected non-empty appID")
	}
}

func TestAndroidEnvironment(t *testing.T) {
	r := New()
	devices, err := r.ListAndroidDevices()
	if err != nil {
		t.Skipf("adb недоступен: %v", err)
	}
	t.Logf("devices: %+v", devices)
	avds, err := r.ListAVDs()
	if err != nil {
		t.Logf("avds error: %v", err)
	} else {
		t.Logf("avds: %v", avds)
	}
}

// STUDIO_ANDROID_BUILD_TEST=1 go test ./internal/runner -run TestAndroidBuild -v -timeout 600s
func TestAndroidBuild(t *testing.T) {
	if os.Getenv("STUDIO_ANDROID_BUILD_TEST") == "" {
		t.Skip("set STUDIO_ANDROID_BUILD_TEST=1 to run Android build test")
	}
	root := `C:\projects\waterdelivery-go`
	if _, err := os.Stat(root); err != nil {
		t.Skip("waterdelivery-go недоступен")
	}
	r := New()
	apk, err := r.buildAndroidAPK(context.Background(), root, func(line string) { t.Log(line) }, "amd64")
	if err != nil {
		t.Fatalf("buildAndroidAPK: %v", err)
	}
	st, err := os.Stat(apk)
	if err != nil || st.Size() == 0 {
		t.Fatalf("APK not found or empty: %s (%v)", apk, err)
	}
	t.Logf("APK built: %s (%d bytes)", apk, st.Size())
}
