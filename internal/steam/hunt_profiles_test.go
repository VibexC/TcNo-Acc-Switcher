// Modified by VibexC on 2026-12-29 for Hunt Integration.
package steam

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func sampleHuntProfile(n int) map[string][]byte {
	data := map[string][]byte{}
	for _, name := range huntFiles {
		data[name] = []byte(fmt.Sprintf("<settings version=%q/>", fmt.Sprint(n)))
	}
	return data
}

func TestHuntProfilesRotateAndOverride(t *testing.T) {
	base := t.TempDir()
	root := filepath.Join(base, "a")
	other := filepath.Join(base, "b")
	if err := huntSave(other, sampleHuntProfile(20), false); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 7; i++ {
		if err := huntSave(root, sampleHuntProfile(i), false); err != nil {
			t.Fatal(err)
		}
	}
	list, err := huntList(root)
	if err != nil || len(list) != 5 {
		t.Fatal(list, err)
	}
	if err = huntSave(root, sampleHuntProfile(99), true); err != nil {
		t.Fatal(err)
	}
	check := func(dir string, n int) {
		t.Helper()
		got, err := huntRead(dir)
		if err != nil {
			t.Fatal(err)
		}
		for name, want := range sampleHuntProfile(n) {
			if string(got[name]) != string(want) {
				t.Fatalf("wrong version of %s", name)
			}
		}
	}
	check(filepath.Join(root, list[0]), 99)
	check(filepath.Join(root, list[1]), 5)
	check(filepath.Join(root, list[4]), 2)
	b, err := huntList(other)
	if err != nil || len(b) != 1 {
		t.Fatal(err)
	}
	check(filepath.Join(other, b[0]), 20)
	live := filepath.Join(base, "live")
	if err = huntReplace(live, sampleHuntProfile(0), true); err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(filepath.Join(live, "extra.txt"), []byte("keep"), 0600); err != nil {
		t.Fatal(err)
	}
	chosen, err := huntRead(filepath.Join(root, list[2]))
	if err != nil {
		t.Fatal(err)
	}
	if err = huntReplace(live, chosen, true); err != nil {
		t.Fatal(err)
	}
	check(live, 4)
	if data, err := os.ReadFile(filepath.Join(live, "extra.txt")); err != nil || string(data) != "keep" {
		t.Fatal("unrelated file lost")
	}
	chosen["profile.xml"] = []byte("<broken>")
	if err = huntReplace(live, chosen, true); err == nil {
		t.Fatal("accepted invalid profile")
	}
	check(live, 4)
}

func TestHuntProfilesRejectIncomplete(t *testing.T) {
	root := t.TempDir()
	if _, err := huntRead(root); err == nil {
		t.Fatal("accepted empty folder")
	}
	if err := huntSave(root, sampleHuntProfile(1), true); err == nil {
		t.Fatal("overrode missing backup")
	}
	for _, bad := range []string{"../default", "default_20260101_000000_000000000/..", ".."} {
		if huntStamp.MatchString(bad) {
			t.Fatal(bad)
		}
	}
}

func TestHuntProfilesSecondLibrary(t *testing.T) {
	root := t.TempDir()
	lib := filepath.Join(t.TempDir(), "Second Library")
	want := filepath.Join(lib, "steamapps", "common", "Hunt Showdown 1896", "USER", "Profiles", "default")
	for _, p := range []string{filepath.Join(root, "steamapps"), want} {
		if err := os.MkdirAll(p, 0700); err != nil {
			t.Fatal(err)
		}
	}
	vdf := fmt.Sprintf(`"libraryfolders" { "1" { "path" "%s" } }`, filepath.ToSlash(lib))
	if err := os.WriteFile(filepath.Join(root, "steamapps", "libraryfolders.vdf"), []byte(vdf), 0600); err != nil {
		t.Fatal(err)
	}
	if got, err := huntFindProfile([]string{root}); err != nil || got != want {
		t.Fatal(got, err)
	}
}
