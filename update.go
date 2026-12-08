package main

import (
	"archive/zip"
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	goruntime "runtime"
	"strings"
	"sync"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"github.com/jaba0x/switchdesk/internal/appver"
)

const (
	releasesAPI   = "https://api.github.com/repos/jaba0x/SwitchDesk/releases/latest"
	releaseFiles  = "https://github.com/jaba0x/SwitchDesk/releases/download/"
	releasesPage  = "https://github.com/jaba0x/SwitchDesk/releases/latest"
	maxUpdateSize = 300 << 20
)

// UpdateInfo describes the newest release on GitHub, and how far SwitchDesk
// got with updating itself to it: the new version is downloaded and checked
// in the background, and only a restart is left to do.
type UpdateInfo struct {
	Current   string    `json:"current"`
	Latest    string    `json:"latest"`
	URL       string    `json:"url"`
	Published time.Time `json:"published"`
	Available bool      `json:"available"`
	CheckedAt time.Time `json:"checkedAt"`

	// State: "" (nothing to do), downloading, ready (restart to finish),
	// installing, error, or manual (this copy can't update itself; download
	// it from URL)
	State string `json:"state"`
	Done  int64  `json:"done"`
	Total int64  `json:"total"`
	Error string `json:"error,omitempty"`
	// Why the app can't replace itself, when State is manual.
	Manual string `json:"manual,omitempty"`

	asset, sums string // download URLs of this platform's zip and of SHA256SUMS.txt
	staged      string // the unpacked new app, ready to put in place
}

var (
	updMu   sync.Mutex
	updLast *UpdateInfo
	updBusy bool
)

func (a *App) setUpdate(u UpdateInfo) {
	updMu.Lock()
	updLast = &u
	updMu.Unlock()
	if a.ctx != nil {
		runtime.EventsEmit(a.ctx, "update-state", u)
	}
}

func updateSnapshot() *UpdateInfo {
	updMu.Lock()
	defer updMu.Unlock()
	if updLast == nil {
		return nil
	}
	u := *updLast
	return &u
}

// assetName is the release file for this computer.
func assetName() string {
	switch goruntime.GOOS {
	case "darwin":
		return "-macos-universal.zip"
	case "windows":
		return "-windows-x64.zip"
	}
	return ""
}

