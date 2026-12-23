package main

import (
	"bytes"
	"crypto/rand"
	"embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	neturl "net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

//go:embed ui
var ui embed.FS

func main() {
	a := &App{data: dataDir()}
	a.setLang("") // langue de Windows, avant de lire les réglages de l'outil
	if err := os.MkdirAll(a.data, 0o755); err != nil {
		fatal(T("f_start", "e", err.Error()))
		return
	}
	a.load()
	if !isGame(a.cfg.Game) {
		a.cfg.Game = findGame()
	}
	if !isAmumss(a.cfg.Amumss) {
		a.cfg.Amumss = findAmumss()
	}
	a.saveCfg()

	addr := "127.0.0.1:0"
	if p := os.Getenv("NMSC_PORT"); p != "" {
		addr = "127.0.0.1:" + p
	}
	resume := os.Getenv("NMSC_RESUME") != ""
	ln, err := net.Listen("tcp", addr)
	for i := 0; err != nil && resume && i < 60; i++ { // l'ancienne version libère le port
		time.Sleep(250 * time.Millisecond)
		ln, err = net.Listen("tcp", addr)
	}
	if err != nil {
		fatal(T("f_start", "e", err.Error()))
		return
	}
	tb := make([]byte, 24)
	rand.Read(tb)
	tok := hex.EncodeToString(tb)
	if t := os.Getenv("NMSC_TOKEN"); t != "" {
		tok = t
	}
	host := ln.Addr().String()
	go cleanOld()
	restart := make(chan string, 1)
	var rel *Release

	var mu sync.Mutex
	var live int
	var lmu sync.Mutex
	lastSeen := time.Now().Add(45 * time.Second)

	mux := http.NewServeMux()
	static := func(path, file, typ string) {
		mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
			b, _ := ui.ReadFile("ui/" + file)
			w.Header().Set("Content-Type", typ)
			w.Write(b)
		})
	}
	static("/app.css", "app.css", "text/css; charset=utf-8")
	static("/lenis.js", "lenis.min.js", "text/javascript; charset=utf-8")
	static("/app.js", "app.js", "text/javascript; charset=utf-8")
	static("/display.woff2", "red-hat-display-latin-wght-normal.woff2", "font/woff2")
	static("/text.woff2", "red-hat-text-latin-wght-normal.woff2", "font/woff2")
	for _, n := range []string{"pointeur", "pointeur-lien", "pointeur-clic"} {
		static("/"+n+".svg", n+".svg", "image/svg+xml")
	}
	static("/icon.svg", "icon.svg", "image/svg+xml")
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" || r.URL.Query().Get("t") != tok {
			http.NotFound(w, r)
			return
		}
		b, _ := ui.ReadFile("ui/index.html")
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		mu.Lock()
		th := a.cfg.Theme
		mu.Unlock()
		w.Write(bytes.Replace(b, []byte("<html "), []byte(`<html data-theme="`+th+`" `), 1))
	})
	mux.HandleFunc("/live", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("t") != tok {
			http.NotFound(w, r)
			return
		}
		lmu.Lock()
		live++
		lmu.Unlock()
		defer func() { lmu.Lock(); live--; lastSeen = time.Now(); lmu.Unlock() }()
		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Cache-Control", "no-store")
		f := w.(http.Flusher)
		for {
			fmt.Fprintf(w, "data: %v\n\n", gameRunning())
			f.Flush()
			select {
			case <-r.Context().Done():
				return
			case <-time.After(3 * time.Second):
			}
		}
	})
	type req struct {
		Changes          []Change
		ID, Game, Amumss string
		Enabled          bool
		Folders          []string
		Name, Color      string
	}
	network := map[string]bool{"version": true, "update": true, "texts": true} // sans verrou
	api := func(name string, fn func(q req) (any, error)) {
		mux.HandleFunc("/api/"+name, func(w http.ResponseWriter, r *http.Request) {
			if r.Method != "POST" || r.Header.Get("X-Token") != tok {
				http.NotFound(w, r)
				return
			}
			var q req
			if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&q); err != nil {
				http.Error(w, "bad request", 400)
				return
			}
			if !network[name] {
				mu.Lock()
				defer mu.Unlock()
			}
			res, err := fn(q)
			w.Header().Set("Content-Type", "application/json")
			if err != nil {
				w.WriteHeader(409)
				e := map[string]any{"error": err.Error()}
				if !network[name] {
					e["state"] = a.rescan()
				}
				res = e
			}
			json.NewEncoder(w).Encode(res)
		})
	}
	ok := func(err error, extra map[string]any) (any, error) {
		if err != nil {
			return nil, err
		}
		m := map[string]any{"state": a.rescan()}
		for k, v := range extra {
			m[k] = v
		}
		return m, nil
	}
	api("state", func(q req) (any, error) { return ok(nil, nil) })
	api("save", func(q req) (any, error) {
		if a.cur == nil {
			return nil, errChanged()
		}
		b, err := a.save(q.Changes)
		return ok(err, map[string]any{"build": b})
	})
	api("toggle", func(q req) (any, error) { return ok(a.toggle(q.ID, q.Enabled), nil) })
	api("keep", func(q req) (any, error) { return ok(a.keep(q.ID, q.Enabled), nil) })
	api("reapply", func(q req) (any, error) {
		b, n, err := a.reapply(!q.Enabled)
		return ok(err, map[string]any{"build": b, "skipped": n})
	})
	api("allon", func(q req) (any, error) { return ok(a.allOn(), nil) })
	api("lang", func(q req) (any, error) {
		if q.ID != "" {
			a.cfg.Lang = q.ID
			a.setLang(q.ID)
			if err := a.saveCfg(); err != nil {
				return nil, explain(err, "config.json")
			}
		}
		return ok(nil, map[string]any{"lang": a.lang, "langs": langNames(), "ui": texts.Load().UI, "folded": a.cfg.Folded, "plain": a.cfg.PlainCursor, "version": version})
	})
	api("fold", func(q req) (any, error) {
		a.cfg.Folded = q.Enabled
		return map[string]any{}, a.saveCfg()
	})
	api("theme", func(q req) (any, error) {
		if a.cfg.Theme = ""; q.Name == "light" || q.Name == "dark" {
			a.cfg.Theme = q.Name
		}
		return map[string]any{}, a.saveCfg()
	})
	api("cursor", func(q req) (any, error) {
		a.cfg.PlainCursor = !q.Enabled
		return map[string]any{}, a.saveCfg()
	})
	api("profile", func(q req) (any, error) {
		b, err := a.switchTo(q.ID)
		return ok(err, map[string]any{"build": b})
	})
	api("profilenew", func(q req) (any, error) {
		b, err := a.newProfile(q.Name, q.Enabled)
		return ok(err, map[string]any{"build": b})
	})
	api("profileedit", func(q req) (any, error) { return ok(a.editProfile(q.ID, q.Name, q.Color), nil) })
	api("profiledel", func(q req) (any, error) { return ok(a.deleteProfile(q.ID), nil) })
	api("profileexport", func(q req) (any, error) { return a.exportProfile(q.ID) })
	api("profileimport", func(q req) (any, error) {
		p, err := a.importProfile(q.Name)
		if err != nil {
			return nil, err
		}
		return ok(nil, map[string]any{"name": p.Name})
	})
	api("diag", func(q req) (any, error) {
		switch q.Name {
		case "start":
			return ok(a.diagStart(), nil)
		case "answer":
			return ok(a.diagAnswer(q.Enabled), nil)
		}
		return ok(a.diagEnd(q.Enabled), nil)
	})
	api("infos", func(q req) (any, error) { return ok(a.prepare(q.ID, q.Name == "open"), nil) })
	api("prefer", func(q req) (any, error) { return ok(a.prefer(q.ID, q.Folders), nil) })
	api("gift", func(q req) (any, error) {
		switch q.Name {
		case "add":
			return ok(a.installGift(), nil)
		case "del":
			return ok(a.removeGift(), nil)
		}
		a.cfg.NoGift = true
		return ok(a.saveCfg(), nil)
	})
	api("gameseen", func(q req) (any, error) {
		a.cfg.GameStamp = a.gameStamp()
		return ok(a.saveCfg(), nil)
	})
	api("web", func(q req) (any, error) {
		if a.cur == nil {
			return nil, errChanged()
		}
		if p := a.cur.params[q.ID]; p != nil && p.Doc != "" {
			return map[string]any{}, openURL("https://translate.google.com/?op=translate&sl=" + p.Doc + "&tl=" + a.lang + "&text=" + neturl.QueryEscape(p.Help+"\n"+p.Warn))
		}
		if q.Name == "guide" {
			return map[string]any{}, openURL(a.guideURL())
		}
		if q.Name == "report" {
			return map[string]any{}, openURL(a.report())
		}
		for _, m := range a.cur.Mods {
			if m.ID == q.ID {
				if q.Name == "document" {
					return map[string]any{}, openURL(a.suggest(m))
				}
				return map[string]any{}, openURL(nexusURL(m))
			}
		}
		return nil, errChanged()
	})
	api("texts", func(q req) (any, error) {
		// Hors du verrou : le réseau peut être lent.
		changed := a.fetchTexts(q.Name)
		mu.Lock()
		defer mu.Unlock()
		if changed {
			a.markOnline()
			a.setLang(a.lang)
			a.rescan()
		}
		return map[string]any{"changed": changed}, nil
	})
	api("backups", func(q req) (any, error) { return a.backups(), nil })
	api("restore", func(q req) (any, error) { return ok(a.restore(q.ID), nil) })
	api("paths", func(q req) (any, error) {
		g, m := strings.Trim(strings.TrimSpace(q.Game), `"`), strings.Trim(strings.TrimSpace(q.Amumss), `"`)
		if !isGame(g) {
			return nil, errors.New(T("e_badgame"))
		}
		if m != "" && !isAmumss(m) {
			return nil, errors.New(T("e_badamumss"))
		}
		a.cfg.Game, a.cfg.Amumss = filepath.Clean(g), m
		return ok(a.saveCfg(), nil)
	})
	api("open", func(q req) (any, error) {
		d := ""
		switch q.ID {
		case "mods":
			d = a.modsDir()
		case "copies":
			d = filepath.Join(a.data, "copies")
			os.MkdirAll(d, 0o755)
		case "amumss":
			d = a.cfg.Amumss
		default:
			if a.cur != nil {
				for _, m := range a.cur.Mods {
					if m.ID == q.ID {
						d = m.dir
					}
				}
			}
		}
		if d == "" {
			return nil, errors.New(T("e_nofolder"))
		}
		return map[string]any{}, openFolder(d)
	})
	api("build", func(q req) (any, error) {
		if !isAmumss(a.cfg.Amumss) {
			return nil, errors.New(T("e_noamumss"))
		}
		return map[string]any{}, runBuild(a.cfg.Amumss)
	})
	api("make", func(q req) (any, error) {
		if !isAmumss(a.cfg.Amumss) {
			return nil, errors.New(T("e_noamumss"))
		}
		return map[string]any{}, a.bld.begin(a.cfg.Amumss)
	})
	api("makestatus", func(q req) (any, error) {
		j := a.bld.status()
		if j.Phase == "ready" {
			m, err := a.built()
			if err != nil {
				return nil, err
			}
			j.Mods = m
		}
		return j, nil
	})
	api("makestop", func(q req) (any, error) { a.bld.cancel(); a.bld.reset(); return map[string]any{}, nil })
	api("makeinstall", func(q req) (any, error) {
		err := a.installBuilt(q.Folders)
		if err == nil {
			a.bld.reset()
		}
		return ok(err, nil)
	})
	api("play", func(q req) (any, error) { return map[string]any{}, openURL("steam://rungameid/275850") })

	api("version", func(q req) (any, error) {
		r, err := latest()
		if err != nil {
			return nil, err
		}
		rel = r
		return map[string]any{"current": version, "latest": rel}, nil
	})
	api("update", func(q req) (any, error) {
		if rel == nil || !rel.Newer {
			return nil, errors.New(T("u_none"))
		}
		exe, err := rel.install()
		if err != nil {
			return nil, err
		}
		restart <- exe
		return map[string]any{}, nil
	})

	h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Host != host {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Security-Policy", "default-src 'self'; style-src 'self' 'unsafe-inline'; frame-ancestors 'none'")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		mux.ServeHTTP(w, r)
	})
	srv := &http.Server{Handler: h}
	go srv.Serve(ln)
	url := "http://" + host + "/?t=" + tok
	own := os.Getenv("NMSC_NOOPEN") == "" && hasWebView()
	if v := os.Getenv("NMSC_RESUME"); v != "" && v != "window" {
		own = false // mise à jour depuis une ancienne version : sa fenêtre Edge est déjà ouverte
	}
	if own {
		live = 1 // la fenêtre décide elle-même de la fin
	} else if resume {
		lastSeen = time.Now().Add(45 * time.Second)
	} else if os.Getenv("NMSC_NOOPEN") == "" {
		if err := openEdge(url, filepath.Join(a.data, "fenetre")); err != nil {
			fatal(T("f_start", "e", err.Error()))
			return
		}
	} else {
		fmt.Println(url)
		lastSeen = time.Now().Add(time.Hour)
	}
	stop := func() {
		a.bld.cancel()
		mu.Lock()
	}
	// L'outil se ferme quand sa fenêtre n'est plus ouverte.
	wait := func() {
		for {
			select {
			case exe := <-restart:
				a.bld.cancel()
				resumed := "1"
				if own {
					resumed = "window"
				}
				time.Sleep(400 * time.Millisecond) // laisse partir la réponse
				srv.Close()
				c := exec.Command(exe)
				c.Env = append(os.Environ(), "NMSC_RESUME="+resumed, "NMSC_PORT="+host[strings.LastIndex(host, ":")+1:], "NMSC_TOKEN="+tok)
				if err := c.Start(); err != nil {
					fatal(T("upd_done_p"))
				}
				if own {
					closeWindow()
				}
				return
			case <-time.After(time.Second):
			}
			lmu.Lock()
			done := live == 0 && time.Since(lastSeen) > 6*time.Second
			lmu.Unlock()
			if done {
				stop()
				return
			}
		}
	}
	if !own {
		wait()
		return
	}
	go wait()
	runWindow(url, filepath.Join(a.data, "fenetre2"), a.cfg.Win, func(p WinPos) {
		mu.Lock()
		a.cfg.Win = p
		a.saveCfg()
		mu.Unlock()
	})
	stop()
}

func (a *App) rescan() *State { a.cur = a.scan(); return a.cur }

func isDir(p string) bool { s, e := os.Stat(p); return e == nil && s.IsDir() }
func isGame(p string) bool {
	return p != "" && isDir(filepath.Join(p, "GAMEDATA")) && isDir(filepath.Join(p, "Binaries"))
}
func isAmumss(p string) bool {
	if p == "" {
		return false
	}
	_, e := os.Stat(filepath.Join(p, "BUILDMOD.bat"))
	return e == nil && isDir(filepath.Join(p, "ModScript"))
}
