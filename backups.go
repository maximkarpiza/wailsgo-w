package main

import (
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

type BackupInfo struct {
	ID    string `json:"id"`
	Time  string `json:"time"`
	Files int    `json:"files"`
	Path  string `json:"path"`
}

type RestoreResult struct {
	OK       bool   `json:"ok"`
	Restored int    `json:"restored"`
	Message  string `json:"message"`
}

const backupKeep = 15

func (s *StudioService) backupRootLocked() string {
	cache, err := os.UserCacheDir()
	if err != nil {
		cache = os.TempDir()
	}
	newBase := filepath.Join(cache, "WailsGoStudio", "backups")
	oldBase := filepath.Join(cache, "WailsStudio", "backups")
	if _, err := os.Stat(newBase); err != nil {
		if _, errOld := os.Stat(oldBase); errOld == nil {
			_ = os.MkdirAll(filepath.Dir(newBase), 0o755)
			_ = os.Rename(oldBase, newBase)
		}
	}
	h := sha1.Sum([]byte(strings.ToLower(s.info.Path)))
	return filepath.Join(newBase, hex.EncodeToString(h[:6]))
}

func (s *StudioService) backupFilesLocked() []string {
	root := s.info.Path
	out := []string{}
	entries, _ := os.ReadDir(root)
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".go") && !strings.HasSuffix(e.Name(), "_test.go") {
			out = append(out, e.Name())
		}
	}
	fe := filepath.Join(root, "frontend")
	for _, rel := range []string{"index.html", "package.json", "vite.config.ts", "vite.config.js"} {
		if st, err := os.Stat(filepath.Join(fe, rel)); err == nil && !st.IsDir() {
			out = append(out, "frontend/"+rel)
		}
	}
	addWalk := func(dir string, exts map[string]bool) {
		_ = filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
			if err != nil {
				return nil
			}
			if d.IsDir() {
				if strings.EqualFold(d.Name(), "studio-vendor") {
					return filepath.SkipDir
				}
				return nil
			}
			ext := strings.ToLower(filepath.Ext(p))
			if !exts[ext] {
				return nil
			}
			if strings.HasSuffix(p, ".d.ts") {
				return nil
			}
			if st, err := os.Stat(p); err != nil || st.Size() > 2_000_000 {
				return nil
			}
			rel, err := filepath.Rel(root, p)
			if err == nil {
				out = append(out, filepath.ToSlash(rel))
			}
			return nil
		})
	}
	addWalk(filepath.Join(fe, "src"), map[string]bool{".vue": true, ".tsx": true, ".ts": true, ".jsx": true, ".js": true, ".css": true, ".html": true, ".json": true})
	addWalk(filepath.Join(fe, "public"), map[string]bool{".css": true, ".html": true})
	sort.Strings(out)
	return out
}

func hashBytes(b []byte) string {
	h := sha1.Sum(b)
	return hex.EncodeToString(h[:])
}

func (s *StudioService) takeBackupLocked(force bool) (*BackupInfo, error) {
	if s.info == nil {
		return nil, errors.New("проект не открыт")
	}
	files := s.backupFilesLocked()
	hashes := map[string]string{}
	for _, rel := range files {
		if b, err := os.ReadFile(filepath.Join(s.info.Path, filepath.FromSlash(rel))); err == nil {
			hashes[rel] = hashBytes(b)
		}
	}
	if !force && s.backupLast != nil && len(hashes) == len(s.backupLast) {
		same := true
		for k, v := range hashes {
			if s.backupLast[k] != v {
				same = false
				break
			}
		}
		if same {
			return nil, nil
		}
	}
	root := s.backupRootLocked()
	if err := os.MkdirAll(root, 0o755); err != nil {
		return nil, err
	}
	now := time.Now()
	base := now.Format("20060102-150405")
	id := base
	for i := 1; ; i++ {
		if _, err := os.Stat(filepath.Join(root, id)); err != nil {
			break
		}
		id = fmt.Sprintf("%s-%d", base, i)
	}
	dir := filepath.Join(root, id)
	for _, rel := range files {
		src := filepath.Join(s.info.Path, filepath.FromSlash(rel))
		dst := filepath.Join(dir, filepath.FromSlash(rel))
		if b, err := os.ReadFile(src); err == nil {
			if os.MkdirAll(filepath.Dir(dst), 0o755) == nil {
				_ = os.WriteFile(dst, b, 0o644)
			}
		}
	}
	bi := &BackupInfo{ID: id, Time: now.Format("2006-01-02 15:04:05"), Files: len(files), Path: dir}
	manifest := struct {
		ID    string   `json:"id"`
		Time  string   `json:"time"`
		Files []string `json:"files"`
	}{ID: id, Time: now.Format(time.RFC3339), Files: files}
	if raw, err := json.MarshalIndent(manifest, "", "  "); err == nil {
		_ = os.WriteFile(filepath.Join(dir, "manifest.json"), raw, 0o644)
	}
	s.backupLast = hashes
	s.pruneBackupsLocked(root)
	return bi, nil
}

