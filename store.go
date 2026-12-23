package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
	"time"
)

type App struct {
	data string
	cfg  struct {
		Game, Amumss, Lang string
		Folded             bool // liste des mods sans réglage repliée
		PlainCursor        bool // pointeur de Windows
		GameStamp          string
		Theme              string // "", light ou dark
		NoGift             bool
		Win                WinPos
	}
	bld       builder
	prof      Profiles
	diag      Diag
	nexus     map[string]int
	docs      map[string]ModDoc
	origin    map[string]decompiled
	clash     clashCache
	switching string // profil quitté, pendant un changement
	want      Choice
	own       bool // la lecture en cours suit une écriture de l'outil
	st        struct{ Orig map[string]string }
	d         dict
	lang      string

	dirty bool
	cur   *State
}

// WinPos est la taille de la fenêtre, mesurée à 100 %.
type WinPos struct {
	W, H int
	Max  bool
}

type Backup struct {
	ID    string   `json:"id"`
	When  string   `json:"when"`
	Title string   `json:"title"`
	Lines []string `json:"lines"`
	Files []string `json:"files"`
	From  string   `json:"from,omitempty"` // profil quitté par ce changement
	New   []string `json:"new"`            // fichiers qui n'existaient pas avant
}

func (a *App) load() {
	if b, err := os.ReadFile(filepath.Join(a.data, "config.json")); err == nil {
		json.Unmarshal(b, &a.cfg)
	}
	if b, err := os.ReadFile(filepath.Join(a.data, "origine.json")); err == nil {
		json.Unmarshal(b, &a.st.Orig)
	}
	a.loadChoices()
	a.setLang(a.cfg.Lang)
	a.loadProfiles()
	a.loadDiag()
	if a.st.Orig == nil {
		a.st.Orig = map[string]string{}
	}
}

func (a *App) saveCfg() error {
	b, _ := json.MarshalIndent(a.cfg, "", "  ")
	return os.WriteFile(filepath.Join(a.data, "config.json"), b, 0o644)
}

func (a *App) saveState() {
	if a.dirty {
		b, _ := json.MarshalIndent(a.st.Orig, "", " ")
		os.WriteFile(filepath.Join(a.data, "origine.json"), b, 0o644)
		a.dirty = false
	}
}

func errRunning() error { return errors.New(T("e_running")) }
func errChanged() error { return errors.New(T("e_changed")) }

func explain(err error, p string) error {
	if errors.Is(err, os.ErrPermission) {
		return errors.New(T("e_perm", "f", filepath.Base(p)))
	}
	return errors.New(T("e_write", "f", filepath.Base(p), "e", err.Error()))
}

// commit copie d'abord tous les fichiers, puis écrit. En cas d'échec, il remet
// les originaux. L'écriture se fait sur place pour garder les liens de Vortex.
// Un contenu nil efface le fichier.
func (a *App) commit(title string, lines []string, files map[string][]byte) error {
	id := time.Now().Format("2006-01-02_15-04-05.000")
	dir := filepath.Join(a.data, "copies", id)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return explain(err, dir)
	}
	bk := Backup{ID: id, When: time.Now().Format(time.RFC3339), Title: title, Lines: lines, From: a.switching}
	for p := range files {
		bk.Files = append(bk.Files, p)
	}
	sort.Strings(bk.Files)
	old := map[string][]byte{}
	for i, p := range bk.Files {
		b, err := os.ReadFile(p)
		if errors.Is(err, os.ErrNotExist) {
			bk.New = append(bk.New, p)
			old[p] = nil
			continue
		}
		if err != nil {
			return explain(err, p)
		}
		old[p] = b
		if err := os.WriteFile(filepath.Join(dir, fmt.Sprint(i)), b, 0o644); err != nil {
			return explain(err, dir)
		}
	}
	mb, _ := json.MarshalIndent(bk, "", " ")
	if err := os.WriteFile(filepath.Join(dir, "copie.json"), mb, 0o644); err != nil {
		return explain(err, dir)
	}
	for i, p := range bk.Files {
		err := a.put(p, files[p])
		if err == nil && files[p] != nil {
			if chk, e := os.ReadFile(p); e != nil || !bytes.Equal(chk, files[p]) {
				err = errors.New("read-back mismatch")
			}
		}
		if err != nil {
			for _, q := range bk.Files[:i+1] {
				a.put(q, old[q])
			}
			return explain(err, p)
		}
	}
	a.prune()
	return nil
}

