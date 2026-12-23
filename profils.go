package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

// Un profil réunit les réglages choisis et les mods activés.
// Le profil utilisé vit dans choix.json et dans les fichiers du jeu ; sa copie
// ici n'est mise à jour qu'au moment d'en changer.

type Profile struct {
	ID    string          `json:"id"`
	Name  string          `json:"name"`
	Color string          `json:"color"`
	Want  Choice          `json:"want,omitempty"`
	On    map[string]bool `json:"on,omitempty"`
}

type Profiles struct {
	Active string
	List   []*Profile
}

const maxProfiles = 20

var colorRe = regexp.MustCompile(`^c[1-6]$`)

func (a *App) profileFile() string { return filepath.Join(a.data, "profils.json") }

func (a *App) loadProfiles() {
	if b, err := os.ReadFile(a.profileFile()); err == nil {
		json.Unmarshal(b, &a.prof)
	}
	if a.profile(a.prof.Active) == nil {
		if len(a.prof.List) == 0 {
			a.prof.List = []*Profile{{ID: "1", Name: T("pf_first"), Color: "c1"}}
		}
		a.prof.Active = a.prof.List[0].ID
		a.saveProfiles()
	}
}

func (a *App) saveProfiles() error {
	b, _ := json.MarshalIndent(a.prof, "", " ")
	return os.WriteFile(a.profileFile(), b, 0o644)
}

func (a *App) profile(id string) *Profile {
	for _, p := range a.prof.List {
		if p.ID == id {
			return p
		}
	}
	return nil
}

func cloneChoice(c Choice) Choice {
	r := Choice{}
	for f, m := range c {
		r[f] = map[string]string{}
		for k, v := range m {
			r[f][k] = v
		}
	}
	return r
}

func (a *App) enabledNow() map[string]bool {
	on := map[string]bool{}
	for _, m := range a.cur.Mods {
		if m.Listed && !m.Tool {
			on[m.Folder] = m.Enabled
		}
	}
	return on
}

// snapshot range l'état actuel dans le profil utilisé.
func (a *App) snapshot() {
	if p := a.profile(a.prof.Active); p != nil {
		p.Want, p.On = cloneChoice(a.want), a.enabledNow()
	}
}

func cleanName(s string) string {
	s = strings.Join(strings.Fields(s), " ")
	if r := []rune(s); len(r) > 40 {
		s = string(r[:40])
	}
	return s
}

func (a *App) addProfile(p *Profile) (*Profile, error) {
	if len(a.prof.List) >= maxProfiles {
		return nil, errors.New(T("pf_full"))
	}
	n := 0
	for _, x := range a.prof.List {
		if i, _ := strconv.Atoi(x.ID); i > n {
			n = i
		}
	}
	p.ID, p.Name = strconv.Itoa(n+1), cleanName(p.Name)
	if p.Name == "" {
		p.Name = T("pf_new")
	}
	if !colorRe.MatchString(p.Color) {
		p.Color = "c" + strconv.Itoa(n%6+1)
	}
	a.prof.List = append(a.prof.List, p)
	return p, nil
}

// newProfile crée un profil et l'utilise aussitôt.
func (a *App) newProfile(name string, fresh bool) (bool, error) {
	if gameRunning() && fresh {
		return false, errRunning()
	}
	a.rescan()
	a.snapshot()
	p, err := a.addProfile(&Profile{Name: name, On: a.enabledNow()})
	if err != nil {
		return false, err
	}
	if fresh {
		p.Want = Choice{}
		return a.switchTo(p.ID)
	}
	p.Want = cloneChoice(a.want)
	a.prof.Active = p.ID
	return false, a.saveProfiles()
}

