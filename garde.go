package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

// Les réglages choisis par le joueur sont retenus à part. Si la mise à jour
// d'un mod les efface, l'outil le voit et propose de les remettre.

// Choice : dossier du mod, puis réglage, puis valeur voulue.
type Choice map[string]map[string]string

func (a *App) choiceFile() string { return filepath.Join(a.data, "choix.json") }

func (a *App) loadChoices() {
	b, err := os.ReadFile(a.choiceFile())
	if err != nil || json.Unmarshal(b, &a.want) != nil {
		a.want = nil // première fois : scan reprend les réglages déjà modifiés
	}
}

func (a *App) saveChoices() error {
	b, _ := json.MarshalIndent(a.want, "", " ")
	return os.WriteFile(a.choiceFile(), b, 0o644)
}

var verTail = regexp.MustCompile(`([\s_.-]*\(?v?\d+([._-]\d+)*[a-z]?\)?)+$`)

// family donne le nom d'un mod sans son numéro de version.
func family(folder string) string {
	s := strings.Trim(strings.ToLower(folder), "!~_+ ")
	if t := verTail.ReplaceAllString(s, ""); len(t) > 2 {
		return t
	}
	return s
}

func sameValue(x, y string) bool {
	if strings.EqualFold(x, y) {
		return true
	}
	f, e1 := strconv.ParseFloat(x, 64)
	g, e2 := strconv.ParseFloat(y, 64)
	return e1 == nil && e2 == nil && f == g
}

// followRenames rattache les choix d'un dossier disparu au mod qui l'a remplacé,
// par exemple « Mod v1.0 » devenu « Mod v1.1 ». En cas de doute, il ne fait rien.
func (a *App) followRenames(mods []*Mod) bool {
	here, fam := map[string]bool{}, map[string][]string{}
	for _, m := range mods {
		here[m.Folder] = true
		if a.want[m.Folder] == nil {
			fam[family(m.Folder)] = append(fam[family(m.Folder)], m.Folder)
		}
	}
	moved := false
	for old, w := range a.want {
		if to := fam[family(old)]; !here[old] && len(to) == 1 && len(w) > 0 && a.want[to[0]] == nil {
			a.want[to[0]] = w
			delete(a.want, old)
			moved = true
		}
	}
	return moved
}

// compare relie les réglages lus aux choix du joueur.
func (a *App) compare(mods []*Mod) {
	first := a.want == nil
	if first {
		a.want = Choice{}
	}
	change := first || a.followRenames(mods)
	for _, m := range mods {
		seen := map[string]bool{}
		for _, p := range m.Params {
			seen[p.key] = true
			bk := m.Folder + "|" + p.key
			o, ok := a.st.Orig[bk]
			if first && ok && !sameValue(o, p.Value) {
				a.setChoice(m.Folder, p.key, p.Value)
			}
			w, kept := a.want[m.Folder][p.key]
			// Une valeur changée hors de l'outil est la nouvelle valeur de l'auteur.
			if !ok || !a.own && !sameValue(o, p.Value) && !(kept && sameValue(w, p.Value)) {
				o = p.Value
				a.st.Orig[bk] = o
				a.dirty = true
			}
			p.Orig, p.Kept = o, kept
			if kept && !sameValue(w, p.Value) {
				p.Lost = w
				m.Lost++
			}
		}
		if !m.Empty {
			for k := range a.want[m.Folder] {
				if !seen[k] {
					m.Gone++
				}
			}
		}
	}
	if change {
		a.saveChoices()
	}
}

func (a *App) setChoice(folder, key, v string) {
	if a.want[folder] == nil {
		a.want[folder] = map[string]string{}
	}
	a.want[folder][key] = v
}

func (a *App) dropChoice(folder, key string) {
	delete(a.want[folder], key)
	if len(a.want[folder]) == 0 {
		delete(a.want, folder)
	}
}

func (a *App) modOf(p *Param) *Mod {
	for _, m := range a.cur.Mods {
		if strings.HasPrefix(p.ID, m.ID+"-") {
			return m
		}
	}
	return nil
}

// remember retient une valeur choisie. Revenir à celle de l'auteur l'oublie.
func (a *App) remember(p *Param, v string) {
	if m := a.modOf(p); m != nil {
		if sameValue(v, p.Orig) && !p.Kept {
			return
		}
		if sameValue(v, p.Orig) {
			a.dropChoice(m.Folder, p.key)
		} else {
			a.setChoice(m.Folder, p.key, v)
		}
	}
}

// keep retient, ou oublie, la valeur actuelle d'un réglage.
func (a *App) keep(id string, on bool) error {
	if a.cur == nil || a.cur.params[id] == nil {
		return errChanged()
	}
	p := a.cur.params[id]
	if m := a.modOf(p); m != nil {
		if on {
			a.setChoice(m.Folder, p.key, p.Value)
		} else {
			a.dropChoice(m.Folder, p.key)
		}
	}
	return a.saveChoices()
}

// afterOwn remet les choix d'accord avec les fichiers que l'outil vient d'écrire.
func (a *App) afterOwn(before *State) {
	old := map[string]string{}
	if before != nil {
		for _, m := range before.Mods {
			for _, p := range m.Params {
				old[m.Folder+"|"+p.key] = p.Value
			}
		}
	}
	a.own = true
	a.rescan()
	a.own = false
	for _, m := range a.cur.Mods {
		for _, p := range m.Params {
			if v, ok := old[m.Folder+"|"+p.key]; !ok || sameValue(v, p.Value) {
				continue
			}
			if sameValue(p.Value, p.Orig) {
				a.dropChoice(m.Folder, p.key)
			} else {
				a.setChoice(m.Folder, p.key, p.Value)
			}
		}
	}
	a.saveChoices()
}

// reapply remet les réglages perdus. forget accepte au contraire les nouvelles valeurs.
func (a *App) reapply(forget bool) (build bool, skipped int, err error) {
	if a.cur == nil {
		return false, 0, errors.New(T("e_changed"))
	}
	var ch []Change
	for _, m := range a.cur.Mods {
		if m.Empty {
			continue
		}
		seen := map[string]bool{}
		for _, p := range m.Params {
			seen[p.key] = true
			if p.Lost == "" {
				continue
			}
			if _, e := checkValue(p, p.Lost); forget || e != nil {
				if !forget {
					skipped++
				}
				a.dropChoice(m.Folder, p.key)
				continue
			}
			ch = append(ch, Change{p.ID, p.Lost})
		}
		for k := range a.want[m.Folder] {
			if !seen[k] {
				a.dropChoice(m.Folder, k)
			}
		}
	}
	if len(ch) > 0 {
		if build, err = a.save(ch); err != nil {
			a.loadChoices() // rien n'a été écrit : on garde les choix d'avant
			return
		}
	}
	return build, skipped, a.saveChoices()
}
