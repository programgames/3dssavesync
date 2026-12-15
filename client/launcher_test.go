package main

// End-to-end Launcher tests: the local Server (server.go) and a temporary folder.
// Test doubles replace the emulator, the windows and the process detection.
// The scenarios follow one another: each one starts from the state that the previous one left.

import (
	"archive/zip"
	"bytes"
	"crypto/tls"
	"crypto/x509"
	"encoding/binary"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"math/rand"
	"net"
	"net/http"
	"net/http/httptest"
	neturl "net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"syscall"
	"testing"
	"time"
)

var (
	tmp, url                            string
	responses, questions, notifications []string
	play                                func()
	played                              bool
	running                             int // running emulator processes
	launchedCommand                     []string
)

func reset() {
	responses, questions, notifications, play, played, running, launchedCommand = nil, nil, nil, nil, false, 0, nil
}

func init() {
	english = false // the checks read the French texts, whatever the language of the test machine
	ask = func(text string, buttons []string) string {
		questions = append(questions, text)
		if len(responses) == 0 {
			return buttons[len(buttons)-1] + " (question inattendue)"
		}
		r := responses[0]
		responses = responses[1:]
		return r
	}
	notify = func(text string) { notifications = append(notifications, text) }
	launch = func(c []string) error {
		played, launchedCommand = true, c
		if play != nil {
			play()
		}
		return nil
	}
	instances = func(string) int { return running }
}

// testClient returns a Client named name, on a test server, with its configuration folder in dir.
func testClient(srv *httptest.Server, dir, name string) *Client {
	cfg := &Config{URL: srv.URL}
	return (&Session{cfg: cfg, dir: dir, remote: &remote{cfg: cfg, dir: dir, http: srv.Client()}}).client(name)
}

// startTestServer starts the local Server (server.go) on tmp/data, at url. Its HTTP contract is the one of
// server/server.py: TestServerContract runs the Python suite against it.
func startTestServer(t *testing.T) {
	srv := httptest.NewServer(&Server{data: filepath.Join(tmp, "data"), token: "jeton-test"})
	t.Cleanup(srv.Close)
	url = srv.URL
}

// startPythonServer starts the real server/server.py on tmp/data, at url.
func startPythonServer(t *testing.T) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := l.Addr().(*net.TCPAddr).Port
	l.Close()
	py := "python3"
	if runtime.GOOS == "windows" {
		py = "python"
	}
	// The real server, but on 127.0.0.1 like server/test_server.py, and without socket.getfqdn
	// (called by HTTPServer.server_bind): on the macOS CI machines, these name lookups
	// delayed the start by ~35 s per address (~70 s on 0.0.0.0, 2026-11-02).
	c := exec.Command(py, "-c", "import socket, server; socket.getfqdn = lambda nom='': nom; server.creer(('127.0.0.1', "+fmt.Sprint(port)+"), r'"+filepath.Join(tmp, "data")+"', 'jeton-test').serve_forever()")
	c.Dir = filepath.Join("..", "server")
	output, err := os.Create(filepath.Join(t.TempDir(), "serveur.log"))
	if err != nil {
		t.Fatal(err)
	}
	defer output.Close()
	c.Stdout, c.Stderr = output, output
	if err := c.Start(); err != nil {
		t.Fatal(err)
	}
	finished := make(chan struct{})
	go func() { c.Wait(); close(finished) }()
	t.Cleanup(func() { c.Process.Kill(); <-finished })
	url = fmt.Sprintf("http://127.0.0.1:%d", port)
	// The first Python started on a fresh Windows CI machine took more than 10 s (2026-11-02):
	// wait while the process lives, with a wide limit, and stop at once if it dies.
	// Short timeout per attempt: a connection with no response must not use up the whole limit.
	limit := time.After(time.Minute)
	for {
		r, err := (&http.Client{Timeout: time.Second}).Get(url + "/saves")
		if err == nil {
			r.Body.Close()
			return
		}
		select {
		case <-finished:
			t.Fatalf("serveur arrêté au démarrage : %v\n%s", c.ProcessState, read(output.Name()))
		case <-limit:
			t.Fatalf("serveur injoignable (%v)\n%s", err, read(output.Name()))
		case <-time.After(100 * time.Millisecond):
		}
	}
}

// api sends direct requests to the server, to play "the other Client".
func api(method, path string, body []byte, headers map[string]string) (int, []byte) {
	var r io.Reader
	if body != nil {
		r = bytes.NewReader(body)
	}
	req, _ := http.NewRequest(method, url+path, r)
	req.Header.Set("Authorization", "Bearer jeton-test")
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	rep, err := http.DefaultClient.Do(req)
	if err != nil {
		return 0, nil
	}
	defer rep.Body.Close()
	o, _ := io.ReadAll(rep.Body)
	return rep.StatusCode, o
}

func current(key string) []byte { _, o := api("GET", "/saves/"+key, nil, nil); return o }

func history(key string) (hashes []string) {
	_, o := api("GET", "/saves/"+key+"/history", nil, nil)
	var h []Version
	json.Unmarshal(o, &h)
	for _, v := range h {
		hashes = append(hashes, v.Hash)
	}
	return
}

func codes() string {
	_, o := api("GET", "/saves", nil, nil)
	var l []Version
	json.Unmarshal(o, &l)
	var c []string
	for _, v := range l {
		c = append(c, v.Code)
	}
	return strings.Join(c, ",")
}

func upload3ds(key string, buf, before []byte) int {
	cond := map[string]string{"If-None-Match": "*", "X-Client": "3ds"}
	if before != nil {
		cond = map[string]string{"If-Match": `"` + sha256Hex(before) + `"`, "X-Client": "3ds"}
	}
	st, _ := api("PUT", "/saves/"+key, buf, cond)
	return st
}

func byteRange(start, end int) []byte { // bytes from start to end, both included
	o := []byte{}
	for i := start; i <= end; i++ {
		o = append(o, byte(i))
	}
	return o
}

func random(n int, seed int64) []byte {
	o := make([]byte, n)
	rand.New(rand.NewSource(seed)).Read(o)
	return o
}

func write(t *testing.T, path string, o []byte) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, o, 0o644); err != nil {
		t.Fatal(err)
	}
}

func read(path string) []byte { o, _ := os.ReadFile(path); return o }

func romDS(t *testing.T, name, code string) string {
	o := make([]byte, 0x200)
	copy(o[0x0C:], code)
	c := filepath.Join(tmp, "roms", name+".nds")
	write(t, c, o)
	return c
}

// romZip writes a fake ROM in a .zip with a No-Intro name.
func romZip(t *testing.T, name, internal string, o []byte) string {
	c := filepath.Join(tmp, "roms", name+".zip")
	os.MkdirAll(filepath.Dir(c), 0o755)
	f, err := os.Create(c)
	if err != nil {
		t.Fatal(err)
	}
	z := zip.NewWriter(f)
	w, _ := z.Create(internal)
	w.Write(o)
	z.Close()
	f.Close()
	return c
}

func gbHeader(title string, sum uint16) []byte {
	o := make([]byte, 0x150)
	copy(o[0x134:], title)
	o[0x14E], o[0x14F] = byte(sum>>8), byte(sum)
	return o
}

func gbaHeader(code string) []byte { o := make([]byte, 0xC0); copy(o[0xAC:], code); return o }

// rom3DS writes a fake 3DS ROM: NCSD, partition 0 at 0x200, program_id at NCCH + 0x118.
func rom3DS(t *testing.T, name string, id uint64) string { return rom3DSExt(t, name, id, 0) }

// rom3DSExt: rom3DS with a decrypted exheader (NoCrypto) whose ExtSaveDataId is ext (0: encrypted, no exheader read).
func rom3DSExt(t *testing.T, name string, id, ext uint64) string {
	o := make([]byte, 0x800)
	copy(o[0x100:], "NCSD")
	binary.LittleEndian.PutUint32(o[0x120:], 1)
	binary.LittleEndian.PutUint64(o[0x200+0x118:], id)
	if ext != 0 {
		o[0x200+0x18F] = 0x04
		binary.LittleEndian.PutUint64(o[0x200+0x430:], ext)
	}
	c := filepath.Join(tmp, "roms", name+".3ds")
	write(t, c, o)
	return c
}

func azaharDir(id uint64) string {
	z := strings.Repeat("0", 32)
	return filepath.Join(tmp, "azahar", "Nintendo 3DS", z, z, "title", fmt.Sprintf("%08x", id>>32), fmt.Sprintf("%08x", uint32(id)), "data", "00000001")
}

func writeConfig(t *testing.T, path string, c Config) string {
	o, _ := json.Marshal(c)
	write(t, path, o)
	return path
}

func namesIn(dir, pattern string) []string {
	m, _ := filepath.Glob(filepath.Join(dir, pattern))
	return m
}

func contains(list []string, text string) bool {
	for _, s := range list {
		if strings.Contains(s, text) {
			return true
		}
	}
	return false
}

