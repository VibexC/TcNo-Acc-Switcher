// Modified by VibexC on 2026-12-29 for Hunt Integration.
package steam

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	"TcNo-Acc-Switcher/internal/paths"
	"TcNo-Acc-Switcher/internal/platform"
	"TcNo-Acc-Switcher/internal/security"
	"TcNo-Acc-Switcher/internal/winutil"
	"github.com/wailsapp/wails/v3/pkg/application"
)

var huntMu sync.Mutex
var huntStamp = regexp.MustCompile(`^default_[0-9]{8}_[0-9]{6}_[0-9]{9}$`)
var huntInstallRE = regexp.MustCompile(`(?i)"installdir"\s+"([^"]+)"`)
var huntFiles = []string{"actionmaps.xml", "attributes.xml", "profile.xml"}

func huntLive() (string, error) {
	roots := steamRootCandidatesFn()
	for _, env := range []string{"ProgramFiles(x86)", "ProgramFiles"} {
		if base := os.Getenv(env); base != "" {
			roots = append(roots, filepath.Join(base, "Steam"))
		}
	}
	return huntFindProfile(roots)
}

func huntFindProfile(roots []string) (string, error) {
	for _, root := range roots {
		for _, apps := range steamAppsDirs(root) {
			name := "Hunt Showdown 1896"
			if data, err := os.ReadFile(filepath.Join(apps, "appmanifest_594650.acf")); err == nil {
				if m := huntInstallRE.FindSubmatch(data); len(m) == 2 && filepath.IsLocal(string(m[1])) && filepath.Base(string(m[1])) == string(m[1]) {
					name = string(m[1])
				}
			}
			p := filepath.Join(apps, "common", name, "USER", "Profiles", "default")
			if st, err := os.Stat(filepath.Dir(p)); err == nil && st.IsDir() {
				return p, nil
			}
		}
	}
	return "", errNoHuntProfile
}

func huntAccount(id string) (string, error) {
	if err := security.RequireUnlocked(); err != nil {
		return "", err
	}
	f, err := FormatsFromID64(id)
	if err != nil {
		return "", err
	}
	root, err := paths.DataRoot()
	if err != nil {
		return "", err
	}
	return filepath.Join(root, "Backups", "Steam", f.ID32, "594650", "HuntProfiles"), nil
}

func huntList(root string) ([]string, error) {
	names := []string{}
	entries, err := os.ReadDir(root)
	if os.IsNotExist(err) {
		return names, nil
	}
	if err != nil {
		return nil, err
	}
	for _, e := range entries {
		if e.IsDir() && huntStamp.MatchString(e.Name()) {
			names = append(names, e.Name())
		}
	}
	sort.Sort(sort.Reverse(sort.StringSlice(names)))
	return names, nil
}

func (s *SteamService) ListHuntProfiles(id string) ([]string, error) {
	root, err := huntAccount(id)
	if err != nil {
		return nil, err
	}
	return huntList(root)
}

func huntRead(dir string) (map[string][]byte, error) {
	st, err := os.Lstat(dir)
	if err != nil {
		return nil, err
	}
	if !st.IsDir() || st.Mode()&os.ModeSymlink != 0 {
		return nil, errors.New("Choose a regular Hunt profile folder")
	}
	files := map[string][]byte{}
	for _, name := range huntFiles {
		p := filepath.Join(dir, name)
		info, err := os.Lstat(p)
		if err != nil {
			return nil, fmt.Errorf("Choose a complete Hunt profile folder containing %s", name)
		}
		if !info.Mode().IsRegular() || info.Size() == 0 || info.Size() > 32<<20 {
			return nil, fmt.Errorf("Invalid profile file %s", name)
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return nil, err
		}
		dec := xml.NewDecoder(bytes.NewReader(data))
		roots, depth := 0, 0
		for {
			tok, err := dec.Token()
			if err == io.EOF {
				break
			}
			if err != nil {
				return nil, fmt.Errorf("Cannot read %s as XML", name)
			}
			switch tok.(type) {
			case xml.StartElement:
				if depth == 0 {
					roots++
				}
				depth++
			case xml.EndElement:
				depth--
			}
		}
		if roots != 1 {
			return nil, fmt.Errorf("Invalid XML in %s", name)
		}
		files[name] = data
	}
	return files, nil
}