// switchTo applique un profil en une seule écriture, annulable.
func (a *App) switchTo(id string) (build bool, err error) {
	to := a.profile(id)
	if to == nil {
		return false, errChanged()
	}
	if id == a.prof.Active {
		return false, nil
	}
	if gameRunning() {
		return false, errRunning()
	}
	a.rescan()
	a.snapshot()
	from, before := a.prof.Active, a.want
	a.want = cloneChoice(to.Want)
	a.own = true // les écarts viennent du profil, pas d'une mise à jour de mod
	a.rescan()
	a.own = false

	var ch []Change
	for _, m := range a.cur.Mods {
		if m.Empty {
			continue
		}
		for _, p := range m.Params {
			v := p.Lost
			if v == "" && !p.Kept && !sameValue(p.Value, p.Orig) {
				v = p.Orig
			}
			if v == "" {
				continue
			}
			if _, e := checkValue(p, v); e == nil {
				ch = append(ch, Change{p.ID, v})
			}
		}
	}
	files, lines, err := a.enableFiles(to.On)
	if err == nil {
		a.switching = from
		build, err = a.saveWith(ch, T("bk_profile", "n", to.Name), lines, files)
		a.switching = ""
	}
	if err != nil {
		a.want = before
		a.own = true
		a.rescan()
		a.own = false
		a.saveChoices()
		return false, err
	}
	a.prof.Active = id
	return build, a.saveProfiles()
}

// enableFiles prépare la liste des mods activés demandée.
func (a *App) enableFiles(on map[string]bool) (map[string][]byte, []string, error) {
	var lines []string
	files := map[string][]byte{}
	p := a.settingsFile()
	b, err := os.ReadFile(p)
	if err != nil {
		if len(on) == 0 || errors.Is(err, os.ErrNotExist) {
			return files, nil, nil
		}
		return nil, nil, explain(err, p)
	}
	nb := b
	for _, m := range a.cur.Mods {
		want, ok := on[m.Folder]
		if !ok || !m.Listed || want == m.Enabled {
			continue
		}
		if x, done := setEnabled(nb, m.Folder, want); done {
			nb = x
			k := "bk_disabled"
			if want {
				k = "bk_enabled"
			}
			lines = append(lines, T(k, "m", m.Name))
		}
	}
	if !bytes.Equal(nb, b) {
		files[p] = nb
	}
	return files, lines, nil
}

func (a *App) editProfile(id, name, color string) error {
	p := a.profile(id)
	if p == nil {
		return errChanged()
	}
	if n := cleanName(name); n != "" {
		p.Name = n
	}
	if colorRe.MatchString(color) {
		p.Color = color
	}
	return a.saveProfiles()
}

func (a *App) deleteProfile(id string) error {
	if id == a.prof.Active || a.profile(id) == nil {
		return errChanged()
	}
	var l []*Profile
	for _, p := range a.prof.List {
		if p.ID != id {
			l = append(l, p)
		}
	}
	a.prof.List = l
	return a.saveProfiles()
}

// Shared est le format d'échange : ni chemin, ni nom d'utilisateur.
type Shared struct {
	Format string          `json:"format"`
	Name   string          `json:"name"`
	Color  string          `json:"color"`
	Want   Choice          `json:"settings"`
	On     map[string]bool `json:"mods"`
}

const sharedFormat = "nms-mod-config-menu/profile/1"

func (a *App) exportProfile(id string) (*Shared, error) {
	a.rescan()
	a.snapshot()
	p := a.profile(id)
	if p == nil {
		return nil, errChanged()
	}
	return &Shared{sharedFormat, p.Name, p.Color, p.Want, p.On}, nil
}

func (a *App) importProfile(raw string) (*Profile, error) {
	var s Shared
	if len(raw) > 900<<10 || json.Unmarshal([]byte(raw), &s) != nil || s.Format != sharedFormat {
		return nil, errors.New(T("pf_bad"))
	}
	p, err := a.addProfile(&Profile{Name: s.Name, Color: s.Color, Want: cloneChoice(s.Want), On: s.On})
	if err != nil {
		return nil, err
	}
	return p, a.saveProfiles()
}