// TestGames3DS: the 3DS games of a Sync all or a sync without the Launcher (ADR 0024, 0028).
func TestGames3DS(t *testing.T) {
	tmp = t.TempDir()
	for _, id := range []uint64{0x0004000000055D00, 0x0004000000033500, 0x00040000000EC300, 0x00040000001A0300} {
		write(t, filepath.Join(azaharDir(id), "main"), []byte{1})
	}
	write(t, filepath.Join(tmp, "azahar", "Nintendo 3DS", strings.Repeat("0", 32), strings.Repeat("0", 32), "title", "00040000", "zzzzzzzz", "data", "00000001", "main"), []byte{1})
	c := (&Session{cfg: &Config{Off3DS: []string{"00040000000ec300"}}}).client("azahar")
	var keys []string
	for _, j := range c.games3DS(filepath.Join(tmp, "azahar"), "") {
		keys = append(keys, j.Key+"="+j.Name)
		if j.Key == "3DSA-0004000000033500" && j.File != azaharDir(0x0004000000033500) {
			t.Errorf("3DSA : fichier = dossier de l'archive, pas %s", j.File)
		}
	}
	sort.Strings(keys)
	want := "3DS-0004000000055D00=Pokemon X,3DS-0004000000055E00=Pokemon Y,3DS-000400000011C400=Pokemon Rubis Omega," +
		"3DS-000400000011C500=Pokemon Saphir Alpha,3DS-0004000000164800=Pokemon Soleil,3DS-0004000000175E00=Pokemon Lune," +
		"3DS-00040000001B5000=Pokemon Ultra-Soleil,3DS-00040000001B5100=Pokemon Ultra-Lune,3DSA-0004000000033500=0004000000033500"
	w := strings.Split(want, ",")
	sort.Strings(w)
	if strings.Join(keys, ",") != strings.Join(w, ",") {
		t.Errorf("jeux 3DS :\n%s\nattendu :\n%s", strings.Join(keys, "\n"), strings.Join(w, "\n"))
	}
}

func extdataDir(id string) string {
	z := strings.Repeat("0", 32)
	return filepath.Join(tmp, "azahar", "Nintendo 3DS", z, z, "extdata", "00000000", id)
}

// TestExtdata3DS: the extdata of a Sync all (ADR 0031): a folder with user/, its ID compared without case, the skip
// list, the turned-off games, the name of the mapped game, the 16 MiB limit.
func TestExtdata3DS(t *testing.T) {
	tmp = t.TempDir()
	rom3DS(t, "Kart (Europe)", 0x0004000000ABCD00)
	for _, id := range []string{"0000ABCD", "0000abce", "0000055D", "000F6574", "00001A03", "00000335", "zzzz"} {
		write(t, filepath.Join(extdataDir(id), "user", "a.bin"), []byte{1})
	}
	write(t, filepath.Join(extdataDir("0000ABCF"), "metadata"), []byte{1}) // no user/: never started
	c := (&Session{cfg: &Config{Off3DS: []string{" 0004000000033500 "}}}).client("azahar")
	var keys []string
	for _, j := range c.games3DS(filepath.Join(tmp, "azahar"), filepath.Join(tmp, "roms")) {
		if strings.HasPrefix(j.Key, "3DSX-") {
			keys = append(keys, j.Key+"="+j.Name)
		}
		if j.Key == "3DSX-0000ABCE" && j.File != filepath.Join(extdataDir("0000abce"), "user") {
			t.Errorf("3DSX : fichier = dossier user/, pas %s", j.File)
		}
	}
	sort.Strings(keys)
	want := "3DSX-0000055D=Pokemon X (données),3DSX-0000ABCD=Kart (Europe) (données),3DSX-0000ABCE=Extdata 0000ABCE"
	if strings.Join(keys, ",") != want {
		t.Errorf("extdata :\n%s\nattendu :\n%s", strings.Join(keys, "\n"), want)
	}
	if !c.cfg.off3DS("3DSX-00000335") || c.cfg.off3DS("3DSX-00000336") || c.cfg.off3DS("3DSA-0000000000033500") {
		t.Error("off3DS : une extdata est désactivée par titleLow >> 8 de son jeu")
	}

	big := filepath.Join(extdataDir("0000ABCD"), "user")
	write(t, filepath.Join(big, "b.bin"), make([]byte, maxExtdata))
	if _, err := readLocal(&Game{System: N3DS, Key: "3DSX-0000ABCD", File: big}, nil); err == nil || !strings.Contains(err.Error(), "16 Mio") {
		t.Errorf("plus de 16 Mio : Non synchronisé attendu, pas %v", err)
	}
}

// raceTransport makes the 3DS upload just after the first GET /saves of the PC (GET/PUT race).
type raceTransport struct{ after func() }

func (c *raceTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	rep, err := http.DefaultTransport.RoundTrip(r)
	if c.after != nil && r.Method == "GET" && r.URL.Path == "/saves" {
		c.after()
		c.after = nil
	}
	return rep, err
}

