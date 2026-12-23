package main

import (
	"bytes"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

// Un mod parle à l'outil par de simples commentaires : @info, @range, @preset…
// Leur texte devient un Manifest, le même que celui de nms-mod-config.json.

var headTags = []string{"mod", "author", "about", "nexus", "setting", "group", "preset"}

// @section range les réglages qui suivent, ou la seule valeur qu'il accompagne.
var valueTags = []string{"label", "info", "warning", "vanilla", "range", "limits", "step", "unit", "advanced", "section"}

var noteRe = regexp.MustCompile(`(^|[\s\-])@([A-Za-z]+)(?:\.(en|fr|es|pt|de))?\b`)

// Une ligne vide termine le texte d'une balise : on peut écrire librement ensuite.
var blankLine = regexp.MustCompile(`\n[ \t\r]*\n`)

// Un commentaire et sa place dans le fichier.
type note struct {
	start, end int
	text       string
}

type tag struct{ name, lang, text string }

func known(t string) bool { return slices.Contains(headTags, t) || slices.Contains(valueTags, t) }

// tagsOf découpe un commentaire. Le texte placé avant la première balise est rendu à part.
func tagsOf(s string) (out []tag, before string, odd []string) {
	var at [][]int
	for _, m := range noteRe.FindAllStringSubmatchIndex(s, -1) {
		n := strings.ToLower(s[m[4]:m[5]])
		if known(n) {
			at = append(at, m)
		} else {
			odd = append(odd, "@"+n)
		}
	}
	if len(at) == 0 {
		return nil, s, nil
	}
	for i, m := range at {
		end := len(s)
		if i+1 < len(at) {
			end = at[i+1][0]
		}
		l := ""
		if m[6] >= 0 {
			l = s[m[6]:m[7]]
		}
		out = append(out, tag{strings.ToLower(s[m[4]:m[5]]), l, strings.Join(strings.Fields(blankLine.Split(s[m[1]:end], 2)[0]), " ")})
	}
	return out, strings.TrimSpace(s[:at[0][0]]), odd
}

// notesOf relève les commentaires qui s'adressent à l'outil.
func notesOf(b []byte, lua bool) []note {
	if len(b) > maxFile || !bytes.Contains(b, []byte("@")) {
		return nil
	}
	var all []note
	if lua {
		all = luaNotes(string(b))
	} else {
		for i := 0; ; {
			s := bytes.Index(b[i:], []byte("<!--"))
			if s < 0 {
				break
			}
			s += i
			e := bytes.Index(b[s:], []byte("-->"))
			if e < 0 {
				break
			}
			e += s
			all = append(all, note{s, e + 3, unxml(string(b[s+4 : e]))})
			i = e + 3
		}
	}
	var r []note
	for _, n := range all {
		if t, _, _ := tagsOf(n.text); len(t) > 0 {
			r = append(r, n)
		}
	}
	return r
}

// luaNotes regroupe les lignes « -- » qui se suivent, et lit les blocs « --[[ ]] ».
func luaNotes(s string) []note {
	var r []note
	full := false // la dernière note occupait sa ligne entière
	for i := 0; i < len(s); i++ {
		switch {
		case s[i] == '"' || s[i] == '\'':
			q := s[i]
			for i++; i < len(s) && s[i] != q && s[i] != '\n'; i++ {
				if s[i] == '\\' {
					i++
				}
			}
		case strings.HasPrefix(s[i:], "[["):
			if e := strings.Index(s[i:], "]]"); e > 0 {
				i += e + 1
			}
		case strings.HasPrefix(s[i:], "--[["):
			e := strings.Index(s[i:], "]]")
			if e < 0 {
				return r
			}
			r = append(r, note{i, i + e + 2, s[i+4 : i+e]})
			i, full = i+e+1, false
		case strings.HasPrefix(s[i:], "--"):
			e := strings.IndexByte(s[i:], '\n')
			if e < 0 {
				e = len(s) - i
			}
			t := strings.TrimLeft(s[i:i+e], "-")
			line := s[strings.LastIndexByte(s[:i], '\n')+1 : i]
			alone := strings.TrimSpace(line) == ""
			if k := len(r) - 1; alone && full && k >= 0 && strings.TrimSpace(s[r[k].end:i]) == "" && strings.Count(s[r[k].end:i], "\n") <= 1 {
				r[k].end, r[k].text = i+e, r[k].text+"\n"+t
			} else {
				r = append(r, note{i, i + e, t})
			}
			full = alone
			i += e - 1
		}
	}
	return r
}

// owner trouve le réglage qu'un commentaire décrit : sur la même ligne, sinon juste dessous.
func (n note) owner(b []byte, ps []*Param) *Param {
	var before, after *Param
	for _, p := range ps {
		if p.end <= n.start && (before == nil || p.end > before.end) {
			before = p
		}
		if p.start >= n.end && (after == nil || p.start < after.start) {
			after = p
		}
	}
	if before != nil && !bytes.Contains(b[before.end:n.start], []byte("\n")) {
		return before
	}
	if after != nil && bytes.Count(b[n.end:after.start], []byte("\n")) <= 1 {
		return after
	}
	return nil
}

func (f *Manifest) problem(k string, v string) {
	if r := []rune(v); len(r) > 60 {
		v = string(r[:60]) + "…"
	}
	if s := T(k, "v", v); len(f.problems) < 12 && !slices.Contains(f.problems, s) {
		f.problems = append(f.problems, s)
	}
}

func (t *Text) set(lang, s string) {
	if *t == nil {
		*t = Text{}
	}
	(*t)[lang] = s
}

const numPat = `(-?\d+(?:\.\d+)?)`

var spanRe = regexp.MustCompile(`^` + numPat + `\s*(?:\.\.|to)\s*` + numPat + `$`)
var oneRe = regexp.MustCompile(`^` + numPat + `\s*(\.\.)?$`)
var pairSetRe = regexp.MustCompile(`^(\S+)\s*[ :=]\s*(\S+)$`)

func (f *Manifest) span(t tag, a, b **float64) {
	if m := spanRe.FindStringSubmatch(t.text); m != nil {
		x, _ := strconv.ParseFloat(m[1], 64)
		y, _ := strconv.ParseFloat(m[2], 64)
		lo, hi := math.Min(x, y), math.Max(x, y)
		*a, *b = &lo, &hi
		return
	}
	f.problem("pb_num", "@"+t.name+" "+t.text)
}

func (f *Manifest) stepOf(t tag) float64 {
	x, err := strconv.ParseFloat(t.text, 64)
	if err != nil || !(x > 0) || math.IsInf(x, 0) {
		f.problem("pb_num", "@step "+t.text)
		return 0
	}
	return x
}

// read ajoute au Manifest ce que dit un commentaire. s est le réglage qu'il décrit, s'il y en a un.
func (f *Manifest) read(text string, s *Setting) {
	tags, _, odd := tagsOf(text)
	for _, o := range odd {
		f.problem("pb_tag", o)
	}
	key, ps, sect, beside := "", (*Preset)(nil), Text(nil), s != nil
	keep := func() {
		if key != "" {
			f.Settings[key] = *s
		}
	}
	for _, t := range tags {
		if t.name == "section" {
			if t.lang == "" { // une section vide ferme la précédente
				keep()
				if sect = nil; t.text != "" {
					sect = Text{}
				}
				if !beside {
					key, ps, s = "", nil, nil
				}
			}
			if sect != nil && t.text != "" {
				sect.set(t.lang, t.text)
			}
			if beside && s != nil {
				s.Section = sect
			}
			continue
		}
		if t.text == "" && t.name != "advanced" && t.name != "setting" { // modèle pas encore rempli
			if t.name == "preset" && t.lang == "" {
				keep()
				key, ps, s = "", nil, nil
			}
			continue
		}
		if slices.Contains(headTags, t.name) && t.name != "preset" {
			keep()
			key, ps, s = "", nil, nil
		}
		if t.name == "setting" {
			f.rank[t.text] = len(f.rank) + 1
		}
		switch t.name {
		case "mod":
			f.Name.set(t.lang, t.text)
			continue
		case "about":
			f.Description.set(t.lang, t.text)
			continue
		case "author":
			f.Author = t.text
			continue
		case "nexus":
			f.Nexus, _ = strconv.Atoi(regexp.MustCompile(`\d+$`).FindString(t.text))
			continue
		case "group":
			id, n, _ := strings.Cut(t.text, " ")
			g := f.Groups[id]
			g.set(t.lang, strings.TrimSpace(strings.TrimPrefix(n, "=")))
			f.Groups[id] = g
			continue
		case "setting":
			key = t.text
			x := f.Settings[key]
			if s = &x; sect != nil {
				s.Section = sect
			}
			continue
		case "preset":
			if t.lang != "" { // le nom traduit du préréglage en cours
				if ps != nil {
					ps.Name.set(t.lang, t.text)
				} else {
					f.problem("pb_ctx", "@preset."+t.lang)
				}
				continue
			}
			keep()
			key, s = "", nil
			ps = f.preset(t.text)
			continue
		}
		if ps != nil && t.name == "info" {
			ps.Info.set(t.lang, t.text)
			continue
		}
		if s == nil && ps == nil && t.name == "step" { // hors de tout réglage : le pas par défaut du mod
			f.Step = f.stepOf(t)
			continue
		}
		if s == nil {
			f.problem("pb_ctx", "@"+t.name)
			continue
		}
		switch t.name {
		case "label":
			s.Label.set(t.lang, t.text)
		case "info":
			s.Info.set(t.lang, t.text)
		case "warning":
			s.Warning.set(t.lang, t.text)
		case "unit":
			s.Unit = t.text
		case "vanilla":
			v := []byte(strconv.Quote(t.text))
			s.Vanilla = (*jsonRaw)(&v)
		case "advanced":
			y := t.text != "no" && t.text != "false"
			s.Advanced = &y
		case "step":
			s.Step = f.stepOf(t)
		case "range":
			f.span(t, &s.Low, &s.High)
		case "limits":
			f.span(t, &s.Min, &s.Max)
		}
	}
	keep()
}

// preset lit « Nom = x0.5 », « Nom = vanilla » ou « Nom = Reglage 5, AUTRE/Reglage 8 ».
func (f *Manifest) preset(s string) *Preset {
	n, rule, ok := strings.Cut(s, "=")
	p := &Preset{Name: Text{"": strings.TrimSpace(n)}, Values: map[string]jsonRaw{}}
	for _, r := range strings.Split(rule, ",") {
		r = strings.TrimSpace(r)
		if r == "" {
			continue
		}
		one := 1.0
		if strings.EqualFold(r, "vanilla") {
			p.Factor = &one
		} else if x, err := strconv.ParseFloat(strings.TrimPrefix(strings.ToLower(r), "x"), 64); err == nil && strings.HasPrefix(strings.ToLower(r), "x") && x >= 0 && x < 1e6 {
			p.Factor = &x
		} else if m := pairSetRe.FindStringSubmatch(r); m != nil {
			p.Values[m[1]] = jsonRaw(strconv.Quote(m[2]))
		} else {
			ok = false
		}
	}
	if !ok || p.Factor == nil && len(p.Values) == 0 {
		f.problem("pb_rule", "@preset "+s)
		return nil
	}
	f.Presets = slices.DeleteFunc(f.Presets, func(q *Preset) bool { return q.Name[""] == p.Name[""] })
	f.Presets = append(f.Presets, p)
	return p
}

// gather lit les commentaires d'un fichier qui décrivent le mod entier.
func (f *Manifest) gather(b []byte, lua bool) bool {
	found := false
	for _, n := range notesOf(b, lua) {
		found = true
		if t, _, _ := tagsOf(n.text); slices.Contains(headTags, t[0].name) {
			f.read(n.text, nil)
		}
	}
	return found
}

// attach lit les commentaires placés à côté d'une valeur.
func (f *Manifest) attach(b []byte, lua bool, ps []*Param) {
	for _, n := range notesOf(b, lua) {
		t, _, _ := tagsOf(n.text)
		if slices.Contains(headTags, t[0].name) {
			continue
		}
		if p := n.owner(b, ps); p != nil {
			s := f.at[p]
			f.read(n.text, &s)
			f.at[p] = s
		} else {
			f.read(n.text, nil) // seul un @step a un sens ici
		}
	}
}

// infosName est le fichier texte qu'un auteur peut livrer pour laisser son code intact.
const infosName = "nmsMCM_infos.txt"

func isInfos(name string) bool { // Windows cache souvent l'extension : « .txt.txt » arrive vite
	n := strings.ToLower(name)
	return strings.HasPrefix(n, "nmsmcm_infos") && strings.HasSuffix(n, ".txt")
}

func (f *Manifest) infos(b []byte) bool {
	b = bytes.TrimPrefix(b, []byte("\xef\xbb\xbf"))
	s := string(b)
	if !utf8.Valid(b) { // enregistré en ANSI par un vieux Bloc-notes
		r := make([]rune, len(b))
		for i, c := range b {
			r[i] = rune(c)
		}
		s = string(r)
	}
	if t, _, _ := tagsOf(s); len(t) == 0 {
		return false
	}
	f.read(s, nil)
	return true
}

func newManifest() *Manifest {
	return &Manifest{Groups: map[string]Text{}, Settings: map[string]Setting{}, at: map[*Param]Setting{}, rank: map[string]int{}}
}

// --- Le score de compatibilité ---

type Part struct {
	Key string  `json:"key"`
	Got float64 `json:"got"`
	Max float64 `json:"max"`
}

type Score struct {
	Total    int      `json:"total"`
	Parts    []Part   `json:"parts"`
	Problems []string `json:"problems,omitempty"`
}

// score mesure ce qu'un mod raconte à l'outil. Un mod ordinaire, bien lu, part de 50.
func (m *Mod) score() *Score {
	if m.Tool || m.Empty {
		return nil
	}
	var n, num, info, label, game, span, two float64
	add := func(c bool, x *float64) {
		if c {
			*x++
		}
	}
	for _, p := range m.Params {
		if p.Advanced {
			continue
		}
		n++
		add(p.langs > 0, &info)
		add(p.langs > 1, &two)
		add(p.named, &label)
		add(p.Game != "", &game)
		if p.Kind == "int" || p.Kind == "float" {
			num++
			add(p.ranged, &span)
		}
	}
	if n == 0 {
		return nil // rien à régler : un score n'aurait pas de sens
	}
	s := &Score{}
	sum := 0.0
	part := func(k string, max, share float64) {
		g := math.Round(max*share*10) / 10
		s.Parts = append(s.Parts, Part{k, g, max})
		sum += g
	}
	part("base", 50, 1)
	part("info", 15, info/n)
	if num > 0 {
		part("range", 10, span/num)
	} else {
		part("range", 10, info/n) // que des interrupteurs : les explications suffisent
	}
	part("label", 5, label/n)
	part("vanilla", 5, game/n)
	yes := func(c bool) float64 {
		if c {
			return 1
		}
		return 0
	}
	part("presets", 5, yes(len(m.Presets) > 0))
	part("about", 5, yes(m.told)/2+yes(m.Author != "")/2)
	part("langs", 5, two/n)
	s.Total = int(math.Floor(sum + 1e-9)) // 100 seulement si tout y est
	if m.file != nil {
		s.Problems = m.file.problems
	}
	return s
}