// Stage on the destination volume. Keep the prior directory until the new one is in place.
func huntReplace(dst string, files map[string][]byte, keepOthers bool) error {
	parent := filepath.Dir(dst)
	if err := os.MkdirAll(parent, 0700); err != nil {
		return err
	}
	tmp, err := os.MkdirTemp(parent, ".hunt-stage-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	next := filepath.Join(tmp, "next")
	if err = os.Mkdir(next, 0700); err != nil {
		return err
	}
	st, err := os.Lstat(dst)
	exists := err == nil
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	if exists {
		if !st.IsDir() || st.Mode()&os.ModeSymlink != 0 {
			return errors.New("Unsafe Hunt destination")
		}
		entries, err := os.ReadDir(dst)
		if err != nil {
			return err
		}
		for _, e := range entries {
			if !e.Type().IsRegular() {
				return errors.New("Unexpected directory or link in Hunt profile. No changes made.")
			}
			if _, known := files[strings.ToLower(e.Name())]; known {
				continue
			}
			if !keepOthers {
				return errors.New("Backup contains extra files. Create a new backup instead.")
			}
			extra, readErr := os.ReadFile(filepath.Join(dst, e.Name()))
			if readErr != nil {
				return readErr
			}
			if err = os.WriteFile(filepath.Join(next, e.Name()), extra, 0600); err != nil {
				return err
			}
		}
	}
	for _, n := range huntFiles {
		if err = os.WriteFile(filepath.Join(next, n), files[n], 0600); err != nil {
			return err
		}
	}
	check, err := huntRead(next)
	if err != nil {
		return err
	}
	for _, n := range huntFiles {
		if !bytes.Equal(check[n], files[n]) {
			return errors.New("Hunt profile verification failed")
		}
	}
	old := tmp + "-previous"
	if exists {
		if err = os.Rename(dst, old); err != nil {
			return err
		}
	}
	if err = os.Rename(next, dst); err != nil {
		if exists {
			if rollback := os.Rename(old, dst); rollback != nil {
				return fmt.Errorf("Restore failed. Previous data remains at %s: %w", old, rollback)
			}
		}
		return err
	}
	if exists {
		if err = os.RemoveAll(old); err != nil {
			return fmt.Errorf("Profile saved. Could not clear temporary folder: %w", err)
		}
	}
	return nil
}

func huntSave(root string, files map[string][]byte, override bool) error {
	names, err := huntList(root)
	if err != nil {
		return err
	}
	if override {
		if len(names) == 0 {
			return errors.New("No backup to override. Use Backup userdata first.")
		}
		return huntReplace(filepath.Join(root, names[0]), files, false)
	}
	key := time.Now().UTC().Format("default_20060102_150405.000000000")
	key = strings.ReplaceAll(key, ".", "_")
	if len(names) > 0 && key <= names[0] {
		return errors.New("Check the system clock before saving a backup")
	}
	if err = huntReplace(filepath.Join(root, key), files, false); err != nil {
		return err
	}
	if len(names) >= 5 {
		for _, n := range names[4:] {
			dir := filepath.Join(root, n)
			contents, err := os.ReadDir(dir)
			if err != nil {
				return err
			}
			if len(contents) != 3 {
				return errors.New("Backup saved. Older folder contains extra files and was retained.")
			}
			if _, err = huntRead(dir); err != nil {
				return fmt.Errorf("Backup saved. Could not rotate older profile: %w", err)
			}
			if err = os.RemoveAll(dir); err != nil {
				return err
			}
		}
	}
	return nil
}

func (s *SteamService) HuntProfileAction(id, action, key string) (bool, error) {
	root, err := huntAccount(id)
	if err != nil {
		return false, err
	}
	if action == "folder" {
		if err = os.MkdirAll(root, 0700); err != nil {
			return false, err
		}
		return true, platform.OpenPathInFileManager(root)
	}
	if action == "live" {
		live, err := huntLive()
		if err != nil {
			return false, err
		}
		return true, platform.OpenPathInFileManager(live)
	}
	if !huntMu.TryLock() {
		return false, errors.New("Another Hunt profile operation is in progress")
	}
	defer huntMu.Unlock()
	var src string
	if action == "import" {
		app := application.Get()
		if app == nil {
			return false, errors.New("Folder picker unavailable")
		}
		src, err = app.Dialog.OpenFile().SetTitle("Select a Hunt backup folder containing the three profile XML files").CanChooseDirectories(true).CanChooseFiles(false).PromptForSingleSelection()
		if err != nil {
			return false, err
		}
		if src == "" {
			return false, nil
		}
	}
	if err = security.RequireUnlocked(); err != nil {
		return false, err
	}
	running, err := winutil.ProcessImageRunning([]string{"hunt.exe", "huntgame.exe", "huntshowdown.exe"})
	if err != nil {
		return false, err
	}
	if running {
		return false, errors.New("Close Hunt: Showdown before changing profiles")
	}
	if action == "import" {
		files, err := huntRead(src)
		if err != nil {
			return false, err
		}
		return true, huntSave(root, files, false)
	}
	live, err := huntLive()
	if err != nil {
		return false, err
	}
	switch action {
	case "load":
		if !huntStamp.MatchString(key) {
			return false, errors.New("Select a valid Hunt backup")
		}
		files, err := huntRead(filepath.Join(root, key))
		if err != nil {
			return false, err
		}
		return true, huntReplace(live, files, true)
	case "backup", "override":
		files, err := huntRead(live)
		if err != nil {
			return false, err
		}
		return true, huntSave(root, files, action == "override")
	}
	return false, errors.New("Unknown Hunt action")
}