func TestLauncher(t *testing.T) {
	tmp = t.TempDir()
	fakeHome(t)
	startTestServer(t)
	checks := 0
	verify := func(ok bool, message string) {
		t.Helper()
		checks++
		if !ok {
			t.Errorf("ECHEC %s", message)
		}
	}
	saves, copies := filepath.Join(tmp, "saves"), filepath.Join(tmp, "copies")
	config := writeConfig(t, filepath.Join(tmp, "cfg", "config.json"), Config{
		URL: url, Token: "jeton-test", Copies: copies,
		Emulators: map[string]*Emulator{
			"melonds": {Exe: "inutilise.exe", Saves: map[System]string{"DS": saves}},
			"mgba":    {Exe: "inutilise.exe", Saves: map[System]string{"GB": filepath.Join(tmp, "gb"), "GBA": filepath.Join(tmp, "gba")}},
			"azahar":  {Exe: "inutilise.exe", Saves: map[System]string{"3DS": filepath.Join(tmp, "azahar")}},
		},
	})
	run := func(args ...string) int { return realMain(append([]string{"run", "--config", config}, args...)) }
	sav := func(name string) string { return filepath.Join(saves, name+".sav") }
	black := sav("Pokemon Noire")
	localHash := func() string { return sha256Hex(read(black)) }

	t.Log("Premier lancement : la Sauvegarde locale part sur le serveur")
	reset()
	rom := romDS(t, "Pokemon Noire", "IRBF")
	v1 := byteRange(1, 200)
	write(t, black, v1)
	verify(run(rom) == 0, "code de sortie 0")
	verify(played, "melonDS lancé")
	verify(sha256Hex(current("IRBF")) == sha256Hex(v1), "le serveur a la Sauvegarde du PC")
	_, o := api("GET", "/saves", nil, nil)
	verify(strings.Contains(string(o), `"nom": "Pokemon Noire"`), "premier Envoi : le serveur connaît aussi le nom du jeu (ADR 0018)")
	verify(len(questions) == 0, "aucune question")
	verify(strings.Join(launchedCommand, "|") == "inutilise.exe|"+rom, "melonDS reçoit la ROM")

	t.Log("La partie modifie la Sauvegarde : Envoi après la partie")
	reset()
	v2 := byteRange(2, 201)
	play = func() { write(t, black, v2) }
	run(rom)
	verify(sha256Hex(current("IRBF")) == sha256Hex(v2), "le serveur a la Sauvegarde jouée")
	verify(len(history("IRBF")) == 2, "l'Historique garde les 2 Versions")
	_, o = api("GET", "/saves", nil, nil)
	verify(strings.Contains(string(o), `"code": "IRBF"`) && strings.Contains(string(o), `"nom": "Pokemon Noire"`),
		"le serveur connaît le nom du jeu (ADR 0018)")

	t.Log("La 3DS a joué : Récupération avec Copie de sécurité")
	reset()
	v3 := byteRange(3, 202)
	verify(upload3ds("IRBF", v3, v2) == 200, "la 3DS envoie")
	run(rom)
	verify(localHash() == sha256Hex(v3), "le PC a la Sauvegarde de la 3DS")
	c := namesIn(filepath.Join(copies, "melonds"), "*.sav")
	verify(len(c) == 1 && sha256Hex(read(c[0])) == sha256Hex(v2), "Copie de sécurité de l'ancienne Sauvegarde")
	verify(len(questions) == 0, "aucune question")

	t.Log("Conflit avant la partie, Ne pas jouer : rien ne bouge, pas de partie")
	reset()
	v4, v5 := byteRange(4, 203), byteRange(5, 204)
	write(t, black, v4)
	upload3ds("IRBF", v5, v3)
	responses = []string{"Ne pas jouer"}
	run(rom)
	verify(len(questions) == 1 && strings.Contains(questions[0], "Conflit"), "une question de Conflit")
	verify(!played, "melonDS non lancé")
	verify(localHash() == sha256Hex(v4), "le PC garde sa Sauvegarde")
	verify(sha256Hex(current("IRBF")) == sha256Hex(v5), "le serveur garde la sienne")

	t.Log("Conflit avant la partie, Prendre celle du serveur")
	reset()
	responses = []string{"Prendre celle du serveur"}
	run(rom)
	verify(played, "melonDS lancé")
	verify(localHash() == sha256Hex(v5), "le PC a la Version du serveur")
	cp := false
	for _, f := range namesIn(filepath.Join(copies, "melonds"), "*.sav") {
		cp = cp || sha256Hex(read(f)) == sha256Hex(v4)
	}
	verify(cp, "Copie de sécurité de la Sauvegarde du PC")

	t.Log("Conflit avant la partie, Garder celle du PC : il envoie la sienne")
	reset()
	v6, v7 := byteRange(6, 205), byteRange(7, 206)
	write(t, black, v6)
	upload3ds("IRBF", v7, v5)
	responses = []string{"Garder celle du PC"}
	run(rom)
	verify(played, "melonDS lancé")
	verify(sha256Hex(current("IRBF")) == sha256Hex(v6), "le serveur a la Sauvegarde du PC")
	verify(contains(history("IRBF"), sha256Hex(v7)), "la Version de la 3DS reste dans l'Historique")

	t.Log("La 3DS envoie pendant la partie (412), Décider au prochain lancement : rien n'est écrasé")
	reset()
	v8, v9 := byteRange(8, 207), byteRange(9, 208)
	play = func() { upload3ds("IRBF", v8, v6); write(t, black, v9) }
	responses = []string{"Décider au prochain lancement"}
	run(rom)
	verify(len(questions) == 1 && strings.Contains(questions[0], "Conflit"), "une question de Conflit après la partie")
	verify(sha256Hex(current("IRBF")) == sha256Hex(v8), "le serveur garde la Version de la 3DS")
	verify(localHash() == sha256Hex(v9), "le PC garde la Sauvegarde jouée")

	t.Log("Conflit après la partie, Garder celle du PC : il envoie la sienne")
	reset()
	v10, v11 := byteRange(10, 209), byteRange(11, 210)
	play = func() { upload3ds("IRBF", v10, v8); write(t, black, v11) }
	responses = []string{"Prendre celle du serveur", "Garder celle du PC"}
	run(rom)
	verify(len(questions) == 2, "deux questions de Conflit")
	verify(sha256Hex(current("IRBF")) == sha256Hex(v11), "le serveur a la Sauvegarde du PC")
	verify(contains(history("IRBF"), sha256Hex(v10)), "la Version de la 3DS reste dans l'Historique")

	t.Log("Sauvegarde tronquée pendant la partie : Conflit, rien n'est envoyé")
	reset()
	play = func() { write(t, black, byteRange(1, 100)) }
	responses = []string{"Décider au prochain lancement"}
	run(rom)
	verify(len(questions) == 1 && strings.Contains(questions[0], "Conflit"), "une question de Conflit")
	verify(sha256Hex(current("IRBF")) == sha256Hex(v11), "le serveur garde la Version entière")

	t.Log("Course : la 3DS envoie entre le GET et le PUT du PC (412)")
	reset()
	write(t, black, v11) // back to the synced state
	run(rom)
	v12, v13 := byteRange(12, 211), byteRange(13, 212)
	write(t, black, v12)
	reset()
	transport = &raceTransport{after: func() { upload3ds("IRBF", v13, v11) }}
	responses = []string{"Ne pas jouer"}
	run(rom)
	transport = http.DefaultTransport
	verify(len(questions) == 1 && strings.Contains(questions[0], "Conflit"), "le 412 devient une question de Conflit")
	verify(sha256Hex(current("IRBF")) == sha256Hex(v13), "la Version de la 3DS n'est pas écrasée")
	verify(localHash() == sha256Hex(v12), "le PC garde sa Sauvegarde")

	t.Log("Conflit sans fenêtre possible (Q16) : rien n'est remplacé, partie, notification")
	reset()
	responses = []string{"", ""}
	run(rom)
	verify(played, "melonDS lancé")
	verify(contains(notifications, "rien n'a été remplacé"), "notification")
	verify(localHash() == sha256Hex(v12) && sha256Hex(current("IRBF")) == sha256Hex(v13), "rien n'a bougé")

	t.Log("melonDS ouvert hors de 3dssavesync : son jeu est inconnu, refus")
	reset()
	running = 1
	verify(run(rom) == 1, "code de sortie 1")
	verify(len(questions) == 0 && contains(notifications, "sans passer par 3dssavesync"), "notification, aucune fenêtre")
	verify(strings.Contains(string(read(filepath.Join(tmp, "cfg", "3dssavesync.log"))), "refus"), "le refus est écrit dans 3dssavesync.log")
	verify(!played, "melonDS non lancé")

	// Lock of another Launcher for this same emulator (live pid: the one of this test).
	lock := func(key string) string {
		f := filepath.Join(tmp, "cfg", "en-cours", fmt.Sprintf("inutilise.%d", os.Getpid()))
		write(t, f, []byte(key))
		return f
	}

	t.Log("Un autre jeu lancé par 3dssavesync tourne dans melonDS : partie possible (échange entre deux jeux)")
	reset()
	running = 1
	f := lock("XXXX")
	verify(run(rom) == 0 && played, "melonDS lancé à côté de l'autre jeu")
	verify(!exists(f), "le verrou de ce Lanceur est retiré après l'envoi")

	t.Log("Le même jeu tourne déjà, lancé par 3dssavesync : refus")
	reset()
	running = 1
	f = lock("IRBF")
	verify(run(rom) == 1 && !played && contains(notifications, "est déjà ouvert dans"), "refus du même jeu")
	os.Remove(f)

	t.Log("Verrou d'un Lanceur disparu (plantage) : retiré ; l'instance est alors inconnue, refus")
	reset()
	running = 1
	finished := exec.Command(os.Args[0], "-test.run=^$")
	if err := finished.Run(); err != nil {
		t.Fatal(err)
	}
	dead := filepath.Join(tmp, "cfg", "en-cours", fmt.Sprintf("inutilise.%d", finished.Process.Pid))
	write(t, dead, []byte("XXXX"))
	verify(run(rom) == 1 && !played && !exists(dead) && contains(notifications, "sans passer par 3dssavesync"), "verrou périmé retiré, refus")

	t.Log("Homebrew (code ####) : partie sans Synchronisation")
	reset()
	homebrew := romDS(t, "Homebrew", "####")
	write(t, sav("Homebrew"), byteRange(1, 10))
	before := codes()
	run(homebrew)
	verify(played, "melonDS lancé")
	verify(codes() == before && len(questions) == 0, "rien envoyé, aucune question")

	t.Log("ROM en .7z (LaunchBox, AutoExtract désactivé) : partie sans Synchronisation, une notification")
	reset()
	seven := filepath.Join(tmp, "roms", "Pokemon Noire.7z")
	write(t, seven, []byte("7z\xbc\xaf\x27\x1c"))
	before = codes()
	verify(run("--emulator", "melonds", seven) == 0 && played && launchedCommand[len(launchedCommand)-1] == seven, "melonDS lancé avec le .7z")
	verify(codes() == before && len(questions) == 0 && len(notifications) == 1 &&
		contains(notifications, "ne sait pas lire ce format de ROM (.7z)"), "rien envoyé, une seule notification")
	reset()
	verify(run(seven) == 1 && !played, "sans --emulator et plusieurs émulateurs : refus")

	t.Log("ROM en .zip : Code jeu et nom lus dans l'archive")
	reset()
	nds := make([]byte, 0x200)
	copy(nds[0x0C:], "IRAF")
	z := romZip(t, "Pokemon Blanche (archive)", "Pokemon Blanche.nds", nds)
	white := byteRange(20, 219)
	write(t, sav("Pokemon Blanche"), white)
	run(z)
	verify(sha256Hex(current("IRAF")) == sha256Hex(white), "le serveur a la Sauvegarde de Pokemon Blanche.sav")

	t.Log("Serveur injoignable avant la partie, Non : pas de partie")
	reset()
	outside := writeConfig(t, filepath.Join(tmp, "cfg-hors", "config.json"), Config{URL: "http://127.0.0.1:1", Token: "x",
		Emulators: map[string]*Emulator{"melonds": {Exe: "inutilise.exe", Saves: map[System]string{"DS": saves}}}})
	responses = []string{"Non"}
	realMain([]string{"run", "--config", outside, rom})
	verify(strings.Contains(strings.Join(questions, ""), "Le serveur refuse la connexion") && !strings.Contains(strings.Join(questions, ""), "dial tcp"),
		"message clair, sans le texte de Go : "+strings.Join(questions, ""))
	verify(len(questions) == 1 && strings.Contains(questions[0], "Synchronisation impossible"), "question « Synchronisation impossible »")
	verify(!played, "melonDS non lancé")

	t.Log("Serveur local de ce PC arrêté avant la partie : le message dit comment le redémarrer")
	reset()
	stopped := writeConfig(t, filepath.Join(tmp, "cfg-local-arrete", "config.json"), Config{URL: "http://127.0.0.1:1", Token: "x",
		LocalServer: &LocalServer{Port: 1}, Emulators: map[string]*Emulator{"melonds": {Exe: "inutilise.exe", Saves: map[System]string{"DS": saves}}}})
	responses = []string{"Non"}
	realMain([]string{"run", "--config", stopped, rom})
	verify(len(questions) == 1 && strings.Contains(questions[0], "Le serveur de ce PC est arrêté") && strings.Contains(questions[0], "Enregistrer"),
		"serveur local arrêté : "+strings.Join(questions, ""))
	verify(!played, "melonDS non lancé")

	t.Log("Serveur injoignable, Oui : partie, puis simple information")
	reset()
	responses = []string{"Oui"}
	play = func() { write(t, black, v13) }
	realMain([]string{"run", "--config", outside, rom})
	verify(played, "melonDS lancé")
	verify(len(questions) == 1 && contains(notifications, "reste sur le PC"), "notification après la partie, pas de fenêtre")
	verify(localHash() == sha256Hex(v13), "la Sauvegarde jouée reste sur le PC")

	t.Log("Copie de sécurité impossible : rien n'est écrasé")
	reset()
	blocked := filepath.Join(tmp, "copies-impossibles")
	write(t, blocked, []byte("un fichier, pas un dossier"))
	cfg2 := writeConfig(t, filepath.Join(tmp, "cfg2", "config.json"), Config{URL: url, Token: "jeton-test", Copies: blocked,
		Emulators: map[string]*Emulator{"melonds": {Exe: "inutilise.exe", Saves: map[System]string{"DS": filepath.Join(tmp, "saves2")}}}})
	platinum := romDS(t, "Pokemon Platine", "CPUF")
	p1, p2 := byteRange(30, 229), byteRange(31, 230)
	write(t, filepath.Join(tmp, "saves2", "Pokemon Platine.sav"), p1)
	realMain([]string{"run", "--config", cfg2, platinum}) // first Upload: Base = p1
	upload3ds("CPUF", p2, p1)
	reset()
	responses = []string{"Non"}
	realMain([]string{"run", "--config", cfg2, platinum})
	verify(sha256Hex(read(filepath.Join(tmp, "saves2", "Pokemon Platine.sav"))) == sha256Hex(p1), "la Sauvegarde du PC est intacte")
	verify(len(questions) == 1 && strings.Contains(questions[0], "Synchronisation impossible"), "question « Synchronisation impossible »")
	verify(!played, "melonDS non lancé")

	// --- GB / GBA (ADR 0007, 0008) ----------------------------------------------------------
	t.Log("GB : Clé lue dans l'en-tête, seule la SRAM part sur le serveur")
	reset()
	nameRed := "Pokemon - Version Rouge (France) (SGB Enhanced)"
	red := romZip(t, nameRed, nameRed+".gb", gbHeader("POKEMON RED", 0x91E6))
	savRed := filepath.Join(tmp, "gb", nameRed+".sav")
	sram1, clock := random(32768, 40), byteRange(1, 48)
	write(t, savRed, append(append([]byte{}, sram1...), clock...))
	run(red)
	cr := current("GB-POKEMON_RED-91E6")
	verify(len(cr) == 32768 && sha256Hex(cr) == sha256Hex(sram1), "le serveur a la SRAM seule (32 768 o), sous GB-POKEMON_RED-91E6")
	verify(played, "mGBA lancé")
	verify(strings.Join(launchedCommand, "|") == "inutilise.exe|-C|autoload=0|-C|savegamePath="+filepath.Join(tmp, "gb")+"|"+red, "mGBA reçoit autoload=0, le dossier GB et la ROM")

	t.Log("GB : la Récupération garde le Trailer d'horloge du PC")
	reset()
	sram2 := random(32768, 41)
	upload3ds("GB-POKEMON_RED-91E6", sram2, sram1)
	run(red)
	l := read(savRed)
	verify(len(l) == 32816, "le fichier garde sa taille avec horloge (32 816 o)")
	verify(len(l) == 32816 && sha256Hex(l[:32768]) == sha256Hex(sram2), "la SRAM est celle de la 3DS")
	verify(len(l) == 32816 && bytes.Equal(l[32768:], clock), "le Trailer d'horloge du PC est intact")
	verify(len(namesIn(filepath.Join(copies, "mgba"), "*.sav")) == 1, "Copie de sécurité faite")
	verify(len(questions) == 0, "aucune question (horloge ignorée dans la comparaison)")

	t.Log("GBA : Clé GBA-<code>, .sav nommé comme le zip (règle mGBA)")
	reset()
	emuName := "Pokemon - Version Emeraude (France)"
	emerald := romZip(t, emuName, emuName+".gba", gbaHeader("BPEF"))
	g1 := random(131072, 42)
	write(t, filepath.Join(tmp, "gba", emuName+".sav"), append(append([]byte{}, g1...), byteRange(1, 16)...))
	run(emerald)
	verify(sha256Hex(current("GBA-BPEF")) == sha256Hex(g1), "le serveur a la SRAM d'Émeraude sous GBA-BPEF")

	t.Log("Jeu neuf, sauvegarde créée pendant la partie : le premier Envoi donne aussi le nom (ADR 0018)")
	reset()
	fresh := romZip(t, "Radical Red", "Radical Red.gba", gbaHeader("ZZRR"))
	play = func() { write(t, filepath.Join(tmp, "gba", "Radical Red.sav"), random(131072, 43)) }
	run(fresh)
	_, o = api("GET", "/saves", nil, nil)
	verify(strings.Contains(string(o), `"code": "GBA-ZZRR"`) && strings.Contains(string(o), `"nom": "Radical Red"`), "le serveur connaît le nom du jeu neuf")

	// --- 3DS (ADR 0009) -------------------------------------------------------------------
	t.Log("3DS : Clé et dossier Azahar lus dans la ROM")
	reset()
	x := rom3DS(t, "Pokemon X (Europe)", 0x0004000000055D00)
	dx := azaharDir(0x0004000000055D00)
	m1 := random(415232, 43)
	write(t, filepath.Join(dx, "main"), m1)
	run(x)
	verify(sha256Hex(current("3DS-0004000000055D00")) == sha256Hex(m1), "le serveur a main sous 3DS-0004000000055D00")
	code, _ := api("GET", "/saves/3DSA-0004000000055D00", nil, nil)
	verify(code == 404, "Pokémon : jamais sous 3DSA- (ADR 0028)")
	verify(played && strings.Join(launchedCommand, "|") == "inutilise.exe|-f|"+x, "Azahar lancé en plein écran")

	t.Log("3DS : la Récupération n'ajoute rien dans l'archive Azahar")
	reset()
	m2 := random(415232, 44)
	upload3ds("3DS-0004000000055D00", m2, m1)
	run(x)
	verify(sha256Hex(read(filepath.Join(dx, "main"))) == sha256Hex(m2), "main est la Version de la 3DS")
	verify(strings.Join(namesIn(dx, "*"), ",") == filepath.Join(dx, "main"), "l'archive ne contient que main")
	verify(strings.Join(namesIn(filepath.Dir(dx), "*"), ",") == dx, "pas de fichier temporaire oublié")
	verify(len(namesIn(filepath.Join(copies, "azahar"), "*")) == 1, "Copie de sécurité hors de l'archive")

	t.Log("3DS : jeu jamais lancé dans Azahar, format connu : dossier, .metadata et main créés")
	reset()
	y := rom3DS(t, "Pokemon Y (Europe)", 0x0004000000055E00)
	upload3ds("3DS-0004000000055E00", m2, nil)
	run(y)
	dy := azaharDir(0x0004000000055E00)
	verify(len(questions) == 0 && played, "pas de question, partie lancée")
	verify(sha256Hex(read(filepath.Join(dy, "main"))) == sha256Hex(m2), "main est la Version du serveur")
	verify(bytes.Equal(read(dy+".metadata"), []byte{0, 0, 4, 0, 1, 0, 0, 0, 1, 0, 0, 0, 1, 0, 0, 0}), "00000001.metadata écrit (16 octets)")
	verify(strings.Join(namesIn(dy, "*"), ",") == filepath.Join(dy, "main"), "l'archive ne contient que main")

	// --- 3DS archives (ADR 0028) ---------------------------------------------------------
	t.Log("3DSA : jeu jamais lancé dans Azahar, version sur le serveur : rien n'est créé")
	reset()
	other := rom3DS(t, "Jeu a moi", 0x00040000000EC300)
	one, _ := PackArchive([]ArchiveFile{{"main", m2}})
	upload3ds("3DSA-00040000000EC300", one, nil)
	responses = []string{"Non"}
	run(other)
	verify(len(questions) == 1 && strings.Contains(questions[0], "Azahar"), "question qui explique de lancer le jeu une fois")
	_, err := os.Stat(azaharDir(0x00040000000EC300))
	verify(err != nil, "aucun dossier créé dans Azahar")
	_, err = os.Stat(azaharDir(0x00040000000EC300) + ".metadata")
	verify(err != nil, "aucun .metadata créé")

	t.Log("3DSA : jeu à plusieurs fichiers, tout le dossier part sous 3DSA-")
	reset()
	zelda := rom3DS(t, "Zelda (Europe)", 0x0004000000033500)
	dz := azaharDir(0x0004000000033500)
	meta := []byte{9, 9, 9, 9}
	write(t, dz+".metadata", meta)
	write(t, filepath.Join(dz, "main"), byteRange(1, 50))
	write(t, filepath.Join(dz, "sub", "extra.bin"), byteRange(60, 70))
	run(zelda)
	verify(played && len(questions) == 0, "Azahar lancé, aucune question")
	a1 := current("3DSA-0004000000033500")
	got, err := UnpackArchive(a1)
	verify(err == nil && len(got) == 2 && got[0].Path == "main" && bytes.Equal(got[0].Data, byteRange(1, 50)) &&
		got[1].Path == "sub/extra.bin" && bytes.Equal(got[1].Data, byteRange(60, 70)), "le serveur a main et sub/extra.bin")
	verify(len(a1) == 6*512, "archive : 2 en-têtes, 2 blocs de données, 2 blocs de fin")
	code, _ = api("GET", "/saves/3DS-0004000000033500", nil, nil)
	verify(code == 404, "jamais sous 3DS- hors des 8 Pokémon")
	_, o = api("GET", "/saves", nil, nil)
	verify(strings.Contains(string(o), `"nom": "Zelda (Europe)"`), "le serveur connaît le nom de la ROM")

	t.Log("3DSA : Récupération, chaque fichier écrit, le fichier en trop déplacé vers les copies")
	reset()
	a2, _ := PackArchive([]ArchiveFile{{"main", byteRange(2, 51)}, {"sub/b.bin", byteRange(80, 90)}})
	verify(upload3ds("3DSA-0004000000033500", a2, a1) == 200, "la 3DS envoie")
	run(zelda)
	verify(len(questions) == 0, "aucune question")
	verify(bytes.Equal(read(filepath.Join(dz, "main")), byteRange(2, 51)), "main est la Version de la 3DS")
	verify(bytes.Equal(read(filepath.Join(dz, "sub", "b.bin")), byteRange(80, 90)), "sub/b.bin écrit")
	verify(!exists(filepath.Join(dz, "sub", "extra.bin")), "sub/extra.bin n'est plus dans le dossier")
	tars := namesIn(filepath.Join(copies, "azahar"), "Zelda (Europe)-*.tar")
	verify(len(tars) == 1 && bytes.Equal(read(tars[0]), a1), "Copie de sécurité .tar de l'ancien dossier")
	verify(len(tars) == 1 && bytes.Equal(read(filepath.Join(strings.TrimSuffix(tars[0], ".tar"), "sub", "extra.bin")), byteRange(60, 70)),
		"sub/extra.bin déplacé à côté de la Copie de sécurité, jamais supprimé")
	verify(bytes.Equal(read(dz+".metadata"), meta), "00000001.metadata intact")
	verify(strings.Join(namesIn(filepath.Dir(dz), "*"), ",") == dz+","+dz+".metadata", "pas de fichier temporaire oublié")

	t.Log("3DSA : version endommagée sur le serveur : refusée, rien n'est écrit")
	reset()
	upload3ds("3DSA-0004000000033500", random(len(a2), 46), a2)
	responses = []string{"Non"}
	run(zelda)
	verify(len(questions) == 1 && strings.Contains(questions[0], "endommagée"), "question qui dit que la version est endommagée")
	verify(!played, "partie non lancée (réponse Non)")
	verify(bytes.Equal(read(filepath.Join(dz, "main")), byteRange(2, 51)) && bytes.Equal(read(filepath.Join(dz, "sub", "b.bin")), byteRange(80, 90)),
		"le dossier n'a pas changé")
	verify(len(namesIn(filepath.Join(copies, "azahar"), "Zelda (Europe)-*.tar")) == 1, "aucune nouvelle Copie de sécurité")

	t.Log("3DSA : Conflit, sans temps de jeu Pokémon")
	reset()
	write(t, filepath.Join(dz, "main"), byteRange(3, 52))
	upload3ds("3DSA-0004000000033500", a1, random(len(a2), 46))
	responses = []string{"Ne pas jouer"}
	run(zelda)
	verify(len(questions) == 1 && strings.Contains(questions[0], "Conflit sur Zelda (Europe)") && strings.Contains(questions[0], "modifiée le") &&
		!strings.Contains(questions[0], " h "), "question de Conflit avec la date du PC, sans temps de jeu")
	verify(bytes.Equal(read(filepath.Join(dz, "main")), byteRange(3, 52)), "le PC garde sa Sauvegarde")

	t.Log("3DSA : écriture coupée : le dossier mélangé n'est jamais envoyé, la Récupération est refaite sans question")
	reset()
	upload3ds("3DSA-0004000000033500", a1, current("3DSA-0004000000033500"))
	basesPath := filepath.Join(tmp, "cfg", "bases", "azahar.json")
	var bm map[string]string
	json.Unmarshal(read(basesPath), &bm)
	bm[cutKey("3DSA-0004000000033500")] = sha256Hex(a1) // a Download of a1 cut after main (main written, sub/ not yet)
	o, _ = json.Marshal(bm)
	write(t, basesPath, o)
	write(t, filepath.Join(dz, "main"), byteRange(1, 50))
	hz0, tars0 := len(history("3DSA-0004000000033500")), len(namesIn(filepath.Join(copies, "azahar"), "Zelda (Europe)-*.tar"))
	run(zelda)
	verify(played && len(questions) == 0, "aucune question, pas de Conflit")
	verify(len(history("3DSA-0004000000033500")) == hz0, "le dossier coupé n'est pas envoyé")
	back, _ := readArchiveDir(dz)
	ba, _ := PackArchive(back)
	verify(bytes.Equal(ba, a1), "le dossier est de nouveau la Version du serveur")
	verify(len(namesIn(filepath.Join(copies, "azahar"), "Zelda (Europe)-*.tar")) == tars0+1, "Copie de sécurité du dossier coupé")
	bm = nil // Unmarshal into a map keeps the keys that are gone
	json.Unmarshal(read(basesPath), &bm)
	verify(bm[cutKey("3DSA-0004000000033500")] == "" && bm["3DSA-0004000000033500"] == sha256Hex(a1), "marque retirée, Base = la Version")

	t.Log("3DSA : jeu désactivé (titres_3ds_off) : partie sans Synchronisation")
	reset()
	cfgOff := writeConfig(t, filepath.Join(tmp, "cfg-off", "config.json"), Config{URL: url, Token: "jeton-test", Copies: copies,
		Off3DS:    []string{"0004000000033500"},
		Emulators: map[string]*Emulator{"azahar": {Exe: "inutilise.exe", Saves: map[System]string{"3DS": filepath.Join(tmp, "azahar")}}}})
	hz := len(history("3DSA-0004000000033500"))
	realMain([]string{"run", "--config", cfgOff, zelda})
	verify(played && len(questions) == 0 && contains(notifications, "désactivé"), "Azahar lancé, notification « désactivé »")
	verify(len(history("3DSA-0004000000033500")) == hz, "rien n'est envoyé")

	// --- 3DS extdata (ADR 0031) ----------------------------------------------------------
	t.Log("3DSX : la partie synchronise aussi l'extdata du jeu, user/ seul")
	reset()
	kart := rom3DS(t, "Kart (Europe)", 0x0004000000ABCD00)
	dk := extdataDir("0000ABCD")
	untouched := []string{"metadata", "icon", filepath.Join("boss", "spot")} // never read or written
	for _, f := range untouched {
		write(t, filepath.Join(dk, f), []byte{7, 7})
	}
	write(t, filepath.Join(dk, "user", "a.bin"), byteRange(1, 40))
	write(t, filepath.Join(dk, "user", "sub", "b.bin"), byteRange(50, 60))
	run(kart)
	verify(played && len(questions) == 0, "Azahar lancé, aucune question")
	x1 := current("3DSX-0000ABCD")
	w1, _ := PackArchive([]ArchiveFile{{"a.bin", byteRange(1, 40)}, {"sub/b.bin", byteRange(50, 60)}})
	verify(bytes.Equal(x1, w1), "le serveur a l'archive de user/ seul, sous 3DSX-0000ABCD")
	_, o = api("GET", "/saves", nil, nil)
	verify(strings.Contains(string(o), `"nom": "Kart (Europe) (données)"`), "nom sur le serveur : celui du jeu + (données)")

	t.Log("3DSX : Récupération, Copie .tar, fichier en trop déplacé, metadata, icon et boss/ intacts")
	reset()
	x2, _ := PackArchive([]ArchiveFile{{"a.bin", byteRange(2, 41)}, {"c.bin", byteRange(90, 99)}})
	verify(upload3ds("3DSX-0000ABCD", x2, x1) == 200, "la 3DS envoie")
	run(kart)
	verify(len(questions) == 0, "aucune question")
	verify(bytes.Equal(read(filepath.Join(dk, "user", "a.bin")), byteRange(2, 41)) && bytes.Equal(read(filepath.Join(dk, "user", "c.bin")), byteRange(90, 99)),
		"user/ a la Version de la 3DS")
	verify(!exists(filepath.Join(dk, "user", "sub", "b.bin")), "sub/b.bin n'est plus dans user/")
	tars = namesIn(filepath.Join(copies, "azahar"), "Kart (Europe) (données)-*.tar")
	verify(len(tars) == 1 && bytes.Equal(read(tars[0]), x1), "Copie de sécurité .tar de l'ancien user/")
	verify(len(tars) == 1 && bytes.Equal(read(filepath.Join(strings.TrimSuffix(tars[0], ".tar"), "sub", "b.bin")), byteRange(50, 60)),
		"sub/b.bin déplacé à côté de la Copie de sécurité, jamais supprimé")
	for _, f := range untouched {
		verify(bytes.Equal(read(filepath.Join(dk, f)), []byte{7, 7}), f+" intact")
	}
	verify(strings.Join(namesIn(dk, "*"), ",") == strings.Join([]string{filepath.Join(dk, "boss"), filepath.Join(dk, "icon"), filepath.Join(dk, "metadata"), filepath.Join(dk, "user")}, ","),
		"pas de fichier temporaire oublié")
	run(kart)
	verify(len(history("3DSX-0000ABCD")) == 2 && len(questions) == 0, "partie suivante : déjà à jour, rien n'est envoyé")

	t.Log("3DSX : user/ absent, version sur le serveur : rien n'est créé, il faut lancer le jeu une fois")
	reset()
	dm := extdataDir("0000ABCF")
	upload3ds("3DSX-0000ABCF", x2, nil)
	sx, err := newSession(config)
	verify(err == nil, "session")
	_, err = sx.client("azahar").syncGame(&Game{System: N3DS, Key: "3DSX-0000ABCF", Name: "Extdata 0000ABCF", File: filepath.Join(dm, "user")}, false)
	verify(errors.Is(err, errNeverStarted) && !exists(dm), "Non synchronisé (lancer le jeu une fois dans Azahar), aucun dossier créé")

	t.Log("3DSX : jeu désactivé (titres_3ds_off) : son extdata ne part pas")
	reset()
	write(t, filepath.Join(dk, "user", "a.bin"), byteRange(3, 42))
	cfgOff = writeConfig(t, filepath.Join(tmp, "cfg-off", "config.json"), Config{URL: url, Token: "jeton-test", Copies: copies,
		Off3DS:    []string{"0004000000ABCD00"},
		Emulators: map[string]*Emulator{"azahar": {Exe: "inutilise.exe", Saves: map[System]string{"3DS": filepath.Join(tmp, "azahar")}}}})
	realMain([]string{"run", "--config", cfgOff, kart})
	verify(played && contains(notifications, "désactivé") && len(history("3DSX-0000ABCD")) == 2, "partie sans Synchronisation, rien n'est envoyé")

	t.Log("3DSX : jeu jumeau (Pokémon Y) : extdata lue dans l'exheader de la ROM ; archive plus grande, serveur = Base : Envoi sans question")
	reset()
	twin := rom3DSExt(t, "Kart Jumeau (Europe)", 0x0004000000ABCE00, 0xABCD) // titleLow >> 8 = ABCE, extdata = ABCD
	write(t, filepath.Join(dk, "user", "d.bin"), byteRange(10, 90))          // a new file: a bigger archive (ADR 0033)
	run(twin)
	x3, _ := PackArchive([]ArchiveFile{{"a.bin", byteRange(3, 42)}, {"c.bin", byteRange(90, 99)}, {"d.bin", byteRange(10, 90)}})
	verify(played && len(questions) == 0, "Azahar lancé, aucune question de Conflit")
	verify(len(history("3DSX-0000ABCD")) == 3 && bytes.Equal(current("3DSX-0000ABCD"), x3), "l'extdata du jumeau est envoyée sous 3DSX-0000ABCD")
	if got := romExtdataID(rom3DS(t, "Chiffree", 0x0004000000ABCE00), "0004000000ABCE00"); got != "0000ABCE" {
		t.Errorf("exheader chiffré : titleLow >> 8 attendu, obtenu %s", got)
	}

	// --- Blank Save = absent -------------------------------------------------------------------
	t.Log("Sauvegarde vierge (0xFF) sur le PC, Version sur le serveur : Récupération sans Conflit")
	reset()
	pearl := romDS(t, "Pokemon Perle", "APAF")
	write(t, sav("Pokemon Perle"), bytes.Repeat([]byte{0xFF}, 524288))
	pe := random(524288, 45)
	upload3ds("APAF", pe, nil)
	run(pearl)
	verify(len(questions) == 0, "aucune question de Conflit")
	verify(sha256Hex(read(sav("Pokemon Perle"))) == sha256Hex(pe), "le PC a la Version du serveur")
	verify(len(namesIn(filepath.Join(copies, "melonds"), "Pokemon Perle-*.sav")) == 1, "Copie de sécurité de la Sauvegarde vierge")

	t.Log("Sauvegarde vierge (0x00 + Trailer d'horloge), rien sur le serveur : rien n'est envoyé")
	reset()
	nameGold := "Pokemon - Version Or (France)"
	or := romZip(t, nameGold, nameGold+".gbc", gbHeader("POKEMON_GLDAAUF", 0x6FC6))
	write(t, filepath.Join(tmp, "gb", nameGold+".sav"), append(make([]byte, 32768), byteRange(1, 48)...))
	run(or)
	st, _ := api("GET", "/saves/GB-POKEMON_GLDAAUF-6FC6", nil, nil)
	verify(st == 404, "le serveur n'a rien reçu")
	verify(played, "mGBA lancé")

	t.Log("3DS : un main à 0x00 n'est pas une Sauvegarde vierge (il part)")
	reset()
	moon := rom3DS(t, "Pokemon Lune (Europe)", 0x0004000000175E00)
	write(t, filepath.Join(azaharDir(0x0004000000175E00), "main"), make([]byte, 1024))
	run(moon)
	st, _ = api("GET", "/saves/3DS-0004000000175E00", nil, nil)
	verify(st == 200, "le serveur a main")

	// --- Wrapped command, several emulators, launch ---------------------------------------
	t.Log("run --rom … -- <commande> : la commande quelconque est enveloppée")
	reset()
	v14 := byteRange(14, 213)
	play = func() { write(t, black, v14) } // before: v13 on the PC and on the server, In sync
	run("--rom", rom, "--", "lanceur.exe", "-rom", rom)
	verify(len(questions) == 0, "aucune question")
	verify(strings.Join(launchedCommand, "|") == "lanceur.exe|-rom|"+rom, "la commande donnée est lancée telle quelle")
	verify(sha256Hex(current("IRBF")) == sha256Hex(v14), "la Sauvegarde jouée part sur le serveur")

	t.Log("Deux émulateurs pour le même Système sans --emulator : erreur, rien n'est lancé")
	reset()
	double := writeConfig(t, filepath.Join(tmp, "cfg-double", "config.json"), Config{URL: url, Token: "jeton-test",
		Emulators: map[string]*Emulator{
			"melonds":  {Exe: "a.exe", Saves: map[System]string{"DS": saves}},
			"portable": {Profile: "melonds", Exe: "b.exe", Saves: map[System]string{"DS": filepath.Join(tmp, "saves-portable")}},
		}})
	responses = []string{"OK"}
	verify(realMain([]string{"run", "--config", double, rom}) == 1, "code de sortie 1")
	verify(len(questions) == 1 && strings.Contains(questions[0], "--emulator") && !played, "message qui demande --emulator")
	reset()
	write(t, filepath.Join(tmp, "saves-portable", "Pokemon Noire.sav"), v14)
	realMain([]string{"run", "--config", double, "--emulator", "portable", rom})
	verify(played && launchedCommand[0] == "b.exe", "--emulator choisit l'émulateur")
	verify(len(questions) == 0, "Client distinct : sa Base propre, sans Conflit")

	t.Log("launch : tous les jeux de l'émulateur avant et après, l'émulateur sans ROM")
	reset()
	savesL, romsL := filepath.Join(tmp, "saves-launch"), filepath.Join(tmp, "roms-launch")
	cfgL := writeConfig(t, filepath.Join(tmp, "cfg-launch", "config.json"), Config{URL: url, Token: "jeton-test",
		Emulators: map[string]*Emulator{"melonds": {Exe: "melon.exe", Saves: map[System]string{"DS": savesL}, Roms: map[System]string{"DS": romsL}}}})
	for name, code := range map[string]string{"Pokemon Diamant": "ADAF", "Pokemon HeartGold": "IPKF"} {
		o := make([]byte, 0x200)
		copy(o[0x0C:], code)
		write(t, filepath.Join(romsL, "sous-dossier", name+".nds"), o)
	}
	write(t, filepath.Join(romsL, "notes.txt"), []byte("pas une ROM"))
	diamond, hg := byteRange(40, 239), byteRange(41, 240)
	write(t, filepath.Join(savesL, "Pokemon Diamant.sav"), diamond)
	upload3ds("IPKF", hg, nil)
	diamond2 := byteRange(42, 241)
	play = func() {
		verify(sha256Hex(read(filepath.Join(savesL, "Pokemon HeartGold.sav"))) == sha256Hex(hg), "HeartGold récupéré avant la partie")
		verify(sha256Hex(current("ADAF")) == sha256Hex(diamond), "Diamant envoyé avant la partie")
		write(t, filepath.Join(savesL, "Pokemon Diamant.sav"), diamond2)
	}
	verify(realMain([]string{"launch", "--config", cfgL, "melonds"}) == 0, "code de sortie 0")
	verify(strings.Join(launchedCommand, "|") == "melon.exe", "melonDS lancé sans ROM")
	verify(sha256Hex(current("ADAF")) == sha256Hex(diamond2), "Diamant joué envoyé après la partie")
	verify(len(questions) == 0, "aucune question")

	// --- Profiles ------------------------------------------------------------------------------
	t.Log("RetroArch : dossier lu dans retroarch.cfg, .srm dans le sous-dossier du cœur, -L <cœur>")
	reset()
	ra := filepath.Join(tmp, "retroarch")
	write(t, filepath.Join(ra, "retroarch.cfg"), []byte("savefile_directory = \""+filepath.ToSlash(filepath.Join(tmp, "ra-saves"))+"\"\n"))
	cfgRA := writeConfig(t, filepath.Join(tmp, "cfg-ra", "config.json"), Config{URL: url, Token: "jeton-test",
		Emulators: map[string]*Emulator{"retroarch": {Exe: filepath.Join(ra, "retroarch.exe"), Cores: map[System]string{"GB": "gambatte_libretro.dll"}}}})
	yellow := filepath.Join(tmp, "roms-ra", "Pokemon Jaune.gb")
	write(t, yellow, gbHeader("POKEMON YELLOW", 0x1234))
	sj := random(32768, 50)
	upload3ds("GB-POKEMON_YELLOW-1234", sj, nil)
	realMain([]string{"run", "--config", cfgRA, yellow})
	verify(sha256Hex(read(filepath.Join(tmp, "ra-saves", "Gambatte", "Pokemon Jaune.srm"))) == sha256Hex(sj), "Version récupérée dans ra-saves/Gambatte/Pokemon Jaune.srm")
	verify(strings.Join(launchedCommand, "|") == filepath.Join(ra, "retroarch.exe")+"|-L|gambatte_libretro.dll|"+yellow, "RetroArch lancé avec le cœur et la ROM")
	verify(len(questions) == 0, "aucune question (pas d'état rechargé)")

	t.Log("mGBA autoload=1 : la commande coupe le rechargement (-C autoload=0), donc aucune question après une Récupération")
	reset()
	mg := filepath.Join(tmp, "mgba-auto")
	write(t, filepath.Join(mg, "portable.ini"), nil)
	write(t, filepath.Join(mg, "config.ini"), []byte("[ports.qt]\nautoload=1\n"))
	cfgA := writeConfig(t, filepath.Join(tmp, "cfg-auto", "config.json"), Config{URL: url, Token: "jeton-test",
		Emulators: map[string]*Emulator{"mgba": {Exe: filepath.Join(mg, "mGBA.exe"), Saves: map[System]string{"GBA": filepath.Join(tmp, "gba-auto")}}}})
	sapphire := filepath.Join(tmp, "roms-auto", "Pokemon Saphir.gba")
	write(t, sapphire, gbaHeader("AXPF"))
	upload3ds("GBA-AXPF", random(131072, 51), nil)
	realMain([]string{"run", "--config", cfgA, sapphire})
	verify(played && len(questions) == 0, "Récupération : pas de question, mGBA lancé")
	verify(strings.HasPrefix(strings.Join(launchedCommand, "|"), filepath.Join(mg, "mGBA.exe")+"|-C|autoload=0|"), "mGBA lancé avec -C autoload=0 : "+strings.Join(launchedCommand, "|"))

	t.Log("Émulateur personnalisé : commande avec {rom} et {sauvegardes} ; aucune sauvegarde après la partie : avertissement")
	reset()
	savesP := filepath.Join(tmp, "saves-perso")
	cfgP := writeConfig(t, filepath.Join(tmp, "cfg-perso", "config.json"), Config{URL: url, Token: "jeton-test",
		Emulators: map[string]*Emulator{"perso": {Exe: "perso.exe", Args: []string{"--batt={sauvegardes}", "{rom}"}, Extension: ".srm",
			Saves: map[System]string{"GBA": savesP}}}})
	ruby := filepath.Join(tmp, "roms-perso", "Pokemon Rubis.gba")
	write(t, ruby, gbaHeader("AXVF"))
	realMain([]string{"run", "--config", cfgP, ruby})
	verify(strings.Join(launchedCommand, "|") == "perso.exe|--batt="+savesP+"|"+ruby, "commande personnalisée")
	verify(contains(notifications, filepath.Join(savesP, "Pokemon Rubis.srm")), "avertissement : aucune sauvegarde après la partie")
	reset()
	play = func() { write(t, filepath.Join(savesP, "Pokemon Rubis.srm"), random(131072, 60)) }
	realMain([]string{"run", "--config", cfgP, ruby})
	verify(len(notifications) == 1 && strings.Contains(notifications[0], "Sauvegarde envoyée : Pokemon Rubis") &&
		sha256Hex(current("GBA-AXVF")) == sha256Hex(read(filepath.Join(savesP, "Pokemon Rubis.srm"))),
		"sauvegarde écrite pendant la partie : envoyée, une seule notification qui le dit : "+strings.Join(notifications, " / "))

	t.Logf("%d vérifications", checks)
}

