// Modified by VibexC on 2026-12-29 for Hunt Integration.
package steam

import (
	"encoding/json"
	"errors"
	"path/filepath"
	"testing"
)

func TestHuntProfilesAutoSwitch(t *testing.T) {
	base := t.TempDir()
	a, b, live := filepath.Join(base, "a"), filepath.Join(base, "b"), filepath.Join(base, "live")
	save := func(path string, n int) {
		t.Helper()
		if err := huntSave(path, sampleHuntProfile(n), false); err != nil {
			t.Fatal(err)
		}
	}
	check := func(path string, n int) {
		t.Helper()
		f, err := huntRead(path)
		if err != nil || !sameHuntProfile(f, sampleHuntProfile(n)) {
			t.Fatal("wrong settings", n, err)
		}
	}
	if err := huntReplace(live, sampleHuntProfile(1), true); err != nil {
		t.Fatal(err)
	}
	save(b, 2)
	save(b, 3)
	ok := func() error { return nil }
	swap := func(from, to string, cb func() error) error {
		p, err := planHuntSwitch(live, from, to)
		if err != nil {
			return err
		}
		return p.apply(cb)
	}
	if err := swap(a, b, ok); err != nil {
		t.Fatal(err)
	}
	check(live, 3)
	list, err := huntList(a)
	if err != nil || len(list) != 1 {
		t.Fatal(list, err)
	}
	check(filepath.Join(a, list[0]), 1)
	if err := swap(b, a, func() error { return errors.New("failed switch") }); err == nil {
		t.Fatal("expected failure")
	}
	check(live, 3)
	if err := swap(b, a, ok); err != nil {
		t.Fatal(err)
	}
	check(live, 1)
	l, _ := huntList(b)
	if len(l) != 2 {
		t.Fatal("duplicate snapshot")
	}
	if err := huntReplace(live, sampleHuntProfile(4), true); err != nil {
		t.Fatal(err)
	}
	if err := swap(a, "", ok); err != nil {
		t.Fatal(err)
	}
	list, _ = huntList(a)
	if len(list) != 2 {
		t.Fatal("logout backup missing")
	}
	check(filepath.Join(a, list[0]), 4)
	if err := swap("", filepath.Join(base, "missing"), ok); err != nil {
		t.Fatal(err)
	}
	check(live, 4)
	if err := swap("", b, ok); err != nil {
		t.Fatal(err)
	}
	check(live, 3)
}
func TestHuntProfilesSettings(t *testing.T) {
	s := defaultSettings()
	if err := json.Unmarshal([]byte(`{}`), &s); err != nil || !s.HuntAutoLoad || !s.HuntAutoBackup {
		t.Fatal("upgrade defaults", err)
	}
	if err := json.Unmarshal([]byte(`{"HuntAutoLoad":false}`), &s); err != nil || s.HuntAutoLoad || !s.HuntAutoBackup {
		t.Fatal("independent load", err)
	}
	if err := json.Unmarshal([]byte(`{"HuntAutoBackup":false,"HuntAutoLoad":true}`), &s); err != nil || !s.HuntAutoLoad || s.HuntAutoBackup {
		t.Fatal("independent save", err)
	}
}