func (s *StudioService) pruneBackupsLocked(root string) {
	entries, _ := os.ReadDir(root)
	names := []string{}
	for _, e := range entries {
		if e.IsDir() {
			names = append(names, e.Name())
		}
	}
	sort.Sort(sort.Reverse(sort.StringSlice(names)))
	for i, n := range names {
		if i >= backupKeep {
			_ = os.RemoveAll(filepath.Join(root, n))
		}
	}
}

func (s *StudioService) backupLoop(stop chan struct{}) {
	t := time.NewTicker(3 * time.Minute)
	defer t.Stop()
	for {
		select {
		case <-stop:
			return
		case <-t.C:
			s.mu.Lock()
			if s.info != nil {
				_, _ = s.takeBackupLocked(false)
			}
			s.mu.Unlock()
		}
	}
}

func (s *StudioService) stopBackupLoopLocked() {
	if s.backupStop != nil {
		close(s.backupStop)
		s.backupStop = nil
	}
}

func (s *StudioService) startBackupLoopLocked() {
	s.stopBackupLoopLocked()
	s.backupLast = nil
	_, _ = s.takeBackupLocked(true)
	stop := make(chan struct{})
	s.backupStop = stop
	go s.backupLoop(stop)
}

// ListBackups returns available snapshots of the current project, newest first.
func (s *StudioService) ListBackups() ([]BackupInfo, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.info == nil {
		return nil, errors.New("проект не открыт")
	}
	root := s.backupRootLocked()
	entries, err := os.ReadDir(root)
	if err != nil {
		return []BackupInfo{}, nil
	}
	out := []BackupInfo{}
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		dir := filepath.Join(root, e.Name())
		bi := BackupInfo{ID: e.Name(), Path: dir}
		if raw, err := os.ReadFile(filepath.Join(dir, "manifest.json")); err == nil {
			var m struct {
				Time  string   `json:"time"`
				Files []string `json:"files"`
			}
			if json.Unmarshal(raw, &m) == nil {
				if t, err := time.Parse(time.RFC3339, m.Time); err == nil {
					bi.Time = t.Local().Format("2006-01-02 15:04:05")
				} else {
					bi.Time = m.Time
				}
				bi.Files = len(m.Files)
			}
		}
		out = append(out, bi)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID > out[j].ID })
	return out, nil
}

// BackupNow creates a snapshot immediately.
func (s *StudioService) BackupNow() (*BackupInfo, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.info == nil {
		return nil, errors.New("проект не открыт")
	}
	return s.takeBackupLocked(true)
}

// RestoreBackup restores files from a snapshot (the change can be undone with Ctrl+Z).
func (s *StudioService) RestoreBackup(id string) (*RestoreResult, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.info == nil {
		return nil, errors.New("проект не открыт")
	}
	if id == "" || strings.ContainsAny(id, `/\`) || strings.Contains(id, "..") {
		return nil, errors.New("некорректный идентификатор бэкапа")
	}
	dir := filepath.Join(s.backupRootLocked(), id)
	raw, err := os.ReadFile(filepath.Join(dir, "manifest.json"))
	if err != nil {
		return nil, fmt.Errorf("бэкап не найден: %s", id)
	}
	var m struct {
		Files []string `json:"files"`
	}
	if err := json.Unmarshal(raw, &m); err != nil {
		return nil, err
	}
	restored := 0
	for _, rel := range m.Files {
		if strings.Contains(rel, "..") {
			continue
		}
		data, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(rel)))
		if err != nil {
			continue
		}
		dst := filepath.Join(s.info.Path, filepath.FromSlash(rel))
		before, _ := os.ReadFile(dst)
		if err := os.WriteFile(dst, data, 0o644); err != nil {
			continue
		}
		s.pushUndo(snapshot{path: dst, before: before, after: data})
		restored++
	}
	return &RestoreResult{OK: true, Restored: restored, Message: fmt.Sprintf("Восстановлено файлов: %d", restored)}, nil
}