// TestSRAM uses the same sizes as sram_size in 3ds/test/test_key.c (ADR 0010).
func TestSRAM(t *testing.T) {
	for _, c := range []struct {
		system     System
		size, sram int
	}{
		{"GB", 32816, 32768}, {"GB", 32812, 32768}, {"GB", 32768, 32768}, {"GBA", 131088, 131072},
		{"GB", 512, 512}, {"GBA", 528, 512}, {"GB", 560, 512}, {"GBA", 8208, 8192},
		{"GB", 1536, 1536}, {"GB", 48, 48}, {"DS", 524298, 524298},
	} {
		f := filepath.Join(t.TempDir(), "s.sav")
		write(t, f, make([]byte, c.size))
		l, err := readLocal(&Game{System: c.system, File: f}, nil)
		if err != nil || len(l.SRAM) != c.sram || len(l.Raw) != c.size {
			t.Errorf("%s %d : SRAM %d attendue (%v, %v)", c.system, c.size, c.sram, l, err)
		}
	}
}

// TestClassify maps network, server and file errors to a text for the user; global = one message for the pass.
func TestClassify(t *testing.T) {
	type tcase struct {
		err    error
		text   string
		global bool
	}
	transport := func(err error) error { return &neturl.Error{Op: "Get", URL: "https://x/saves", Err: err} }
	l := []tcase{
		{&httpError{"GET /saves", 401}, "Le serveur refuse ce code d'accès. Recopiez le code d'accès exact du serveur.", true},
		{&httpError{"GET /saves", 404}, "Cette adresse ne correspond pas à un serveur 3dssavesync. Vérifiez-la.", true},
		{&httpError{"PUT /saves/IRBF", 413}, "sauvegarde trop grosse pour le serveur", false},
		{&httpError{"PUT /saves/IRBF", 400}, "le serveur a refusé cette sauvegarde", false},
		{&httpError{"GET /saves", 502}, "Le serveur a rencontré une erreur.", true},
		{&httpError{"GET /saves", 418}, "Le serveur a répondu de façon inattendue.", true},
		{transport(&net.DNSError{Err: "no such host", Name: "x", IsNotFound: true}), "Serveur introuvable.", true},
		{transport(&net.OpError{Op: "dial", Net: "tcp", Err: os.NewSyscallError("connect", syscall.ECONNREFUSED)}), "Le serveur refuse la connexion", true},
		{transport(os.ErrDeadlineExceeded), "Le serveur ne répond pas. Vérifiez votre connexion Internet", true},
		{transport(io.ErrUnexpectedEOF), "Le serveur ne répond pas. Vérifiez votre connexion Internet", true},
		{transport(&tls.CertificateVerificationError{Err: x509.UnknownAuthorityError{}}), "Le certificat du serveur n'est pas valide.", true},
		{fmt.Errorf("copie de sécurité impossible : %w", &fs.PathError{Op: "write", Path: "c.sav", Err: syscall.ENOSPC}), "disque plein", false},
		{&fs.PathError{Op: "open", Path: "x/a.sav", Err: fs.ErrPermission}, "accès refusé à x/a.sav", false},
		{errors.New("jeu jamais lancé dans Azahar"), "jeu jamais lancé dans Azahar", false},
	}
	if runtime.GOOS == "windows" {
		l = append(l,
			tcase{&fs.PathError{Op: "open", Path: "a.sav", Err: syscall.Errno(32)}, "un autre programme utilise ce fichier. Fermez l'émulateur", false},
			tcase{&os.LinkError{Op: "rename", Old: "a.tmp", New: "a.sav", Err: syscall.Errno(112)}, "disque plein", false},
			tcase{transport(&net.OpError{Op: "dial", Net: "tcp", Err: os.NewSyscallError("connectex", syscall.Errno(10061))}), "Le serveur refuse la connexion", true})
	}
	for _, c := range l {
		if text, global := classify(c.err); !strings.Contains(text, c.text) || global != c.global {
			t.Errorf("%v : %q (global %v), attendu %q (global %v)", c.err, text, global, c.text, c.global)
		}
	}
	if errorText(nil) != "" {
		t.Error("sans erreur : texte vide attendu")
	}

	// Frontend that starts a game before the setup: no "The system cannot find the file specified".
	reset()
	realMain([]string{"run", "--config", filepath.Join(t.TempDir(), "absent", "config.json"), "x.nds"})
	if len(questions) != 1 || !strings.Contains(questions[0], "3dssavesync n'est pas encore configuré. Ouvrez « 3dssavesync »") ||
		!strings.Contains(questions[0], helpPage) {
		t.Errorf("configuration absente : %q", questions)
	}
}

