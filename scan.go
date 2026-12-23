package main

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

type Mod struct {
	ID      string       `json:"id"`
	Folder  string       `json:"folder"`
	Name    string       `json:"name"`
	Desc    string       `json:"desc"`
	Enabled bool         `json:"enabled"`
	Listed  bool         `json:"listed"` // connu de GCMODSETTINGS
	Order   int          `json:"order"`
	Tool    bool         `json:"tool"`
	Empty   bool         `json:"empty"`
	Vortex  bool         `json:"vortex"`
	Script  string       `json:"script,omitempty"`
	Nexus   int          `json:"nexus"`
	Author  string       `json:"author,omitempty"`
	Rich    bool         `json:"rich"`          // livre un fichier pour l'outil
	Bad     string       `json:"bad,omitempty"` // pourquoi ce fichier est illisible
	Gift    bool         `json:"gift"`
	Score   *Score       `json:"score,omitempty"`
	Infos   bool         `json:"infos"`
	Todo    int          `json:"todo"` // réglages dont le mod ne dit rien
	Presets []PresetCard `json:"presets,omitempty"`
	Files   int          `json:"files"`
	Lost    int          `json:"lost"`    // réglages à remettre
	Gone    int          `json:"gone"`    // réglages que le mod ne propose plus
	Content int          `json:"content"` // valeurs non affichées
	Params  []*Param     `json:"params"`

	dir   string
	files []modFile // ce que le mod change dans le jeu
	infos string    // son nmsMCM_infos.txt, s'il en a un
	file  *Manifest
	told  bool // la description vient du mod lui-même
}

// Card est ce que l'interface montre d'un profil.
type Card struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Color string `json:"color"`
}

type State struct {
	Game      string  `json:"game"`
	Amumss    string  `json:"amumss"`
	Found     bool    `json:"found"`
	AllOff    bool    `json:"allOff"`
	Running   bool    `json:"running"`
	Mods      []*Mod  `json:"mods"`
	HasScript bool    `json:"hasScript"`
	Steam     bool    `json:"steam"`
	GameNew   bool    `json:"gameNew"` // le jeu a changé depuis la dernière fois
	Diag      Diag    `json:"diag"`
	Gift      Gift    `json:"gift"`
	Clashes   []Clash `json:"clashes"`
	Profile   string  `json:"profile"`
	Profiles  []Card  `json:"profiles"`

	params map[string]*Param
}

func (a *App) modsDir() string { return filepath.Join(a.cfg.Game, "GAMEDATA", "MODS") }
func (a *App) settingsFile() string {
	return filepath.Join(a.cfg.Game, "Binaries", "SETTINGS", "GCMODSETTINGS.MXML")
}

var entryRe = regexp.MustCompile(`(?s)<Property name="Data" value="GcModSettingsInfo".*?<Property name="Name" value="([^"]*)".*?<Property name="ModPriority" value="(\d+)".*?<Property name="Enabled" value="(\w+)"`)