// CheckForUpdate asks GitHub for the latest release. When there is a newer
// one, the download starts in the background unless Settings say otherwise.
func (a *App) CheckForUpdate() (UpdateInfo, error) {
	info := UpdateInfo{Current: Version, CheckedAt: time.Now(), URL: releasesPage}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	req, _ := http.NewRequestWithContext(ctx, "GET", releasesAPI, nil)
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "SwitchDesk/"+Version)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return info, errors.New("couldn't reach GitHub")
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return info, errors.New("GitHub answered " + resp.Status)
	}
	var rel struct {
		Tag       string    `json:"tag_name"`
		URL       string    `json:"html_url"`
		Published time.Time `json:"published_at"`
		Draft     bool      `json:"draft"`
		Pre       bool      `json:"prerelease"`
		Assets    []struct {
			Name string `json:"name"`
			URL  string `json:"browser_download_url"`
			Size int64  `json:"size"`
		} `json:"assets"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&rel); err != nil {
		return info, err
	}
	info.Latest = strings.TrimPrefix(rel.Tag, "v")
	// only ever link to, and download from, this repository's releases
	if strings.HasPrefix(rel.URL, "https://github.com/jaba0x/SwitchDesk/releases/") {
		info.URL = rel.URL
	}
	info.Published = rel.Published
	info.Available = !rel.Draft && !rel.Pre && appver.Newer(info.Latest, Version)
	want := assetName()
	for _, as := range rel.Assets {
		if !strings.HasPrefix(as.URL, releaseFiles) {
			continue
		}
		switch {
		case want != "" && strings.HasSuffix(as.Name, want):
			info.asset, info.Total = as.URL, as.Size
		case as.Name == "SHA256SUMS.txt":
			info.sums = as.URL
		}
	}
	prev := updateSnapshot()
	switch {
	case !info.Available:
		info.State = ""
	case prev != nil && prev.Latest == info.Latest && (prev.State == "ready" || prev.State == "downloading" || prev.State == "installing"):
		return *prev, nil // already on it
	default:
		if why := a.cantUpdateInPlace(); why != "" || info.asset == "" || info.sums == "" {
			info.State, info.Manual = "manual", why
			if why == "" {
				info.Manual = "This release has no download SwitchDesk can check, so it's on the release page."
			}
		}
	}
	a.setUpdate(info)
	if info.Available && info.State == "" && !a.st.Settings().NoAutoUpdate {
		go a.downloadUpdate(info)
	}
	return info, nil
}

// LastUpdateCheck returns how the update stands, if it was checked.
func (a *App) LastUpdateCheck() *UpdateInfo { return updateSnapshot() }

// DownloadUpdate starts downloading the new version now (when automatic
// downloads are off, or after a failed try).
func (a *App) DownloadUpdate() error {
	u := updateSnapshot()
	if u == nil || !u.Available || u.asset == "" {
		return errors.New("there's no update to download")
	}
	go a.downloadUpdate(*u)
	return nil
}

func (a *App) downloadUpdate(u UpdateInfo) {
	updMu.Lock()
	if updBusy {
		updMu.Unlock()
		return
	}
	updBusy = true
	updMu.Unlock()
	defer func() { updMu.Lock(); updBusy = false; updMu.Unlock() }()

	u.State, u.Done, u.Error = "downloading", 0, ""
	a.setUpdate(u)
	staged, err := a.fetchAndUnpack(&u)
	if err != nil {
		u.State, u.Error = "error", err.Error()
		a.setUpdate(u)
		return
	}
	u.State, u.staged, u.Done = "ready", staged, u.Total
	a.setUpdate(u)
}

func updateDir(ver string) (string, error) {
	base, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, "SwitchDesk", "update", ver), nil
}

// fetchAndUnpack downloads the zip, checks it against the release's
// SHA256SUMS.txt and unpacks it next to the others.
func (a *App) fetchAndUnpack(u *UpdateInfo) (string, error) {
	dir, err := updateDir(u.Latest)
	if err != nil {
		return "", err
	}
	os.RemoveAll(dir)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	sums, err := httpGet(u.sums, 1<<20)
	if err != nil {
		return "", fmt.Errorf("couldn't get the checksums: %w", err)
	}
	name := u.asset[strings.LastIndex(u.asset, "/")+1:]
	want := ""
	sc := bufio.NewScanner(strings.NewReader(string(sums)))
	for sc.Scan() {
		if f := strings.Fields(sc.Text()); len(f) == 2 && strings.TrimPrefix(f[1], "*") == name {
			want = strings.ToLower(f[0])
		}
	}
	if len(want) != 64 {
		return "", errors.New("the release doesn't list a checksum for " + name)
	}

	zipPath := filepath.Join(dir, name)
	f, err := os.Create(zipPath)
	if err != nil {
		return "", err
	}
	req, _ := http.NewRequest("GET", u.asset, nil)
	req.Header.Set("User-Agent", "SwitchDesk/"+Version)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		f.Close()
		return "", errors.New("couldn't reach GitHub")
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		f.Close()
		return "", errors.New("GitHub answered " + resp.Status)
	}
	if resp.ContentLength > 0 {
		u.Total = resp.ContentLength
	}
	h := sha256.New()
	buf := make([]byte, 256<<10)
	last := time.Time{}
	for {
		n, rerr := resp.Body.Read(buf)
		if n > 0 {
			f.Write(buf[:n])
			h.Write(buf[:n])
			u.Done += int64(n)
			if u.Done > maxUpdateSize {
				f.Close()
				return "", errors.New("the download is far bigger than SwitchDesk")
			}
			if time.Since(last) > 300*time.Millisecond {
				last = time.Now()
				a.setUpdate(*u)
			}
		}
		if rerr == io.EOF {
			break
		}
		if rerr != nil {
			f.Close()
			return "", errors.New("the download broke off; it will be tried again")
		}
	}
	if err := f.Close(); err != nil {
		return "", err
	}
	if got := hex.EncodeToString(h.Sum(nil)); got != want {
		os.Remove(zipPath)
		return "", errors.New("the download doesn't match the release's checksum, so it wasn't used")
	}
	out := filepath.Join(dir, "new")
	if err := unzip(zipPath, out); err != nil {
		return "", fmt.Errorf("couldn't unpack the update: %w", err)
	}
	os.Remove(zipPath)
	staged := filepath.Join(out, "SwitchDesk.app")
	if goruntime.GOOS == "windows" {
		staged = filepath.Join(out, "SwitchDesk.exe")
	}
	if _, err := os.Stat(staged); err != nil {
		return "", errors.New("the update doesn't contain SwitchDesk")
	}
	return staged, nil
}

func httpGet(url string, limit int64) ([]byte, error) {
	req, _ := http.NewRequest("GET", url, nil)
	req.Header.Set("User-Agent", "SwitchDesk/"+Version)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return nil, errors.New(resp.Status)
	}
	return io.ReadAll(io.LimitReader(resp.Body, limit))
}

// unzip unpacks src into dst, keeping file modes and symlinks, and refusing
// any path that would land outside dst.
func resolvedWithin(root, candidate string) (bool, error) {
	candidate, err := filepath.Abs(candidate)
	if err != nil {
		return false, err
	}

	var missing []string
	for current := candidate; ; {
		resolved, err := filepath.EvalSymlinks(current)
		if err == nil {
			for i := len(missing) - 1; i >= 0; i-- {
				resolved = filepath.Join(resolved, missing[i])
			}
			rel, err := filepath.Rel(root, resolved)
			if err != nil {
				return false, err
			}
			return rel != ".." && !strings.HasPrefix(rel, ".."+string(os.PathSeparator)) && !filepath.IsAbs(rel), nil
		}
		if !os.IsNotExist(err) {
			return false, err
		}
		parent := filepath.Dir(current)
		if parent == current {
			return false, err
		}
		missing = append(missing, filepath.Base(current))
		current = parent
	}
}

func resolvedLinkTarget(root, linkDir, target string) (bool, error) {
	if err := os.MkdirAll(linkDir, 0o755); err != nil {
		return false, err
	}
	current, err := filepath.EvalSymlinks(linkDir)
	if err != nil {
		return false, err
	}

	for _, component := range strings.FieldsFunc(filepath.FromSlash(target), func(r rune) bool {
		return r == rune(os.PathSeparator)
	}) {
		switch component {
		case "", ".":
			continue
		case "..":
			current = filepath.Dir(current)
		default:
			current = filepath.Join(current, component)
			info, err := os.Lstat(current)
			if err == nil && info.Mode()&os.ModeSymlink != 0 {
				current, err = filepath.EvalSymlinks(current)
				if err != nil {
					return false, err
				}
			} else if err != nil && !os.IsNotExist(err) {
				return false, err
			}
		}

		inside, err := resolvedWithin(root, current)
		if err != nil {
			return false, err
		}
		if !inside {
			return false, nil
		}
	}
	return resolvedWithin(root, current)
}

func unzip(src, dst string) error {
	r, err := zip.OpenReader(src)
	if err != nil {
		return err
	}
	defer r.Close()
	root, _ := filepath.Abs(dst)
	if err := os.MkdirAll(root, 0o755); err != nil {
		return err
	}
	rootReal, err := filepath.EvalSymlinks(root)
	if err != nil {
		return err
	}
	for _, zf := range r.File {
		name := filepath.FromSlash(zf.Name)
		if !filepath.IsLocal(name) {
			return fmt.Errorf("unsafe path %q", zf.Name)
		}
		p := filepath.Join(root, name)
		rel, err := filepath.Rel(root, p)
		if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(os.PathSeparator)) || filepath.IsAbs(rel) {
			return fmt.Errorf("unsafe path %q", zf.Name)
		}
		inside, err := resolvedWithin(rootReal, p)
		if err != nil {
			return fmt.Errorf("unsafe path %q: %w", zf.Name, err)
		}
		if !inside {
			return fmt.Errorf("unsafe path %q", zf.Name)
		}
		mode := zf.Mode()
		switch {
		case mode.IsDir():
			if err := os.MkdirAll(p, 0o755); err != nil {
				return err
			}
			continue
		case mode&os.ModeSymlink != 0:
			rc, err := zf.Open()
			if err != nil {
				return err
			}
			target, _ := io.ReadAll(io.LimitReader(rc, 4096))
			rc.Close()
			t := string(target)
			linkTarget := filepath.FromSlash(t)
			if !filepath.IsLocal(linkTarget) {
				return fmt.Errorf("unsafe link %q", zf.Name)
			}
			inside, err := resolvedLinkTarget(rootReal, filepath.Dir(p), t)
			if err != nil {
				return fmt.Errorf("unsafe link %q: %w", zf.Name, err)
			}
			if !inside {
				return fmt.Errorf("unsafe link %q", zf.Name)
			}
			os.MkdirAll(filepath.Dir(p), 0o755)
			if err := os.Symlink(t, p); err != nil {
				return err
			}
			continue
		}
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			return err
		}
		rc, err := zf.Open()
		if err != nil {
			return err
		}
		perm := mode.Perm()
		if perm == 0 {
			perm = 0o644
		}
		out, err := os.OpenFile(p, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, perm|0o200)
		if err != nil {
			rc.Close()
			return err
		}
		_, err = io.Copy(out, io.LimitReader(rc, maxUpdateSize))
		rc.Close()
		if cerr := out.Close(); err == nil {
			err = cerr
		}
		if err != nil {
			return err
		}
	}
	return nil
}

// InstallUpdate puts the downloaded version in place of this one and
// restarts SwitchDesk. Settings, switches and saved configs are kept: they
// live in the data folder, not in the app.
func (a *App) InstallUpdate() error {
	u := updateSnapshot()
	if u == nil || u.State != "ready" || u.staged == "" {
		return errors.New("the update isn't downloaded yet")
	}
	u.State = "installing"
	a.setUpdate(*u)
	if err := replaceSelf(u.staged); err != nil {
		u.State, u.Error = "error", err.Error()
		a.setUpdate(*u)
		return err
	}
	go func() {
		time.Sleep(300 * time.Millisecond)
		runtime.Quit(a.ctx)
	}()
	return nil
}

// selfPath is the running app: the .app bundle on macOS, the .exe on Windows.
func selfPath() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	if p, err := filepath.EvalSymlinks(exe); err == nil {
		exe = p
	}
	if goruntime.GOOS == "darwin" {
		i := strings.Index(exe, ".app/Contents/MacOS/")
		if i < 0 {
			return "", errors.New("SwitchDesk isn't running from an app bundle")
		}
		return exe[:i+len(".app")], nil
	}
	return exe, nil
}

// cantUpdateInPlace says why this copy can't replace itself, or "".
func (a *App) cantUpdateInPlace() string {
	if assetName() == "" {
		return "Updating from inside the app works on macOS and Windows."
	}
	self, err := selfPath()
	if err != nil {
		return "Updating from inside the app works for the released app only."
	}
	if strings.Contains(self, "/AppTranslocation/") {
		return "macOS runs this copy from a temporary place. Move SwitchDesk to Applications, then it can update itself."
	}
	probe, err := os.CreateTemp(filepath.Dir(self), ".switchdesk-update-*")
	if err != nil {
		return "SwitchDesk can't write to the folder it's in (" + filepath.Dir(self) + "), so it can't replace itself."
	}
	probe.Close()
	os.Remove(probe.Name())
	return ""
}

// replaceSelf swaps the running app for the new one and starts the new one
// once this process has quit. The old copy is moved aside, not deleted, and
// put back if anything goes wrong; the next start removes it.
func replaceSelf(staged string) error {
	self, err := selfPath()
	if err != nil {
		return err
	}
	old := self + ".old"
	os.RemoveAll(old)
	next := self + ".new"
	os.RemoveAll(next)
	if err := copyTree(staged, next); err != nil {
		os.RemoveAll(next)
		return fmt.Errorf("couldn't copy the new version: %w", err)
	}
	if err := os.Rename(self, old); err != nil {
		os.RemoveAll(next)
		return fmt.Errorf("couldn't move the old version aside: %w", err)
	}
	if err := os.Rename(next, self); err != nil {
		os.Rename(old, self)
		os.RemoveAll(next)
		return fmt.Errorf("couldn't put the new version in place: %w", err)
	}
	if err := relaunchAfterExit(self); err != nil {
		// the new version is in place; it starts the next time anyway
		return fmt.Errorf("updated, but couldn't restart SwitchDesk: open it again (%v)", err)
	}
	return nil
}

// cleanupOldVersion removes what the last update moved aside.
func cleanupOldVersion() {
	self, err := selfPath()
	if err != nil {
		return
	}
	time.Sleep(10 * time.Second)
	for _, p := range []string{self + ".old", self + ".new"} {
		os.RemoveAll(p)
	}
	if base, err := os.UserCacheDir(); err == nil {
		os.RemoveAll(filepath.Join(base, "SwitchDesk", "update"))
	}
}

func copyTree(src, dst string) error {
	return filepath.Walk(src, func(p string, fi os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(src, p)
		t := filepath.Join(dst, rel)
		switch {
		case fi.Mode()&os.ModeSymlink != 0:
			l, err := os.Readlink(p)
			if err != nil {
				return err
			}
			return os.Symlink(l, t)
		case fi.IsDir():
			return os.MkdirAll(t, fi.Mode().Perm()|0o700)
		}
		in, err := os.Open(p)
		if err != nil {
			return err
		}
		defer in.Close()
		out, err := os.OpenFile(t, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, fi.Mode().Perm()|0o200)
		if err != nil {
			return err
		}
		if _, err := io.Copy(out, in); err != nil {
			out.Close()
			return err
		}
		return out.Close()
	})
}

func (a *App) updateLoop() {
	go cleanupOldVersion()
	time.Sleep(5 * time.Second)
	for {
		// only when the user hasn't turned it off in Settings
		if !a.st.Settings().NoUpdateCheck {
			a.CheckForUpdate()
		}
		// a failed download is tried again sooner than the next check
		if u := updateSnapshot(); u != nil && u.State == "error" {
			time.Sleep(30 * time.Minute)
			continue
		}
		time.Sleep(6 * time.Hour)
	}
}