// The English flag names are the documented ones; the French names of the first versions set the same value but stay
// out of the help.
func TestHiddenFlagAliases(t *testing.T) {
	fl := flag.NewFlagSet("setup", flag.ContinueOnError)
	text := fl.Bool("text", false, "text setup")
	yes := fl.Bool("yes", false, "no question")
	hiddenAliases(fl, map[string]string{"texte": "text", "oui": "yes"})
	var help strings.Builder
	fl.SetOutput(&help)
	if err := fl.Parse([]string{"--texte", "-yes", "rom"}); err != nil || !*text || !*yes || fl.Arg(0) != "rom" {
		t.Fatalf("--texte and -yes expected to set text and yes: %v %v %v %q", err, *text, *yes, fl.Args())
	}
	fl.Usage()
	if h := help.String(); !strings.Contains(h, "-text") || !strings.Contains(h, "-yes") || strings.Contains(h, "texte") ||
		strings.Contains(h, "oui") {
		t.Errorf("help with the English names only expected:\n%s", h)
	}
}

// Sync all: every game of every closed emulator, in one pass; a Conflict is listed, never asked nor replaced.
func TestSyncAll(t *testing.T) {
	tmp = t.TempDir()
	fakeHome(t)
	startTestServer(t)
	reset()
	saves, gba := filepath.Join(tmp, "saves"), filepath.Join(tmp, "gba")
	config := writeConfig(t, filepath.Join(tmp, "cfg", "config.json"), Config{
		URL: url, Token: "jeton-test", Copies: filepath.Join(tmp, "copies"),
		Emulators: map[string]*Emulator{
			"melonds": {Exe: "inutilise.exe", Roms: map[System]string{"DS": filepath.Join(tmp, "roms")}, Saves: map[System]string{"DS": saves}},
			"mgba":    {Exe: "inutilise.exe", Roms: map[System]string{"GBA": filepath.Join(tmp, "romsgba")}, Saves: map[System]string{"GBA": gba}},
		},
	})
	romDS(t, "Pokemon Noire", "IRBF")
	romDS(t, "Pokemon Blanche", "IRAF")
	write(t, filepath.Join(tmp, "romsgba", "Pokemon Emeraude.gba"), gbaHeader("BPEF"))
	black, white, emerald := filepath.Join(saves, "Pokemon Noire.sav"), filepath.Join(saves, "Pokemon Blanche.sav"), filepath.Join(gba, "Pokemon Emeraude.sav")
	write(t, black, random(0x8000, 1))        // only on the PC: uploaded
	upload3ds("IRAF", random(0x8000, 2), nil) // only on the server: downloaded
	write(t, emerald, random(0x8000, 3))      // both, different, no Base: Conflict
	upload3ds("GBA-BPEF", random(0x8000, 4), nil)

	text := syncAll(config)
	if !strings.Contains(text, "Envoyées : 1 · Récupérées : 1 · Déjà à jour : 0") || !strings.Contains(text, "Conflit sur Pokemon Emeraude") {
		t.Errorf("premier passage : %q", text)
	}
	if !bytes.Equal(current("IRBF"), read(black)) || !bytes.Equal(read(white), random(0x8000, 2)) {
		t.Error("Noire envoyée et Blanche récupérée attendues")
	}
	if !bytes.Equal(read(emerald), random(0x8000, 3)) || !bytes.Equal(current("GBA-BPEF"), random(0x8000, 4)) {
		t.Error("Conflit : rien ne doit être remplacé")
	}
	if len(questions) > 0 || len(notifications) > 0 {
		t.Errorf("aucune fenêtre ni notification attendue : %q %q", questions, notifications)
	}

	if text := syncAll(config); !strings.HasSuffix(text, "Envoyées : 0 · Récupérées : 0 · Déjà à jour : 2") {
		t.Errorf("deuxième passage : %q", text)
	}
	running = 1
	if text := syncAll(config); !strings.Contains(text, "l'émulateur est ouvert : inutilise.") || !strings.HasSuffix(text, "Déjà à jour : 0") {
		t.Errorf("émulateur ouvert : %q", text)
	}
	running = 0

	// A games folder not set is a setting, not a failure: Sync all says it, the automatic pass stays silent (the
	// games started from a frontend sync anyway; the settings page lists it).
	var cfg Config
	readJSON(config, &cfg)
	cfg.Emulators["sameboy"] = &Emulator{Exe: "inutilise.exe", Saves: map[System]string{"GB": saves}}
	writeJSON(config, &cfg, true)
	if text := syncAll(config); !strings.Contains(text, "dossier de jeux GB inconnu") {
		t.Errorf("Tout synchroniser sans dossier de jeux : %q", text)
	}
	if r := syncEmulators(config, nil); len(r.noFolder) != 1 || strings.Contains(autoSyncText(r), "dossier de jeux") { // the Conflict stays
		t.Errorf("synchro automatique sans dossier de jeux : %+v %q", r, autoSyncText(r))
	}
}