func (a *App) scan() *State {
	s := &State{Steam: strings.Contains(strings.ToLower(filepath.ToSlash(a.cfg.Game)), "/steamapps/"), Game: a.cfg.Game, Amumss: a.cfg.Amumss, Mods: []*Mod{}, params: map[string]*Param{}, Running: gameRunning()}
	s.Diag, s.Profile = a.diag, a.prof.Active
	for _, p := range a.prof.List {
		s.Profiles = append(s.Profiles, Card{p.ID, p.Name, p.Color})
	}
	ents, err := os.ReadDir(a.modsDir())
	if a.cfg.Game == "" || err != nil {
		return s
	}
	s.Found = true
	s.Gift = a.gift()
	type info struct {
		on    bool
		order int
	}
	reg := map[string]info{}
	if b, err := os.ReadFile(a.settingsFile()); err == nil {
		s.AllOff = strings.Contains(string(b), `name="DisableAllMods" value="true"`)
		for _, m := range entryRe.FindAllSubmatch(b, -1) {
			var o int
			fmt.Sscan(string(m[2]), &o)
			reg[strings.ToUpper(unxml(string(m[1])))] = info{string(m[3]) == "true", o}
		}
	}
	vortex, _ := os.ReadFile(filepath.Join(a.modsDir(), "vortex.deployment.json"))
	vtxt := strings.ToLower(string(vortex))
	nexus := nexusIDs(vortex)
	if st := a.gameStamp(); a.cfg.GameStamp == "" && st != "" {
		a.cfg.GameStamp = st
		a.saveCfg()
	} else {
		s.GameNew = st != a.cfg.GameStamp
	}
	scripts := a.scripts()
	s.HasScript = len(scripts) > 0
	for _, e := range ents {
		if !e.IsDir() || strings.EqualFold(e.Name(), "EXPORTED") {
			continue
		}
		m := &Mod{ID: sum([]byte(e.Name()))[:12], Folder: e.Name(), dir: filepath.Join(a.modsDir(), e.Name()), Params: []*Param{}}
		in, ok := reg[strings.ToUpper(e.Name())]
		m.Listed, m.Enabled, m.Order = ok, in.on || !ok, in.order
		m.Tool = strings.Contains(strings.ToUpper(e.Name()), "AMUMSS_E")
		q, _ := json.Marshal(e.Name())
		m.Vortex = strings.Contains(vtxt, strings.ToLower(strings.Trim(string(q), `"`))+`\\`)
		m.Nexus = nexus[strings.ToLower(e.Name())]
		for k, id := range a.nexus {
			if m.Nexus == 0 && strings.Contains(strings.ToLower(e.Name()), k) {
				m.Nexus = id
			}
		}
		a.readMod(m, scripts)
		s.Mods = append(s.Mods, m)
	}
	if !s.AllOff {
		s.Clashes = a.clashes(s.Mods)
	}
	a.compare(s.Mods)
	for _, m := range s.Mods {
		for i, p := range m.Params {
			p.ID = fmt.Sprintf("%s-%d", m.ID, i)
			s.params[p.ID] = p
		}
		m.Gift = m.Folder == giftFolder
		if m.file != nil {
			a.presets(m, m.file)
		}
		m.Score, m.Infos, m.Todo = m.score(), m.infos != "", len(m.todo())
	}
	sort.SliceStable(s.Mods, func(i, j int) bool { return strings.ToLower(s.Mods[i].Name) < strings.ToLower(s.Mods[j].Name) })
	a.saveState()
	return s
}

func (a *App) scripts() map[string]string {
	r := map[string]string{}
	if a.cfg.Amumss == "" {
		return r
	}
	root := filepath.Join(a.cfg.Amumss, "ModScript")
	filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		n := strings.ToLower(d.Name())
		if d.IsDir() && (strings.HasPrefix(n, "disabled") || n == "modhelperscripts" || n == "globalmefti") {
			return filepath.SkipDir
		}
		if !d.IsDir() && strings.HasSuffix(n, ".lua") {
			r[n] = p
		}
		return nil
	})
	return r
}

