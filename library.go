package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

type LibraryInstallResult struct {
	Library string `json:"library"`
	OK      bool   `json:"ok"`
	Message string `json:"message"`
	Added   bool   `json:"added"`
}

func findVendorDir() (string, error) {
	if env := os.Getenv("WAILS_STUDIO_VENDOR"); env != "" {
		if st, err := os.Stat(filepath.Join(env, "node_modules")); err == nil && st.IsDir() {
			return env, nil
		}
	}
	hasMods := func(dir string) bool {
		st, err := os.Stat(filepath.Join(dir, "node_modules"))
		return err == nil && st.IsDir()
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
			cand := filepath.Join(dir, "vendor-assets")
			if hasMods(cand) {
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
	return "", errors.New("не найдена папка vendor-assets рядом с редактором")
}

func copyFile(src, dst string) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()
	_, err = io.Copy(out, in)
	return err
}

func copyDirFiltered(src, dst string, skipExt map[string]bool) error {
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
		target := filepath.Join(dst, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		if skipExt[strings.ToLower(filepath.Ext(p))] {
			return nil
		}
		return copyFile(p, target)
	})
}

// EnsureLibrary installs a component library into the project (public/studio-vendor + index.html links).
func (s *StudioService) EnsureLibrary(library string) (*LibraryInstallResult, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.ensureProject(); err != nil {
		return nil, err
	}
	frontend := s.frontendAbs()
	publicDir := filepath.Join(frontend, "public")
	indexPath := filepath.Join(frontend, "index.html")

	switch library {
	case "primitive":
		return &LibraryInstallResult{Library: library, OK: true, Message: "Примитивы не требуют подключения"}, nil
	case "daisyui":
		has := false
		if data, err := os.ReadFile(filepath.Join(frontend, "package.json")); err == nil {
			has = strings.Contains(string(data), "\"daisyui\"")
		}
		if has {
			return &LibraryInstallResult{Library: library, OK: true, Message: "daisyUI уже подключён в проекте"}, nil
		}
		return &LibraryInstallResult{Library: library, OK: true, Message: "daisyUI не установлен в проекте: выполните npm i -D daisyui и добавьте @plugin \"daisyui\"; в CSS (Tailwind v4)"}, nil
	case "bootstrap":
		vendor, err := findVendorDir()
		if err != nil {
			return nil, err
		}
		base := filepath.Join(vendor, "node_modules", "bootstrap", "dist")
		dst := filepath.Join(publicDir, "studio-vendor", "bootstrap")
		if err := copyFile(filepath.Join(base, "css", "bootstrap.min.css"), filepath.Join(dst, "bootstrap.min.css")); err != nil {
			return nil, fmt.Errorf("не удалось скопировать Bootstrap CSS: %w", err)
		}
		if err := copyFile(filepath.Join(base, "js", "bootstrap.bundle.min.js"), filepath.Join(dst, "bootstrap.bundle.min.js")); err != nil {
			return nil, fmt.Errorf("не удалось скопировать Bootstrap JS: %w", err)
		}
		added, err := s.linkIndexAssetsLocked(indexPath,
			`<link rel="stylesheet" href="/studio-vendor/bootstrap/bootstrap.min.css" />`,
			`<script src="/studio-vendor/bootstrap/bootstrap.bundle.min.js"></script>`)
		if err != nil {
			return nil, err
		}
		msg := "Bootstrap 5.3 подключён"
		if !added {
			msg = "Bootstrap 5.3 уже подключён"
		}
		return &LibraryInstallResult{Library: library, OK: true, Message: msg, Added: added}, nil
	case "webawesome":
		vendor, err := findVendorDir()
		if err != nil {
			return nil, err
		}
		base := filepath.Join(vendor, "node_modules", "@awesome.me", "webawesome", "dist")
		dst := filepath.Join(publicDir, "studio-vendor", "webawesome")
		if err := copyDirFiltered(base, dst, map[string]bool{".map": true}); err != nil {
			return nil, fmt.Errorf("не удалось скопировать Web Awesome: %w", err)
		}
		added, err := s.linkIndexAssetsLocked(indexPath,
			`<link rel="stylesheet" href="/studio-vendor/webawesome/styles/webawesome.css" />`,
			`<script type="module" src="/studio-vendor/webawesome/webawesome.loader.js"></script>`)
		if err != nil {
			return nil, err
		}
		msg := "Web Awesome Core подключён"
		if !added {
			msg = "Web Awesome Core уже подключён"
		}
		return &LibraryInstallResult{Library: library, OK: true, Message: msg, Added: added}, nil
	}
	return nil, fmt.Errorf("неизвестная библиотека: %s", library)
}

func (s *StudioService) linkIndexAssetsLocked(indexPath, linkTag, scriptTag string) (bool, error) {
	data, err := os.ReadFile(indexPath)
	if err != nil {
		return false, fmt.Errorf("не удалось прочитать index.html: %w", err)
	}
	before := append([]byte(nil), data...)
	html := string(data)
	added := false
	if !strings.Contains(html, linkTag) {
		lower := strings.ToLower(html)
		headEnd := strings.Index(lower, "</head>")
		if headEnd >= 0 {
			html = html[:headEnd] + "    " + linkTag + "\n  " + html[headEnd:]
		} else {
			html = linkTag + "\n" + html
		}
		added = true
	}
	if !strings.Contains(html, scriptTag) {
		lower := strings.ToLower(html)
		bodyEnd := strings.LastIndex(lower, "</body>")
		if bodyEnd >= 0 {
			html = html[:bodyEnd] + "    " + scriptTag + "\n  " + html[bodyEnd:]
		} else {
			html = html + "\n" + scriptTag + "\n"
		}
		added = true
	}
	if added {
		if err := os.WriteFile(indexPath, []byte(html), 0o644); err != nil {
			return false, err
		}
		s.pushUndo(snapshot{path: indexPath, before: before, after: []byte(html)})
	}
	return added, nil
}