func (a *App) put(p string, b []byte) error {
	_, err := os.Stat(p)
	missing := errors.Is(err, os.ErrNotExist)
	if b == nil {
		if missing {
			return nil
		}
		if err := os.Remove(p); err != nil {
			return err
		}
		// Remove échoue sur un dossier non vide : on ne retire que les dossiers vidés.
		for d := filepath.Dir(p); d != a.modsDir() && a.allowed(d) && os.Remove(d) == nil; d = filepath.Dir(d) {
		}
		return nil
	}
	if missing {
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			return err
		}
		return os.WriteFile(p, b, 0o644)
	}
	return writeInPlace(p, b)
}

func writeInPlace(p string, b []byte) error {
	f, err := os.OpenFile(p, os.O_WRONLY, 0)
	if err != nil {
		return err
	}
	if _, err = f.WriteAt(b, 0); err == nil {
		err = f.Truncate(int64(len(b)))
	}
	if e := f.Sync(); err == nil {
		err = e
	}
	if e := f.Close(); err == nil {
		err = e
	}
	return err
}

func (a *App) prune() {
	l := a.backups()
	for i := 60; i < len(l); i++ {
		os.RemoveAll(filepath.Join(a.data, "copies", l[i].ID))
	}
}

func (a *App) backups() []Backup {
	r := []Backup{}
	es, _ := os.ReadDir(filepath.Join(a.data, "copies"))
	for _, e := range es {
		var b Backup
		if j, err := os.ReadFile(filepath.Join(a.data, "copies", e.Name(), "copie.json")); err == nil && json.Unmarshal(j, &b) == nil && b.ID == e.Name() {
			r = append(r, b)
		}
	}
	sort.Slice(r, func(i, j int) bool { return r[i].ID > r[j].ID })
	return r
}

func (a *App) restore(id string) error {
	if gameRunning() {
		return errRunning()
	}
	for _, b := range a.backups() {
		if b.ID != id {
			continue
		}
		files := map[string][]byte{}
		for i, p := range b.Files {
			if !a.allowed(p) {
				return errors.New(T("e_outside", "f", filepath.Base(p)))
			}
			if slices.Contains(b.New, p) {
				files[p] = nil
				continue
			}
			c, err := os.ReadFile(filepath.Join(a.data, "copies", id, fmt.Sprint(i)))
			if err != nil {
				return explain(err, p)
			}
			files[p] = c
		}
		before := a.rescan()
		if b.From != "" && a.profile(b.From) != nil {
			a.switching = a.prof.Active
		}
		if err := a.commit(T("bk_restore"), []string{T("bk_restore_l", "t", b.Title)}, files); err != nil {
			a.switching = ""
			return err
		}
		if a.switching != "" {
			a.switching, a.prof.Active = "", b.From
			a.saveProfiles()
		}
		a.afterOwn(before)
		return nil
	}
	return errors.New(T("e_nobackup"))
}

func (a *App) allowed(p string) bool {
	for _, r := range []string{a.modsDir(), a.settingsFile(), filepath.Join(a.cfg.Amumss, "ModScript")} {
		if rel, err := filepath.Rel(r, p); err == nil && !strings.HasPrefix(rel, "..") && !filepath.IsAbs(rel) {
			return true
		}
	}
	return false
}

type Change struct{ ID, Value string }

// save écrit les réglages. Le booléen dit si un build AMUMSS est nécessaire.
func (a *App) save(ch []Change) (bool, error) { return a.saveWith(ch, "", nil, nil) }