// TestSyncAllFolders: several games folders for one System (GB games in two folders), and two ROMs with one Key (an
// original next to a modified copy): the ROM already synced on this PC (roms.json) syncs, the other is skipped.
func TestSyncAllFolders(t *testing.T) {
	tmp = t.TempDir()
	fakeHome(t)
	startTestServer(t)
	reset()
	saves, gb := filepath.Join(tmp, "saves"), filepath.Join(tmp, "gb")
	both := filepath.Join(tmp, "romsgb") + "; " + filepath.Join(tmp, "romsgbc")
	config := writeConfig(t, filepath.Join(tmp, "cfg", "config.json"), Config{
		URL: url, Token: "jeton-test", Copies: filepath.Join(tmp, "copies"),
		Emulators: map[string]*Emulator{
			"melonds": {Exe: "inutilise.exe", Roms: map[System]string{"DS": filepath.Join(tmp, "roms")}, Saves: map[System]string{"DS": saves}},
			"mgba":    {Exe: "inutilise.exe", Roms: map[System]string{"GB": both}, Saves: map[System]string{"GB": gb}},
		},
	})
	write(t, filepath.Join(tmp, "romsgb", "Pokemon Rouge.gb"), gbHeader("POKEMON RED", 0x7AFC))
	write(t, filepath.Join(tmp, "romsgbc", "Pokemon Cristal.gbc"), gbHeader("PM_CRYSTAL", 0xF2E2))
	write(t, filepath.Join(gb, "Pokemon Rouge.sav"), random(0x8000, 1))
	write(t, filepath.Join(gb, "Pokemon Cristal.sav"), random(0x8000, 2))
	romDS(t, "Pokemon Blanche 2", "IRDF")
	copyROM := romDS(t, "Pokemon Blanche 2 (BGM x1)", "IRDF")
	write(t, filepath.Join(saves, "Pokemon Blanche 2.sav"), random(0x8000, 3))
	write(t, filepath.Join(saves, "Pokemon Blanche 2 (BGM x1).sav"), random(0x8000, 4))

	text := syncAll(config)
	if !strings.Contains(text, "Envoyées : 2 ·") || !strings.Contains(text, "contiennent le même jeu") {
		t.Errorf("sans ROM gardée : %q", text)
	}
	if !bytes.Equal(current("GB-POKEMON_RED-7AFC"), random(0x8000, 1)) || !bytes.Equal(current("GB-PM_CRYSTAL-F2E2"), random(0x8000, 2)) {
		t.Error("les jeux GB des deux dossiers doivent partir sur le serveur")
	}
	if len(history("IRDF")) != 0 {
		t.Error("deux ROM pour IRDF, aucune gardée : rien ne doit partir")
	}

	writeJSON(filepath.Join(tmp, "cfg", "roms.json"), map[string]string{"IRDF": copyROM}, true)
	if text := syncAll(config); !strings.Contains(text, "Envoyées : 1 ·") || strings.Contains(text, "contiennent le même jeu") {
		t.Errorf("avec la ROM gardée : %q", text)
	}
	if !bytes.Equal(current("IRDF"), random(0x8000, 4)) {
		t.Error("la Sauvegarde de la ROM gardée (BGM x1) doit partir, pas celle de l'originale")
	}
}