func (a *App) readMod(m *Mod, scripts map[string]string) {
	low := strings.ToLower(m.Folder)
	m.Name = strings.Trim(m.Folder, "!~_ ")
	for k, v := range a.d.Names {
		if strings.Contains(low, k) {
			m.Name, m.Desc = v, a.d.Descs[k]
		}
	}
	said, any := newManifest(), false
	var infos []string // lus en dernier : ils complètent les commentaires, ou les remplacent
	filepath.WalkDir(m.dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		n := strings.ToLower(d.Name())
		if scripts[n] != "" {
			m.Script = scripts[n]
		} else if isInfos(n) {
			infos, m.infos = append(infos, p), p
		} else if e := filepath.Ext(n); !m.Tool && (e == ".exml" || e == ".lua") {
			any = said.gather(readSmall(p), e == ".lua") || any
		}
		return nil
	})
	if !m.Tool {
		if m.Script != "" {
			any = said.gather(readSmall(m.Script), true) || any
			// Comme pour nms-mod-config.json : seulement si le script a son propre dossier.
			if d := filepath.Dir(m.Script); len(infos) == 0 && !strings.EqualFold(d, filepath.Join(a.cfg.Amumss, "ModScript")) {
				infos = append(infos, filepath.Join(d, infosName))
			}
		}
		for _, p := range infos {
			any = said.infos(readSmall(p)) || any
		}
		if m.file, m.Bad = a.manifest(m); m.file != nil {
			m.file.under(said)
		} else if any {
			m.file = said
		}
	}
	var exml []*Param
	filepath.WalkDir(m.dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		n := strings.ToLower(d.Name())
		if strings.HasPrefix(n, "__folder_managed") || strings.HasSuffix(n, ".bak") {
			return nil
		}
		m.Files++
		rel, _ := filepath.Rel(m.dir, p)
		if to, whole, ok := asGameFile(rel); ok {
			if st, err := d.Info(); err == nil {
				m.files = append(m.files, modFile{to, p, whole, fmt.Sprint(st.ModTime().UnixNano(), ":", st.Size())})
			}
		}
		switch {
		case strings.HasSuffix(n, ".exml") && !m.Tool:
			b := readSmall(p)
			if b == nil {
				m.Content += 1000
				return nil
			}
			ps, c := parseEXML(p, b)
			if m.file != nil {
				// L'auteur a listé ses réglages : ils passent quoi qu'il arrive.
				ps, _ = parseTree(p, b)
				m.file.attach(b, false, ps)
				ps, c = m.file.pick(ps, &a.d)
			} else {
				if ps == nil {
					m.Content += c
				}
				ps, c = a.d.sortParams(ps)
			}
			m.Content += c
			h := sum(b)
			for _, x := range ps {
				x.sha = h
			}
			exml = append(exml, ps...)
		}
		return nil
	})
	m.Empty = m.Files == 0
	m.Params = append(m.Params, exml...)
	if m.Script != "" {
		if b, err := os.ReadFile(m.Script); err == nil {
			ps, desc := parseLua(m.Script, b)
			if desc != "" {
				m.told = true
			}
			if m.Desc == "" {
				m.Desc = desc
			}
			if x := authorRe.FindSubmatch(b); x != nil {
				m.Author, _ = Text{"": string(x[1])}.in("", 60)
			}
			if m.file != nil {
				m.file.attach(b, true, ps)
				for _, p := range ps { // les balises ne sont pas une note pour le joueur
					_, p.Comment, _ = tagsOf(p.Comment)
				}
			}
			h := sum(b)
			for _, p := range ps {
				p.sha = h
				tw := false
				for _, x := range exml {
					if x.Name == p.Name && x.base == p.base && x.Group == "" {
						x.twins, x.Twin, tw = append(x.twins, p), true, true
						if x.Comment == "" {
							x.Comment = p.Comment
						}
					}
				}
				if !tw {
					m.Params = append(m.Params, p)
				}
			}
		}
	}
	for _, p := range m.Params {
		if p.rawGroup == "" {
			p.rawGroup = p.Group
		}
		if g := a.vanilla(p, a.relOf(m, p)); g != "" {
			p.Game = g
		}
		a.d.describe(p)
		a.document(m, p)
		for _, t := range p.twins {
			t.Label = p.Label
		}
	}
	if m.file != nil {
		a.enrich(m, m.file)
	}
}

func (a *App) relOf(m *Mod, p *Param) string {
	r, err := filepath.Rel(m.dir, p.path)
	if err != nil {
		return ""
	}
	return r
}

func unxml(s string) string {
	return strings.NewReplacer("&lt;", "<", "&gt;", ">", "&quot;", `"`, "&apos;", "'", "&amp;", "&").Replace(s)
}

var authorRe = regexp.MustCompile(`(?m)^[^\n-]*MOD_AUTHOR"?\]?\s*=\s*"([^"\n]+)"`)
