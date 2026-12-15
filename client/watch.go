package main

// Sync without the Launcher (ADR 0024): the tray icon syncs the games of an emulator when its program closes, and
// every closed emulator when the server gets a Version this PC did not sync (from the 3DS, say), or every 15 minutes.
// It is the Sync of Sync all: Uploads, and Downloads only over a save unchanged since the last Sync (the 3-way
// state), each after a Backup copy; a Conflict gives a notification only.

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// autoSync reports the Sync without the Launcher on, unless "synchro_auto": false.
func (c *Config) autoSync() bool { return c.AutoSync == nil || *c.AutoSync }

const (
	watchTick   = 10 * time.Second // how often the emulators are checked for a close
	watchPeriod = 15 * time.Minute // how often every closed emulator is synced, whatever the server list says
	listPeriod  = time.Minute      // how often a personal server is asked for its list; the local server, at each check
)

// arrived reports that list holds a Version this PC did not sync: a Current version that changed since the last read
// (seen, Key -> Hash) and is not a Base of this PC (synced, "Key\nHash"), so it comes from the 3DS, the phone or
// another PC. The first read (seen nil) only records. Returns the list as the next seen.
func arrived(seen map[string]string, synced map[string]bool, list []Version) (map[string]string, bool) {
	now, news := map[string]string{}, false
	for _, v := range list {
		now[v.Code] = v.Hash
		news = news || seen != nil && seen[v.Code] != v.Hash && !synced[v.Code+"\n"+v.Hash]
	}
	return now, news
}

// syncedVersions returns the Bases of every emulator of this PC, as "Key\nHash". An unreadable file counts for
// nothing: its Versions look new, and the pass they start changes nothing that the 3-way state does not allow.
func syncedVersions(dir string) map[string]bool {
	synced := map[string]bool{}
	files, _ := filepath.Glob(filepath.Join(dir, "bases", "*.json"))
	for _, f := range files {
		var m map[string]string
		if o, err := os.ReadFile(f); err == nil && json.Unmarshal(o, &m) == nil {
			for key, hash := range m {
				synced[key+"\n"+hash] = true
			}
		}
	}
	return synced
}

// watchSaves runs until end. syncing is shared with the menu items: one Sync at a time.
func watchSaves(config string, syncing *sync.Mutex, end <-chan struct{}) {
	running := map[string]bool{}        // emulator -> its program ran at the last check
	next := time.Now().Add(time.Minute) // first full pass soon after the session starts
	notified := map[string]bool{}       // problem lines already notified: not repeated every 15 minutes nor at each close
	var seen map[string]string          // the server list at its last read (arrived)
	var read time.Time                  // when
	short := &http.Client{Timeout: 5 * time.Second, Transport: transport}
	for {
		select {
		case <-end:
			return
		case <-time.After(watchTick):
		}
		var cfg Config
		if readJSON(config, &cfg) != nil || !cfg.autoSync() {
			continue
		}
		closed := closedEmulators(&cfg, running)
		if cfg.LocalServer != nil || time.Since(read) >= listPeriod { // a server that does not answer: the full pass says so
			read = time.Now()
			if list, err := (&remote{cfg: &cfg, dir: filepath.Dir(config), http: short}).readList("pc"); err == nil {
				var news bool
				if seen, news = arrived(seen, syncedVersions(filepath.Dir(config)), list); news {
					next = read
				}
			}
		}
		full := time.Now().After(next)
		if len(closed) == 0 && !full || !syncing.TryLock() { // a Sync all from the menu covers this pass
			continue
		}
		if full {
			closed, next = nil, time.Now().Add(watchPeriod) // nil: every emulator
		}
		r := syncEmulators(config, closed)
		syncing.Unlock()
		fresh := newProblem(notified, r.problems, full)
		if text := autoSyncText(r); text != "" && (r.uploaded+r.downloaded > 0 || fresh) {
			notify(text)
		}
	}
}

// newProblem reports a problem line not notified yet, and records the lines of this pass. A full pass forgets the
// lines that are gone (a problem that comes back is notified again); the pass of a closed emulator only adds: its
// problems are a part of those of the last full pass (an unknown games folder).
func newProblem(notified map[string]bool, problems []string, full bool) bool {
	fresh := false
	for _, p := range problems {
		fresh = fresh || !notified[p]
	}
	if full {
		clear(notified)
	}
	for _, p := range problems {
		notified[p] = true
	}
	return fresh
}

// closedEmulators returns the emulators whose program ran at the last check and no longer runs; running is updated.
func closedEmulators(cfg *Config, running map[string]bool) (closed []string) {
	for name, e := range cfg.Emulators {
		open := instances(e.process()) > 0
		if running[name] && !open {
			closed = append(closed, name)
		}
		running[name] = open
	}
	return closed
}

// autoSyncText is the notification of an automatic pass: the problems, then the counts if a save moved; "" if
// nothing moved and nothing went wrong.
func autoSyncText(r syncReport) string {
	text := r.problems
	if r.uploaded+r.downloaded > 0 {
		text = append(text, r.counts())
	}
	if len(text) == 0 {
		return ""
	}
	return tr("Synchronisation automatique\n", "Automatic sync\n") + strings.Join(text, "\n")
}
