package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

type App struct {
	data string
	cfg  struct{ Game, Amumss string }
	st   struct{ Orig map[string]string }
	d    dict

	dirty bool
	cur   *State
}

type Backup struct {
	ID    string   `json:"id"`
	When  string   `json:"when"`
	Title string   `json:"title"`
	Lines []string `json:"lines"`
	Files []string `json:"files"`
}

func (a *App) load() {
	json.Unmarshal(dictJSON, &a.d)
	if b, err := os.ReadFile(filepath.Join(a.data, "config.json")); err == nil {
		json.Unmarshal(b, &a.cfg)
	}
	if b, err := os.ReadFile(filepath.Join(a.data, "origine.json")); err == nil {
		json.Unmarshal(b, &a.st.Orig)
	}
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

var errRunning = errors.New("No Man's Sky est ouvert. Ferme-le, puis réessaie.")
var errChanged = errors.New("Un fichier a changé depuis l'ouverture. La liste a été relue : vérifie tes réglages et recommence.")

func explain(err error, p string) error {
	if errors.Is(err, os.ErrPermission) {
		return fmt.Errorf("Windows refuse l'écriture dans %s. Vérifie que le fichier n'est pas en lecture seule, ou relance l'outil en administrateur.", filepath.Base(p))
	}
	return fmt.Errorf("Écriture impossible dans %s : %v", filepath.Base(p), err)
}

// commit copie d'abord tous les fichiers, puis écrit. En cas d'échec, il remet
// les originaux. L'écriture se fait sur place pour garder les liens de Vortex.
func (a *App) commit(title string, lines []string, files map[string][]byte) error {
	id := time.Now().Format("2006-01-02_15-04-05.000")
	dir := filepath.Join(a.data, "copies", id)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return explain(err, dir)
	}
	bk := Backup{ID: id, When: time.Now().Format(time.RFC3339), Title: title, Lines: lines}
	for p := range files {
		bk.Files = append(bk.Files, p)
	}
	sort.Strings(bk.Files)
	old := map[string][]byte{}
	for i, p := range bk.Files {
		b, err := os.ReadFile(p)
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
		err := writeInPlace(p, files[p])
		if err == nil {
			if chk, e := os.ReadFile(p); e != nil || !bytes.Equal(chk, files[p]) {
				err = errors.New("le fichier relu est différent")
			}
		}
		if err != nil {
			for _, q := range bk.Files[:i+1] {
				writeInPlace(q, old[q])
			}
			return explain(err, p)
		}
	}
	a.prune()
	return nil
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
		return errRunning
	}
	for _, b := range a.backups() {
		if b.ID != id {
			continue
		}
		files := map[string][]byte{}
		for i, p := range b.Files {
			if !a.allowed(p) {
				return fmt.Errorf("%s n'est plus dans les dossiers configurés.", filepath.Base(p))
			}
			c, err := os.ReadFile(filepath.Join(a.data, "copies", id, fmt.Sprint(i)))
			if err != nil {
				return explain(err, p)
			}
			files[p] = c
		}
		return a.commit("Retour à une copie", []string{"Remis comme avant : " + b.Title}, files)
	}
	return errors.New("Cette copie n'existe plus.")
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
func (a *App) save(ch []Change) (bool, error) {
	if gameRunning() {
		return false, errRunning
	}
	type edit struct {
		s, e int
		v    string
	}
	edits, shas := map[string][]edit{}, map[string]string{}
	var lines []string
	build := false
	titles := map[string]bool{}
	for _, c := range ch {
		p := a.cur.params[c.ID]
		if p == nil {
			return false, errChanged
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
		lines = append(lines, fmt.Sprintf("%s, %s : %s, avant %s", p.Group, p.Label, showP(p, v), showP(p, p.Value)))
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
	if len(edits) == 0 {
		return false, nil
	}
	files := map[string][]byte{}
	for p, es := range edits {
		b, err := os.ReadFile(p)
		if err != nil {
			return false, explain(err, p)
		}
		if sum(b) != shas[p] {
			return false, errChanged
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
	return build, a.commit(strings.Join(ts, ", "), lines, files)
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
		return "activé"
	case "false":
		return "désactivé"
	case "":
		return "vide"
	}
	if strings.Contains(v, ".") && numRe.MatchString(v) {
		v = strings.TrimSuffix(strings.TrimRight(v, "0"), ".")
	}
	return strings.Replace(v, ".", ",", 1)
}

var onRe = regexp.MustCompile(`(<Property name="Enabled(?:VR)?" value=")(?:true|false)"`)

func (a *App) toggle(id string, on bool) error {
	if gameRunning() {
		return errRunning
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
		for _, x := range entryRe.FindAllSubmatchIndex(b, -1) {
			if !strings.EqualFold(unxml(string(b[x[2]:x[3]])), m.Folder) {
				continue
			}
			end := x[1]
			if i := bytes.Index(b[x[1]:], []byte("\n\t\t</Property>")); i >= 0 {
				end += i
			}
			seg := onRe.ReplaceAll(b[x[0]:end], []byte(fmt.Sprintf(`${1}%v"`, on)))
			nb := append(append(append([]byte{}, b[:x[0]]...), seg...), b[end:]...)
			w := "désactivé"
			if on {
				w = "activé"
			}
			return a.commit(m.Name, []string{"Mod " + w}, map[string][]byte{p: nb})
		}
		return errors.New("Le jeu ne connaît pas encore ce mod. Lance-le une fois, puis réessaie.")
	}
	return errChanged
}

func (a *App) allOn() error {
	if gameRunning() {
		return errRunning
	}
	p := a.settingsFile()
	b, err := os.ReadFile(p)
	if err != nil {
		return explain(err, p)
	}
	nb := bytes.Replace(b, []byte(`name="DisableAllMods" value="true"`), []byte(`name="DisableAllMods" value="false"`), 1)
	return a.commit("Tous les mods", []string{"Mods réactivés dans le jeu"}, map[string][]byte{p: nb})
}