// saveWith écrit aussi d'autres fichiers dans la même opération.
func (a *App) saveWith(ch []Change, title string, lines []string, files map[string][]byte) (bool, error) {
	if gameRunning() {
		return false, errRunning()
	}
	type edit struct {
		s, e int
		v    string
	}
	edits, shas := map[string][]edit{}, map[string]string{}
	build := false
	titles := map[string]bool{}
	for _, c := range ch {
		p := a.cur.params[c.ID]
		if p == nil {
			return false, errChanged()
		}
		v, err := checkValue(p, c.Value)
		if err != nil {
			return false, err
		}
		if v == p.Value {
			continue
		}
		for _, m := range a.cur.Mods {
			if strings.HasPrefix(c.ID, m.ID+"-") {
				titles[m.Name] = true
			}
		}
		lines = append(lines, T("bk_line", "g", p.Group, "l", p.Label, "a", showP(p, v), "b", showP(p, p.Value)))
		edits[p.path] = append(edits[p.path], edit{p.start, p.end, v})
		shas[p.path] = p.sha
		build = build || p.Source == "lua"
		for _, t := range p.twins {
			tv, err := checkValue(t, v)
			if err != nil {
				tv, err = checkValue(t, strings.TrimSuffix(strings.TrimRight(v, "0"), "."))
			}
			if err != nil {
				return false, err
			}
			edits[t.path] = append(edits[t.path], edit{t.start, t.end, tv})
			shas[t.path] = t.sha
		}
	}
	if files == nil {
		files = map[string][]byte{}
	}
	if len(edits)+len(files) == 0 {
		return false, a.saveChoices()
	}
	for p, es := range edits {
		b, err := os.ReadFile(p)
		if err != nil {
			return false, explain(err, p)
		}
		if sum(b) != shas[p] {
			return false, errChanged()
		}
		sort.Slice(es, func(i, j int) bool { return es[i].s > es[j].s })
		for _, e := range es {
			b = append(b[:e.s:e.s], append([]byte(e.v), b[e.e:]...)...)
		}
		files[p] = b
	}
	var ts []string
	for t := range titles {
		ts = append(ts, t)
	}
	sort.Strings(ts)
	if title == "" {
		title = strings.Join(ts, ", ")
	}
	if err := a.commit(title, lines, files); err != nil {
		return false, err
	}
	for _, c := range ch {
		p := a.cur.params[c.ID]
		if v, err := checkValue(p, c.Value); err == nil && v != p.Value {
			a.remember(p, v)
		}
	}
	return build, a.saveChoices()
}

func showP(p *Param, v string) string {
	if p.Neg {
		v = strings.TrimPrefix(v, "-")
	}
	return show(v)
}

func show(v string) string {
	switch strings.ToLower(v) {
	case "true":
		return T("v_on")
	case "false":
		return T("v_off")
	case "":
		return T("v_empty")
	}
	if strings.Contains(v, ".") && numRe.MatchString(v) {
		v = strings.TrimSuffix(strings.TrimRight(v, "0"), ".")
	}
	return v
}

var onRe = regexp.MustCompile(`(<Property name="Enabled(?:VR)?" value=")(?:true|false)"`)

// setEnabled change l'état d'un mod dans la liste du jeu.
func setEnabled(b []byte, folder string, on bool) ([]byte, bool) {
	for _, x := range entryRe.FindAllSubmatchIndex(b, -1) {
		if !strings.EqualFold(unxml(string(b[x[2]:x[3]])), folder) {
			continue
		}
		end := x[1]
		if i := bytes.Index(b[x[1]:], []byte("\n\t\t</Property>")); i >= 0 {
			end += i
		}
		seg := onRe.ReplaceAll(b[x[0]:end], []byte(fmt.Sprintf(`${1}%v"`, on)))
		return append(append(append([]byte{}, b[:x[0]]...), seg...), b[end:]...), true
	}
	return b, false
}

func (a *App) toggle(id string, on bool) error {
	if gameRunning() {
		return errRunning()
	}
	for _, m := range a.cur.Mods {
		if m.ID != id {
			continue
		}
		p := a.settingsFile()
		b, err := os.ReadFile(p)
		if err != nil {
			return explain(err, p)
		}
		if nb, done := setEnabled(b, m.Folder, on); done {
			w := T("bk_off")
			if on {
				w = T("bk_on")
			}
			return a.commit(m.Name, []string{w}, map[string][]byte{p: nb})
		}
		return errors.New(T("e_unlisted"))
	}
	return errChanged()
}

func (a *App) allOn() error {
	if gameRunning() {
		return errRunning()
	}
	p := a.settingsFile()
	b, err := os.ReadFile(p)
	if err != nil {
		return explain(err, p)
	}
	nb := bytes.Replace(b, []byte(`name="DisableAllMods" value="true"`), []byte(`name="DisableAllMods" value="false"`), 1)
	return a.commit(T("bk_all"), []string{T("all_done")}, map[string][]byte{p: nb})
}
