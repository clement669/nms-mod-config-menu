package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Ces tests vérifient ce qui dépend vraiment de Windows : le dialogue avec un
// fichier .bat et le remplacement d'un programme en cours d'exécution.

func TestMain(m *testing.M) {
	if strings.EqualFold(filepath.Base(os.Args[0]), "tee.exe") { // imite celui d'AMUMSS
		io.Copy(os.Stdout, os.Stdin)
		return
	}
	(&App{}).setLang("fr")
	os.Exit(m.Run())
}

const head = "@echo off\r\ncd /D \"%~dp0\"\r\necho ARGS %*\r\n" +
	"CHOICE /c:yn /m \" ??? Would you like to UPDATE AMUMSS version \"\r\nif ERRORLEVEL 2 echo UPDATE=N\r\n" +
	"CALL MODBUILDER\\run.bat 2>&1 | (MODBUILDER\\tee.exe)\r\n" +
	"echo. === PRESS ANY KEY to close this window ===\r\npause >nul\r\necho fini>fin.txt\r\n"

func runFake(t *testing.T, body string) (string, Job) {
	dir := filepath.Join(t.TempDir(), "Dossier avec espaces")
	os.MkdirAll(filepath.Join(dir, "MODBUILDER"), 0o755)
	me, _ := os.Executable()
	b, _ := os.ReadFile(me)
	os.WriteFile(filepath.Join(dir, "MODBUILDER", "tee.exe"), b, 0o755)
	os.WriteFile(filepath.Join(dir, "BUILDMOD.bat"), []byte(head), 0o644)
	os.WriteFile(filepath.Join(dir, "MODBUILDER", "run.bat"), []byte(strings.ReplaceAll(body, "\n", "\r\n")), 0o644)
	bl := &builder{}
	if err := bl.begin(dir); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 120; i++ {
		if j := bl.status(); j.Phase != "run" {
			t.Logf("%+v", j)
			return dir, j
		}
		time.Sleep(250 * time.Millisecond)
	}
	bl.cancel()
	t.Fatalf("toujours en cours : %+v", bl.status())
	return "", Job{}
}

func TestAmumss(t *testing.T) {
	dir, j := runFake(t, "@echo off\necho  ^>^>^> 'Starting to process script' #2/5 ['a\\+++B.lua'] at 0.6 sec\nstart \"x\" /MIN cmd /c exit\necho   ^>^>^>        AMUMSS v5.6.2.0w finished        ^<^<^<\necho       0 [ERROR] detected\n")
	if j.Phase != "ready" || j.Script != 2 || j.Total != 5 || j.Name != "+++B" {
		t.Fatalf("%+v", j)
	}
	if _, err := os.Stat(filepath.Join(dir, "fin.txt")); err != nil {
		t.Fatal("la pause finale n'a pas été passée")
	}
}

func TestAmumssQuestion(t *testing.T) {
	_, j := runFake(t, "@echo off\nCHOICE /c:yn /m \" ??? install .NET\"\necho reponse %ERRORLEVEL%>rep.txt\n")
	if j.Phase != "error" || j.Error != T("rb_question") {
		t.Fatalf("%+v", j)
	}
}

func TestAmumssPause(t *testing.T) {
	_, j := runFake(t, "@echo off\necho Bad Path\npause\nexit\n")
	if j.Phase != "error" || !strings.Contains(strings.Join(j.Details, "|"), "Bad Path") {
		t.Fatalf("%+v", j)
	}
}

func TestUpdateSelf(t *testing.T) {
	if os.Getenv("NMSC_SELF") == "" { // se remplace depuis une copie, jamais le vrai test
		me, _ := os.Executable()
		b, _ := os.ReadFile(me)
		exe := filepath.Join(t.TempDir(), "Outil été.exe")
		os.WriteFile(exe, b, 0o755)
		c := exec.Command(exe, "-test.run=TestUpdateSelf", "-test.v")
		c.Env = append(os.Environ(), "NMSC_SELF=1")
		o, err := c.CombinedOutput()
		t.Log(string(o))
		if err != nil {
			t.Fatal(err)
		}
		n, _ := os.ReadFile(exe)
		if !bytes.HasSuffix(n, []byte("NOUVEAU")) {
			t.Fatal("exécutable non remplacé")
		}
		return
	}
	me, _ := os.Executable()
	b, _ := os.ReadFile(me)
	b = append(b, "NOUVEAU"...)
	h := sha256.Sum256(b)
	var s *httptest.Server
	s = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/latest") {
			json.NewEncoder(w).Encode(map[string]any{"tag_name": "v99.0.0", "assets": []any{map[string]any{"name": "x.exe", "size": len(b),
				"digest": "sha256:" + hex.EncodeToString(h[:]), "browser_download_url": s.URL + "/" + repo + "/releases/download/v99.0.0/x.exe"}}})
			return
		}
		w.Write(b)
	}))
	defer s.Close()
	apiBase, dlBase = s.URL, s.URL
	rel, err := latest()
	if err != nil || !rel.Newer {
		t.Fatal(rel, err)
	}
	exe, err := rel.install()
	if err != nil {
		t.Fatal(err)
	}
	if o, err := exec.Command(exe, "-test.run=^$").CombinedOutput(); err != nil {
		t.Fatal("la nouvelle version ne démarre pas", string(o), err)
	}
}
