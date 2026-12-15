package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The Sync without the Launcher starts when an emulator's program closes, never while it runs nor at the first check.
func TestClosedEmulators(t *testing.T) {
	before := instances
	t.Cleanup(func() { instances = before })
	open := map[string]bool{}
	instances = func(name string) int {
		if open[name] {
			return 1
		}
		return 0
	}
	cfg := &Config{Emulators: map[string]*Emulator{"melonds": {Exe: "melonDS.exe"}, "mgba": {Exe: "mGBA.exe"}}}
	running := map[string]bool{}
	open["melonDS"] = true
	if c := closedEmulators(cfg, running); len(c) != 0 {
		t.Errorf("premier passage, melonDS ouvert : %v", c)
	}
	if c := closedEmulators(cfg, running); len(c) != 0 {
		t.Errorf("melonDS toujours ouvert : %v", c)
	}
	open["melonDS"] = false
	if c := closedEmulators(cfg, running); len(c) != 1 || c[0] != "melonds" {
		t.Errorf("melonDS fermé : %v", c)
	}
	if c := closedEmulators(cfg, running); len(c) != 0 {
		t.Errorf("une seule synchro par fermeture : %v", c)
	}
}

// A problem is notified once: not again at the next full pass, nor at the close of an emulator (a part of the
// same problems); again only after a full pass without it.
func TestNewProblem(t *testing.T) {
	melonds, mgba := "melonds : dossier de jeux DS inconnu.", "mgba : dossier de jeux GB inconnu."
	n := map[string]bool{}
	for i, c := range []struct {
		problems []string
		full     bool
		want     bool
	}{
		{[]string{melonds, mgba}, true, true},
		{[]string{melonds, mgba}, true, false},
		{[]string{melonds}, false, false}, // melonDS closed: its part only
		{[]string{mgba}, true, false},     // melonDS fixed
		{[]string{melonds}, false, true},  // and back
		{nil, false, false},
	} {
		if got := newProblem(n, c.problems, c.full); got != c.want {
			t.Errorf("passe %d : %v, attendu %v", i+1, got, c.want)
		}
	}
}

// A pass where nothing moved and nothing went wrong stays silent; a problem comes before the counts.
func TestAutoSyncText(t *testing.T) {
	if s := autoSyncText(syncReport{syncCount: syncCount{inSync: 40}, open: []string{"mGBA"}}); s != "" {
		t.Errorf("rien à signaler : %q", s)
	}
	s := autoSyncText(syncReport{syncCount: syncCount{uploaded: 1, inSync: 3}, problems: []string{"Conflit sur Pokemon Or"}})
	if s != "Synchronisation automatique\nConflit sur Pokemon Or\nEnvoyées : 1 · Récupérées : 0 · Déjà à jour : 3" {
		t.Errorf("conflit et envoi : %q", s)
	}
	if s := autoSyncText(syncReport{problems: []string{"Synchronisation impossible."}}); !strings.HasSuffix(s, "impossible.") {
		t.Errorf("échec seul, sans compteurs : %q", s)
	}
}

// A Version this PC did not sync starts a pass, once: not the first read, not a Version this PC uploaded or
// downloaded (its Base), not the same Version at the next read.
func TestArrived(t *testing.T) {
	list := func(pairs ...string) (l []Version) {
		for i := 0; i < len(pairs); i += 2 {
			l = append(l, Version{Code: pairs[i], Hash: pairs[i+1]})
		}
		return l
	}
	synced := map[string]bool{"BPEF\nb": true}
	var seen map[string]string
	for i, c := range []struct {
		list []Version
		want bool
	}{
		{list("ADAF", "a"), false},                          // first read
		{list("ADAF", "a"), false},                          // nothing moved
		{list("ADAF", "a", "BPEF", "b"), false},             // a Game this PC just uploaded
		{list("ADAF", "c", "BPEF", "b"), true},              // the 3DS uploaded ADAF
		{list("ADAF", "c", "BPEF", "b"), false},             // told once (a Conflict stays as it is)
		{list("ADAF", "c", "BPEF", "b", "AXVE", "d"), true}, // a Game new on the server
	} {
		var got bool
		if seen, got = arrived(seen, synced, c.list); got != c.want {
			t.Errorf("lecture %d : %v, attendu %v", i+1, got, c.want)
		}
	}
}

// The Bases of every emulator count, and an unreadable file counts for nothing.
func TestSyncedVersions(t *testing.T) {
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, "bases"), 0o755)
	os.WriteFile(filepath.Join(dir, "bases", "mgba.json"), []byte(`{"GBA-BPEF": "b", "SERVEUR": "f"}`), 0o644)
	os.WriteFile(filepath.Join(dir, "bases", "melonds.json"), []byte(`{"ADAF": "a"}`), 0o644)
	os.WriteFile(filepath.Join(dir, "bases", "azahar.json"), []byte(`{`), 0o644)
	s := syncedVersions(dir)
	if !s["GBA-BPEF\nb"] || !s["ADAF\na"] || s["ADAF\nb"] || len(s) != 3 {
		t.Errorf("Bases lues : %v", s)
	}
}
