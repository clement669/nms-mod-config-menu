package main

import (
	"bytes"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// Un mod peut livrer un fichier nms-mod-config.json : l'outil y prend ses
// explications, ses bornes, ses pas et ses préréglages. Le contenu vient d'un
// tiers, il est donc borné, et n'est jamais interprété comme du code.

const manifestName = "nms-mod-config.json"

type jsonRaw = json.RawMessage

// Text est une phrase seule, ou une phrase par langue.
type Text map[string]string

func (t *Text) UnmarshalJSON(b []byte) error {
	var s string
	if json.Unmarshal(b, &s) == nil {
		*t = Text{"": s}
		return nil
	}
	var m map[string]string
	if err := json.Unmarshal(b, &m); err != nil {
		return err
	}
	*t = m
	return nil
}

func (t Text) in(lang string, limit int) (string, string) {
	for _, l := range []string{lang, "", fallback, "fr", "es", "pt", "de"} {
		if s := strings.Join(strings.Fields(t[l]), " "); s != "" {
			if r := []rune(s); len(r) > limit {
				s = string(r[:limit]) + "…"
			}
			return s, l
		}
	}
	return "", ""
}

type Setting struct {
	Label, Info, Warning Text
	Section              Text
	Unit                 string
	Step                 float64
	Min, Max, Low, High  *float64
	Vanilla              *jsonRaw
	Advanced             *bool
}

type Preset struct {
	ID         string
	Name, Info Text
	Factor     *float64
	Values     map[string]jsonRaw
}

type Manifest struct {
	Format            int
	Name, Description Text
	Author            string
	Nexus             int
	Groups            map[string]Text
	Settings          map[string]Setting
	Presets           []*Preset
	Step              float64 // pas par défaut de tous les réglages

	at       map[*Param]Setting // ce qui est écrit à côté d'une valeur
	rank     map[string]int     // ordre dans lequel l'auteur a listé ses réglages
	problems []string           // ce que l'outil n'a pas compris
}

// PresetCard est un préréglage prêt à l'emploi pour l'interface.
type PresetCard struct {
	ID     string            `json:"id"`
	Name   string            `json:"name"`
	Info   string            `json:"info"`
	Values map[string]string `json:"values"` // identifiant du réglage, puis valeur
}

func parseManifest(b []byte) (*Manifest, error) {
	m := newManifest()
	b = bytes.TrimPrefix(b, []byte("\xef\xbb\xbf")) // marque ajoutée par certains éditeurs
	if err := json.Unmarshal(b, m); err != nil {
		var s *json.SyntaxError
		if errors.As(err, &s) {
			n := min(int(s.Offset), len(b))
			return nil, fmt.Errorf("line %d: %w", 1+bytes.Count(b[:n], []byte("\n")), err)
		}
		return nil, err
	}
	if m.Format != 1 {
		return nil, errors.New(`"format" must be 1`)
	}
	if m.Groups == nil {
		m.Groups = map[string]Text{}
	}
	if m.Settings == nil {
		m.Settings = map[string]Setting{}
	}
	m.Presets = slices.DeleteFunc(m.Presets, func(p *Preset) bool { return p == nil })
	return m, nil
}

// under complète le fichier à part avec les commentaires du mod ; le fichier l'emporte.
func (f *Manifest) under(c *Manifest) {
	if len(f.Name) == 0 {
		f.Name = c.Name
	}
	if len(f.Description) == 0 {
		f.Description = c.Description
	}
	if f.Author == "" {
		f.Author = c.Author
	}
	if f.Nexus == 0 {
		f.Nexus = c.Nexus
	}
	if f.Step <= 0 {
		f.Step = c.Step
	}
	if len(f.Presets) == 0 {
		f.Presets = c.Presets
	}
	for k, v := range c.Groups {
		if _, ok := f.Groups[k]; !ok {
			f.Groups[k] = v
		}
	}
	for k, v := range c.Settings {
		if _, ok := f.Settings[k]; !ok {
			f.Settings[k] = v
		}
	}
	f.problems = append(f.problems, c.problems...)
}

// pick garde les réglages que l'auteur a listés, puis trie le reste comme d'habitude.
func (f *Manifest) pick(ps []*Param, d *dict) ([]*Param, int) {
	listed, rest := map[*Param]bool{}, []*Param{}
	for _, p := range ps {
		if _, ok := f.at[p]; ok {
			listed[p] = true
		}
		for _, n := range names(p) {
			if _, ok := f.Settings[n]; ok && len(listed) < maxListed {
				listed[p] = true
			}
		}
		if !listed[p] {
			rest = append(rest, p)
		}
	}
	c := 0
	if len(rest) > maxParams {
		rest, c = nil, len(rest)
	} else {
		rest, c = d.sortParams(rest)
	}
	for _, p := range rest {
		listed[p] = true
	}
	out := []*Param{}
	for _, p := range ps {
		if listed[p] {
			out = append(out, p)
		}
	}
	return out, c
}

const maxListed = 1000

func readBounded(p string) ([]byte, error) {
	st, err := os.Stat(p)
	if err != nil {
		return nil, err
	}
	if !st.Mode().IsRegular() || st.Size() > 512<<10 {
		return nil, errors.New("larger than 512 KB")
	}
	return os.ReadFile(p)
}

func (a *App) manifest(m *Mod) (*Manifest, string) {
	dirs := []string{m.dir}
	// Un script AMUMSS peut le garder à côté de lui, dans son propre dossier.
	if d := filepath.Dir(m.Script); m.Script != "" && !strings.EqualFold(d, filepath.Join(a.cfg.Amumss, "ModScript")) {
		dirs = append(dirs, d)
	}
	bad := ""
	for _, d := range dirs {
		b, err := readBounded(filepath.Join(d, manifestName))
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err == nil {
			var x *Manifest
			if x, err = parseManifest(b); err == nil {
				return x, ""
			}
		}
		if bad == "" {
			bad = err.Error()
		}
	}
	return nil, bad
}

var idRe = regexp.MustCompile(`\[([^\]]+)\]`)

// names donne les façons de désigner un réglage, de la plus large à la plus précise.
func names(p *Param) []string {
	r := []string{p.Name}
	if p.rawGroup != "" {
		r = append(r, p.rawGroup+"/"+p.Name)
	}
	for _, m := range idRe.FindAllStringSubmatch(p.key, -1) {
		if s := m[1] + "/" + p.Name; !slices.Contains(r, s) {
			r = append(r, s)
		}
	}
	return r
}

func rawValue(r *jsonRaw) string {
	if r == nil {
		return ""
	}
	return strings.Trim(string(*r), `"`)
}

func (a *App) enrich(m *Mod, f *Manifest) {
	if s, _ := f.Name.in(a.lang, 60); s != "" {
		m.Name = s
	}
	if s, _ := f.Description.in(a.lang, 500); s != "" {
		m.Desc, m.told = s, true
	}
	if s, _ := (Text{"": f.Author}).in("", 60); s != "" {
		m.Author = s
	}
	if m.Nexus == 0 && f.Nexus > 0 && f.Nexus < 1e6 {
		m.Nexus = f.Nexus
	}
	m.Rich = true
	used := map[string]bool{}
	for _, p := range m.Params {
		// Un nombre entier reste entier : le pas par défaut ne dit rien de lui en particulier.
		if f.Step > 0 && (p.Kind == "int" || p.Kind == "float") {
			p.Step = f.Step
		}
		if t := f.Groups[p.rawGroup]; t != nil {
			if s, _ := t.in(a.lang, 60); s != "" {
				p.Group = s
			}
		}
		for _, n := range names(p) {
			if s, ok := f.Settings[n]; ok {
				used[n] = true
				a.apply(p, s)
			}
		}
		for _, t := range p.twins {
			for _, n := range names(t) {
				if s, ok := f.Settings[n]; ok && !used[n] {
					used[n] = true
					a.apply(p, s)
				}
			}
			if s, ok := f.at[t]; ok {
				a.apply(p, s)
			}
		}
		if s, ok := f.at[p]; ok {
			a.apply(p, s)
		}
	}
	for n := range f.Settings {
		if !used[n] {
			f.problem("pb_set", n)
		}
	}
	slices.Sort(f.problems)
	// Avec des catégories, la page suit l'ordre de l'auteur ; ce qu'il n'a pas rangé vient après.
	if slices.ContainsFunc(m.Params, func(p *Param) bool { return p.Section != "" }) {
		at := func(p *Param) int {
			if p.Section == "" {
				return 1 << 30
			}
			n := 1 << 29
			for _, x := range names(p) {
				if i := f.rank[x]; i > 0 {
					n = i // le nom le plus précis vient en dernier
				}
			}
			return n
		}
		slices.SortStableFunc(m.Params, func(x, y *Param) int { return at(x) - at(y) })
	}
}

// setStep fixe le pas d'un réglage. Un pas à virgule dit que ce réglage accepte
// les décimales, même si le mod l'a écrit « 3 » et non « 3.0 ».
func (p *Param) setStep(x float64) {
	p.Step = x
	if x != math.Trunc(x) {
		for _, q := range append([]*Param{p}, p.twins...) {
			if q.Kind == "int" {
				q.Kind = "float"
			}
		}
	}
}

func (a *App) apply(p *Param, s Setting) {
	if t, l := s.Info.in(a.lang, 600); t != "" {
		p.Help, p.Warn, p.Auto, p.Guess, p.Doc = t, "", false, false, ""
		p.langs = max(p.langs, len(s.Info))
		if l != "" && l != a.lang {
			p.Doc = l
		}
	}
	if t, _ := s.Section.in(a.lang, 40); t != "" {
		p.Section = t
	}
	if t, _ := s.Label.in(a.lang, 60); t != "" {
		p.Label, p.named = t, true
	}
	if t, _ := s.Warning.in(a.lang, 400); t != "" {
		p.Warn = t
	}
	if s.Unit != "" && len(s.Unit) < 9 {
		p.Unit = s.Unit
	}
	if s.Advanced != nil {
		p.Advanced = *s.Advanced
	}
	if s.Step > 0 {
		p.setStep(s.Step)
	}
	if v := rawValue(s.Vanilla); v != "" && len(v) < 40 {
		p.Game, p.GameBy = v, false
	}
	if v, err := strconv.ParseFloat(p.Value, 64); err == nil {
		if s.Min != nil && v >= *s.Min {
			p.Min = s.Min
		}
		if s.Max != nil && v <= *s.Max {
			p.Max = s.Max
		}
	}
	if s.Low != nil {
		p.Low = s.Low
	}
	if s.High != nil {
		p.High = s.High
	}
	p.ranged = p.ranged || s.Low != nil && s.High != nil && *s.Low < *s.High || s.Min != nil && s.Max != nil && *s.Min < *s.Max
}

// presets calcule les valeurs de chaque préréglage. À appeler une fois les
// identifiants et les valeurs du mod connus.
func (a *App) presets(m *Mod, f *Manifest) {
	for i, ps := range f.Presets {
		if i == 12 {
			break
		}
		c := PresetCard{ID: strconv.Itoa(i), Values: map[string]string{}}
		c.Name, _ = ps.Name.in(a.lang, 40)
		c.Info, _ = ps.Info.in(a.lang, 200)
		if c.Name == "" {
			continue
		}
		for _, p := range m.Params {
			v := ""
			if ps.Factor != nil && p.Kind != "bool" && p.Kind != "text" {
				if g, err := strconv.ParseFloat(p.Game, 64); err == nil && g != 0 {
					x := g * *ps.Factor
					if p.Kind == "int" {
						if x = math.Round(math.Abs(x)); x == 0 && *ps.Factor > 0 {
							x = 1
						}
						if g < 0 {
							x = -x
						}
					}
					v = strconv.FormatFloat(x, 'f', -1, 64)
				}
			}
			for _, n := range names(p) {
				if r, ok := ps.Values[n]; ok {
					switch s := rawValue(&r); s {
					case "vanilla":
						v = p.Game
					case "mod":
						v = p.Orig
					default:
						v = s
					}
				}
			}
			if v == "" {
				continue
			}
			if x, err := checkValue(p, v); err == nil {
				c.Values[p.ID] = x
			}
		}
		if len(c.Values) > 0 {
			m.Presets = append(m.Presets, c)
		}
	}
}

// --- Valeurs d'origine du jeu ---

//go:embed vanilla.json
var vanillaJSON []byte

var vanillaTab map[string]map[string]string

func init() { json.Unmarshal(vanillaJSON, &vanillaTab) }

type decompiled struct {
	stamp int64
	vals  map[string]string
}

// vanilla cherche la valeur du jeu : d'abord dans les fichiers d'origine
// qu'AMUMSS a extraits, puis dans la table livrée avec l'outil.
func (a *App) vanilla(p *Param, rel string) string {
	k := strings.TrimPrefix(p.key, "lua:")
	if a.cfg.Amumss != "" && p.Source == "exml" && strings.HasSuffix(k, "#1") {
		if v := a.decompiledFile(rel)[k]; v != "" {
			return v
		}
	}
	if p.Source == "exml" && k != p.base+"/"+p.Name+"#1" || p.Source == "lua" && (p.Group != "" || p.Detail != "") {
		return "" // la table ne connaît que les réglages de premier niveau
	}
	return vanillaTab[p.base][p.Name]
}

func (a *App) decompiledFile(rel string) map[string]string {
	f := filepath.Join(a.cfg.Amumss, "MODBUILDER", "_TEMP", "DECOMPILED", strings.TrimSuffix(rel, filepath.Ext(rel))+".MXML")
	st, err := os.Stat(f)
	if err != nil || st.Size() > 2<<20 {
		return nil
	}
	if c, ok := a.origin[f]; ok && c.stamp == st.ModTime().UnixNano() {
		return c.vals
	}
	c := decompiled{st.ModTime().UnixNano(), map[string]string{}}
	if b, err := os.ReadFile(f); err == nil {
		ps, _ := parseTree(f, b)
		for _, p := range ps {
			if strings.HasSuffix(p.key, "#1") {
				c.vals[p.key] = p.Value
			} else { // plusieurs éléments semblables : impossible de savoir lequel
				delete(c.vals, p.key[:strings.LastIndexByte(p.key, '#')]+"#1")
			}
		}
	}
	if a.origin == nil {
		a.origin = map[string]decompiled{}
	}
	a.origin[f] = c
	return c.vals
}

// --- Le mod offert avec l'outil ---

//go:embed all:cadeau
var giftFS embed.FS

const giftFolder = "No Mans Bill"
const giftBefore = "Demi-Consommation" // son premier nom

func giftInfos() []byte { b, _ := giftFS.ReadFile("cadeau/" + infosName); return b }

var valueRe = regexp.MustCompile(`value="[^"]*"`)

// giftOld dit si la version installée diffère de celle de l'outil, valeurs mises à part.
func (a *App) giftOld() bool {
	dir := filepath.Join(a.modsDir(), giftFolder)
	list := func(root fs.FS) map[string]string {
		r := map[string]string{}
		fs.WalkDir(root, ".", func(p string, d fs.DirEntry, err error) error {
			if err == nil && !d.IsDir() {
				b, _ := fs.ReadFile(root, p)
				r[p] = strings.ReplaceAll(string(valueRe.ReplaceAll(b, nil)), "\r", "")
			}
			return nil
		})
		return r
	}
	ours, _ := fs.Sub(giftFS, "cadeau")
	return !maps.Equal(list(ours), list(os.DirFS(dir)))
}

type Gift struct {
	Old       bool     `json:"old"`
	Name      string   `json:"name"`
	Desc      string   `json:"desc"`
	Installed bool     `json:"installed"`
	Hidden    bool     `json:"hidden"`
	Presets   []string `json:"presets"`
	Folder    string   `json:"folder"`
}

func (a *App) gift() Gift {
	f := newManifest()
	f.infos(giftInfos())
	g := Gift{Installed: isDir(filepath.Join(a.modsDir(), giftFolder)), Hidden: a.cfg.NoGift, Folder: giftFolder}
	g.Name, _ = f.Name.in(a.lang, 60)
	g.Desc, _ = f.Description.in(a.lang, 500)
	g.Old = g.Installed && a.giftOld()
	for _, p := range f.Presets {
		n, _ := p.Name.in(a.lang, 40)
		i, _ := p.Info.in(a.lang, 200)
		g.Presets = append(g.Presets, n+"|"+i)
	}
	return g
}

func (a *App) installGift() error {
	if gameRunning() {
		return errRunning()
	}
	dir, files := filepath.Join(a.modsDir(), giftFolder), map[string][]byte{}
	fs.WalkDir(giftFS, "cadeau", func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			b, _ := giftFS.ReadFile(p)
			files[filepath.Join(dir, filepath.FromSlash(strings.TrimPrefix(p, "cadeau/")))] = b
		}
		return nil
	})
	// Le mod de départ portait un autre nom : on le remplace en gardant ses réglages.
	// Les fichiers d'une version précédente disparaissent de la même façon.
	before := filepath.Join(a.modsDir(), giftBefore)
	for _, old := range []string{before, dir} {
		filepath.WalkDir(old, func(p string, d fs.DirEntry, err error) error {
			if err == nil && d.Type().IsRegular() && files[p] == nil {
				files[p] = nil
			}
			return nil
		})
	}
	keep := map[string]string{}
	if a.cur != nil {
		for _, f := range []string{giftBefore, giftFolder} {
			for _, m := range a.cur.Mods {
				for _, p := range m.Params {
					if m.Folder == f { // toutes : une valeur changée hors de l'outil compte aussi
						keep[p.key] = p.Value
					}
				}
			}
		}
	}
	// Si l'ancien dossier a déjà été effacé à la main, ses choix gardés servent encore.
	for k, v := range a.want[giftBefore] {
		if keep[k] == "" && !isDir(before) {
			keep[k] = v
		}
	}
	name := a.gift().Name
	if err := a.commit(name, []string{T("bk_add", "m", name)}, files); err != nil {
		return err
	}
	delete(a.want, giftBefore)
	var ch []Change
	for _, m := range a.rescan().Mods {
		for _, p := range m.Params {
			if v := keep[p.key]; m.Folder == giftFolder && v != "" && !sameValue(v, p.Value) {
				ch = append(ch, Change{p.ID, v})
			}
		}
	}
	if len(ch) > 0 {
		if _, err := a.save(ch); err != nil {
			return err
		}
	}
	return a.saveChoices()
}

func (a *App) removeGift() error {
	if gameRunning() {
		return errRunning()
	}
	files := map[string][]byte{}
	filepath.WalkDir(filepath.Join(a.modsDir(), giftFolder), func(p string, d fs.DirEntry, err error) error {
		if err == nil && d.Type().IsRegular() {
			files[p] = nil
		}
		return nil
	})
	if len(files) == 0 {
		return nil
	}
	name := a.gift().Name
	return a.commit(name, []string{T("bk_del", "m", name)}, files)
}

func ftoa(x float64) string { return strconv.FormatFloat(x, 'f', -1, 64) }