// TestServerChange: the fingerprint of the server next to the Bases (ADR 0032).
func TestServerChange(t *testing.T) {
	tmp = t.TempDir()
	reset()
	if a, b := (&Config{URL: " http://h:8765/ ", Token: "t"}).fingerprint(), (&Config{URL: "http://h:8765", Token: "t"}).fingerprint(); a != b || len(a) != 64 {
		t.Errorf("espaces et / final : %s %s", a, b)
	}
	if (&Config{URL: "http://h", Token: "t"}).fingerprint() == (&Config{URL: "http://h", Token: "u"}).fingerprint() {
		t.Error("un autre jeton doit donner une autre empreinte")
	}
	dir := filepath.Join(tmp, "cfg")
	session := func(name string) *Client {
		srv := httptest.NewServer(&Server{data: filepath.Join(tmp, name), token: "jeton-test"})
		t.Cleanup(srv.Close)
		url = srv.URL
		cfg := &Config{URL: srv.URL, Token: "jeton-test", Copies: filepath.Join(tmp, "copies")}
		return (&Session{cfg: cfg, dir: dir, remote: &remote{cfg: cfg, dir: dir, http: srv.Client()}}).client("mgba")
	}
	same, differs := &Game{System: "GBA", Key: "GBA-AAAA", Name: "Pareil", File: filepath.Join(tmp, "gba", "Pareil.sav")},
		&Game{System: "GBA", Key: "GBA-BBBB", Name: "Autre", File: filepath.Join(tmp, "gba", "Autre.sav")}
	write(t, same.File, random(0x8000, 1))
	write(t, differs.File, random(0x8000, 2))

	c := session("data1")
	write(t, c.basePath(), []byte(`{"GBA-AAAA": "`+sha256Hex(random(0x8000, 9))+`"}`)) // an older version: no fingerprint
	if b, err := c.bases(); err != nil || b["GBA-AAAA"] != sha256Hex(random(0x8000, 9)) || b[serverKey] != c.cfg.fingerprint() {
		t.Errorf("sans empreinte : Bases gardées, empreinte écrite attendues : %v %v", b, err)
	}
	os.Remove(c.basePath())
	for _, j := range []*Game{same, differs} {
		if _, err := c.syncGame(j, true); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := c.syncGame(same, true); err != nil || len(notifications) > 0 || len(questions) > 0 {
		t.Errorf("même serveur : rien à dire attendu : %v %q %q", err, notifications, questions)
	}
	if b, _ := c.bases(); b[differs.Key] != sha256Hex(random(0x8000, 2)) || b[serverKey] != c.cfg.fingerprint() {
		t.Errorf("même serveur : Bases gardées attendues : %v", b)
	}

	// Another server: Pareil has the same save there, Autre another one. Without the check, Autre (equal to its old
	// Base) would be To download, replaced without a question.
	c = session("data2")
	upload3ds(same.Key, random(0x8000, 1), nil)
	upload3ds(differs.Key, random(0x8000, 3), nil)
	if _, err := c.syncGame(same, true); err != nil || len(questions) > 0 {
		t.Errorf("même sauvegarde des deux côtés : À jour attendu : %v %q", err, questions)
	}
	if len(notifications) != 1 || !strings.Contains(notifications[0], "Le serveur a changé") {
		t.Errorf("un seul message attendu : %q", notifications)
	}
	if b, _ := c.bases(); b[differs.Key] != "" || b[same.Key] != sha256Hex(random(0x8000, 1)) || b[serverKey] != c.cfg.fingerprint() {
		t.Errorf("Bases retirées, nouvelle empreinte attendues : %v", b)
	}
	if _, err := c.syncGame(differs, false); err != nil || len(questions) != 1 || !strings.Contains(questions[0], "Conflit sur Autre") {
		t.Errorf("Conflit attendu : %v %q", err, questions)
	}
	if !bytes.Equal(read(differs.File), random(0x8000, 2)) || !bytes.Equal(current(differs.Key), random(0x8000, 3)) {
		t.Error("aucun transfert sans réponse attendu")
	}
	if len(notifications) != 1 {
		t.Errorf("message une seule fois par passage : %q", notifications)
	}
	if log := string(read(filepath.Join(dir, "3dssavesync.log"))); !strings.Contains(log, "serveur changé") || strings.Contains(log, "jeton-test") || strings.Contains(log, url) {
		t.Errorf("journal sans adresse ni jeton attendu : %q", log)
	}
}
