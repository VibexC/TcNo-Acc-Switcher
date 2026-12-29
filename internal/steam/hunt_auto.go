// Modified by VibexC on 2026-12-29 for Hunt Integration.
package steam

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"TcNo-Acc-Switcher/internal/security"
	"TcNo-Acc-Switcher/internal/winutil"
)

var errNoHuntProfile = errors.New("Hunt profile not found. Start Hunt once, close it and try again.")

func huntClosed() error {
	running, err := winutil.ProcessImageRunning([]string{"hunt.exe", "huntgame.exe", "huntshowdown.exe"})
	if err != nil {
		return err
	}
	if running {
		return errors.New("Close Hunt: Showdown before switching Steam accounts or changing profiles")
	}
	return nil
}

type huntTransition struct {
	live          string
	before, after map[string][]byte
}

func sameHuntProfile(a, b map[string][]byte) bool {
	for _, name := range huntFiles {
		if !bytes.Equal(a[name], b[name]) {
			return false
		}
	}
	return true
}

// Read and validate before closing Steam. The empty target is a TcNo logout.
func prepareHuntSwitch(root, target string, st Settings) (*huntTransition, error) {
	live, err := huntLive()
	if errors.Is(err, errNoHuntProfile) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	users, err := ParseLoginUsers(LoginUsersPath(root))
	if err != nil && !os.IsNotExist(err) {
		return nil, err
	}
	from := ActiveSessionSteamID64(users)
	target = strings.TrimSpace(target)
	if from == target {
		return nil, nil
	}
	if err = huntClosed(); err != nil {
		return nil, err
	}
	var out, in string
	if st.HuntAutoBackup && from != "" {
		out, err = huntAccount(from)
		if err != nil {
			return nil, err
		}
	}
	if st.HuntAutoLoad && target != "" {
		in, err = huntAccount(target)
		if err != nil {
			return nil, err
		}
	}
	return planHuntSwitch(live, out, in)
}

func planHuntSwitch(live, out, in string) (*huntTransition, error) {
	if out == "" && in == "" {
		return nil, nil
	}
	if _, err := os.Stat(live); os.IsNotExist(err) {
		return nil, nil
	}
	current, err := huntRead(live)
	if err != nil {
		return nil, fmt.Errorf("Hunt live profile: %w", err)
	}
	if out != "" {
		list, err := huntList(out)
		if err != nil {
			return nil, err
		}
		var latest map[string][]byte
		if len(list) > 0 {
			latest, _ = huntRead(filepath.Join(out, list[0]))
		}
		if !sameHuntProfile(current, latest) {
			if err := huntSave(out, current, false); err != nil {
				return nil, fmt.Errorf("Hunt auto-backup failed: %w", err)
			}
		}
	}
	if in == "" {
		return nil, nil
	}
	list, err := huntList(in)
	if err != nil || len(list) == 0 {
		return nil, err
	}
	next, err := huntRead(filepath.Join(in, list[0]))
	if err != nil {
		return nil, fmt.Errorf("Hunt backup cannot be loaded: %w", err)
	}
	if sameHuntProfile(current, next) {
		return nil, nil
	}
	return &huntTransition{live, current, next}, nil
}

// Keep the outgoing profile in memory until the Steam selection is committed.
func (h *huntTransition) apply(selectAccount func() error) error {
	if h == nil {
		return selectAccount()
	}
	current, err := huntRead(h.live)
	if err != nil {
		return err
	}
	if !sameHuntProfile(current, h.before) {
		return errors.New("Hunt settings changed during the switch. Try again with Hunt closed")
	}
	if err = huntReplace(h.live, h.after, true); err != nil {
		return fmt.Errorf("Hunt auto-load failed: %w", err)
	}
	if err = selectAccount(); err != nil {
		if rollback := huntReplace(h.live, h.before, true); rollback != nil {
			return fmt.Errorf("Steam switch failed: %w. Hunt rollback also failed: %v", err, rollback)
		}
		return err
	}
	return nil
}

func (h *huntTransition) commit(root, target string, selectAccount func() error) error {
	if h == nil {
		return selectAccount()
	}
	if err := security.RequireUnlocked(); err != nil {
		return err
	}
	if err := huntClosed(); err != nil {
		return err
	}
	var partial error
	err := h.apply(func() error {
		e := selectAccount()
		// The Steam marker can have been written even if a later preference write failed.
		if e != nil {
			users, readErr := ParseLoginUsers(LoginUsersPath(root))
			if readErr == nil && ActiveSessionSteamID64(users) == strings.TrimSpace(target) {
				partial = e
				return nil
			}
		}
		return e
	})
	if err != nil {
		return err
	}
	return partial
}
