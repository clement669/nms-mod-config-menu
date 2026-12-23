package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"unicode"
)

// Param est un réglage affiché. Les champs non exportés servent à l'écriture.
type Param struct {
	ID       string   `json:"id"`
	Name     string   `json:"name"`
	Label    string   `json:"label"`
	Value    string   `json:"value"`
	Kind     string   `json:"kind"` // bool, int, float, text
	Group    string   `json:"group"`
	Detail   string   `json:"detail,omitempty"`
	Help     string   `json:"help"`
	Warn     string   `json:"warn,omitempty"`
	GameBy   bool     `json:"gameBy"` // valeur sans mod donnée par l'auteur
	Auto     bool     `json:"auto"`
	Guess    bool     `json:"guess"`
	Advanced bool     `json:"advanced"`
	Orig     string   `json:"orig"`
	Game     string   `json:"game,omitempty"`
	Unit     string   `json:"unit,omitempty"`
	Comment  string   `json:"comment,omitempty"`
	Section  string   `json:"section,omitempty"` // rangement voulu par l\'auteur
	Min      *float64 `json:"min,omitempty"`
	Max      *float64 `json:"max,omitempty"`
	Low      *float64 `json:"low,omitempty"` // bornes conseillées, dépassables
	High     *float64 `json:"high,omitempty"`
	Step     float64  `json:"step,omitempty"`
	Doc      string   `json:"doc,omitempty"`  // langue d'une explication venue d'un joueur
	Source   string   `json:"source"`         // exml ou lua
	Twin     bool     `json:"twin"`           // aussi présent dans le script AMUMSS
	Lost     string   `json:"lost,omitempty"` // choix du joueur effacé par une mise à jour
	Kept     bool     `json:"kept"`
	Neg      bool     `json:"neg"` // consommation : négative dans le fichier, positive à l'écran

	path, sha, base, key string
	langs                int    // langues dans lesquelles l'auteur explique ce réglage
	named                bool   // l'auteur lui a donné un nom
	ranged               bool   // l'auteur a donné les deux bouts d'une plage
	rawGroup             string // identifiant du groupe dans le fichier
	start, end           int
	twins                []*Param
}

// dictParam réunit le texte traduit et les limites d'un réglage connu.
type dictParam struct {
	L, H, W, G, U       string
	Min, Max, Low, High *float64
	S                   float64
	A                   bool // réglage technique
	I                   bool // déduit, sans documentation
}

const maxFile = 1 << 20
const maxParams = 250

func sum(b []byte) string { h := sha256.Sum256(b); return hex.EncodeToString(h[:]) }

var numRe = regexp.MustCompile(`^-?\d+(\.\d+)?$`)

func kindOf(v string) string {
	l := strings.ToLower(v)
	if l == "true" || l == "false" {
		return "bool"
	}
	if numRe.MatchString(v) {
		if strings.Contains(v, ".") {
			return "float"
		}
		return "int"
	}
	return "text"
}

var tagRe = regexp.MustCompile(`<Property name="([^"]*)"([^>]*?)(/?)>|</Property>`)
var attrRe = regexp.MustCompile(`(\w+)="([^"]*)"`)

type node struct{ name, id string }

// parseEXML lit les valeurs simples d'un correctif EXML. Le second résultat
// compte les valeurs quand le fichier est trop gros pour être affiché.
func parseEXML(path string, b []byte) ([]*Param, int) {
	out, n := parseTree(path, b)
	if n > maxParams {
		return nil, n
	}
	return out, n
}

// parseTree lit toutes les valeurs d'un fichier, sans limite de nombre.
func parseTree(path string, b []byte) ([]*Param, int) {
	base := baseName(path)
	var st []node
	var out []*Param
	seen := map[string]int{}
	// Les balises viennent dans l'ordre : il suffit de suivre le commentaire courant.
	from, to := -1, 0
	inComment := func(pos int) bool {
		for to >= 0 && to <= pos {
			i := bytes.Index(b[to:], []byte("<!--"))
			if i < 0 {
				from, to = len(b), -1
				break
			}
			from = to + i
			if e := bytes.Index(b[from:], []byte("-->")); e >= 0 {
				to = from + e + 3
			} else {
				to = len(b)
			}
		}
		return to >= 0 && pos >= from
	}
	for _, m := range tagRe.FindAllSubmatchIndex(b, -1) {
		if m[2] < 0 {
			if len(st) > 0 {
				st = st[:len(st)-1]
			}
			continue
		}
		if inComment(m[0]) {
			continue
		}
		name := string(b[m[2]:m[3]])
		var val, id string
		vs, ve, hasVal, removed := 0, 0, false, false
		for _, a := range attrRe.FindAllSubmatchIndex(b[m[4]:m[5]], -1) {
			k := string(b[m[4]+a[2] : m[4]+a[3]])
			v := string(b[m[4]+a[4] : m[4]+a[5]])
			switch k {
			case "value":
				val, vs, ve, hasVal = v, m[4]+a[4], m[4]+a[5], true
			case "_id":
				id = v
			case "_remove":
				removed = true
			}
		}
		self := m[7] > m[6]
		if !self {
			st = append(st, node{name, id})
			continue
		}
		parent := ""
		if len(st) > 0 {
			parent = st[len(st)-1].name
		}
		if !hasVal || removed || name == parent || strings.EqualFold(name, "ID") || name == "Name" || name == "Filename" {
			continue
		}
		k := kindOf(val)
		if k == "text" && (strings.ContainsAny(val, "/\\") || len(val) > 80) {
			continue
		}
		grp, chain := "", ""
		for _, n := range st {
			chain += "/" + n.name
			if n.id != "" {
				chain += "[" + n.id + "]"
				if grp == "" {
					grp = n.id
				}
			}
		}
		key := base + chain + "/" + name
		seen[key]++
		out = append(out, &Param{Name: name, Value: val, Kind: k, Group: grp, rawGroup: grp, Source: "exml", Advanced: k == "text",
			path: path, base: base, key: fmt.Sprintf("%s#%d", key, seen[key]), start: vs, end: ve})
	}
	return out, len(out)
}

func baseName(p string) string {
	n := strings.ToUpper(filepath.Base(strings.ReplaceAll(p, "\\", "/")))
	for _, s := range []string{".EXML", ".MBIN", ".MXML"} {
		n = strings.TrimSuffix(n, s)
	}
	return n
}

var topRe = regexp.MustCompile(`(?m)^([A-Za-z_]\w*)[ \t]*=[ \t]*(?:"([^"\n]*)"|(-?\d+(?:\.\d+)?|true|false))[ \t]*,?[ \t]*(?:--[ \t]*(.*?))?\r?$`)
var vctRe = regexp.MustCompile(`(?:\["VALUE_CHANGE_TABLE"\]|\bVALUE_CHANGE_TABLE|\["VCT"\]|\bVCT)\s*=\s*\{`)
var skwRe = regexp.MustCompile(`(?:SPECIAL_KEY_WORDS|SKW)"?\]?\s*=\s*\{`)
var pairRe = regexp.MustCompile(`\{\s*"([^"\n]+)"\s*,\s*"([^"\n]*)"\s*,?\s*\}(?:\s*,)?[ \t]*(?:--[ \t]*([^\r\n]*))?`)
var srcRe = regexp.MustCompile(`MBIN_FILE_SOURCE"?\]?\s*=\s*\{?\s*"([^"]+)"`)
var gameNameRe = regexp.MustCompile(`--\s*Name in Game:\s*([^\r\n]+)`)
var strRe = regexp.MustCompile(`"([^"\n]*)"`)
var descRe = regexp.MustCompile(`MOD_DESCRIPTION"?\]?\s*=\s*"([^"\n]*)"|(?m)^BaseDescription\s*=\s*"([^"\n]*)"`)
var metaRe = regexp.MustCompile(`(?i)author|version|description|modname|filename|_entry$`)

// blank remplace les commentaires Lua par des espaces, à longueur égale.
func blank(b []byte) []byte {
	o := append([]byte(nil), b...)
	inStr := false
	for i := 0; i < len(o); i++ {
		if o[i] == '\n' {
			inStr = false
		}
		if o[i] == '"' {
			inStr = !inStr
		}
		if !inStr && i+1 < len(o) && o[i] == '-' && o[i+1] == '-' {
			if i+3 < len(o) && o[i+2] == '[' && o[i+3] == '[' {
				for ; i < len(o) && !(o[i] == ']' && i+1 < len(o) && o[i+1] == ']'); i++ {
					if o[i] != '\n' {
						o[i] = ' '
					}
				}
				i--
				if i+2 < len(o) {
					o[i+1], o[i+2] = ' ', ' '
				}
				continue
			}
			for ; i < len(o) && o[i] != '\n' && o[i] != '\r'; i++ {
				o[i] = ' '
			}
		}
	}
	return o
}

func closing(b []byte, open int) int {
	d, inStr := 0, false
	for i := open; i < len(b); i++ {
		switch b[i] {
		case '"':
			inStr = !inStr
		case '\n':
			inStr = false
		case '{':
			if !inStr {
				d++
			}
		case '}':
			if !inStr {
				if d--; d == 0 {
					return i
				}
			}
		}
	}
	return -1
}

func lastBefore(ms [][]int, pos int) []int {
	var r []int
	for _, m := range ms {
		if m[0] >= pos {
			break
		}
		r = m
	}
	return r
}

func parseLua(path string, b []byte) ([]*Param, string) {
	desc := ""
	if m := descRe.FindSubmatch(b); m != nil {
		desc = string(m[1]) + string(m[2])
	}
	c := blank(b)
	var out []*Param
	seen := map[string]int{}
	add := func(p *Param) {
		k := "lua:" + p.base + "/" + p.Group + "/" + p.Detail + "/" + p.Name
		seen[k]++
		p.key, p.path, p.Source = fmt.Sprintf("%s#%d", k, seen[k]), path, "lua"
		p.Kind = kindOf(p.Value)
		out = append(out, p)
	}
	for _, m := range topRe.FindAllSubmatchIndex(b, -1) {
		if c[m[2]] == ' ' {
			continue
		}
		name := string(b[m[2]:m[3]])
		s, e := m[4], m[5]
		if s < 0 {
			s, e = m[6], m[7]
		}
		v := string(b[s:e])
		if metaRe.MatchString(name) || kindOf(v) == "text" {
			continue
		}
		cm := ""
		if m[8] >= 0 {
			cm = string(b[m[8]:m[9]])
		} else {
			cm = commentAbove(b, m[0])
		}
		add(&Param{Name: name, Value: v, Comment: cm, start: s, end: e})
	}
	srcs, names, skws := srcRe.FindAllSubmatchIndex(c, -1), gameNameRe.FindAllSubmatchIndex(b, -1), skwRe.FindAllIndex(c, -1)
	prev := 0
	for _, m := range vctRe.FindAllIndex(c, -1) {
		end := closing(c, m[1]-1)
		if end < 0 {
			continue
		}
		src := lastBefore(srcs, m[0])
		if src == nil {
			prev = end
			continue
		}
		base := baseName(string(b[src[2]:src[3]]))
		grp := ""
		if n := lastBefore(names, m[0]); n != nil && n[0] > src[0] {
			grp = strings.TrimSpace(string(b[n[2]:n[3]]))
		}
		if strings.EqualFold(grp, "unknown") {
			grp = ""
		}
		var words []string
		if k := lastBefore(skws, m[0]); k != nil && k[0] > prev && k[0] > src[0] {
			if e := closing(c, k[1]-1); e > 0 {
				seg := c[k[1]:e]
				if i := strings.IndexByte(string(seg), '}'); i >= 0 {
					seg = seg[:i]
				}
				for _, w := range strRe.FindAllSubmatch(seg, -1) {
					words = append(words, string(w[1]))
				}
			}
		}
		for _, q := range pairRe.FindAllSubmatchIndex(b[m[1]:end+1], -1) {
			o := m[1]
			if c[o+q[0]] == ' ' {
				continue
			}
			name, v := string(b[o+q[2]:o+q[3]]), string(b[o+q[4]:o+q[5]])
			if kindOf(v) == "text" && v != "" {
				continue
			}
			p := &Param{Name: name, Value: v, Group: grp, base: base, start: o + q[4], end: o + q[5]}
			if q[6] >= 0 {
				p.Comment = strings.TrimSpace(string(b[o+q[6] : o+q[7]]))
			}
			if strings.EqualFold(name, "VALUE") && len(words) > 0 {
				p.Name = words[len(words)-1]
			}
			for i := 0; i+1 < len(words); i += 2 {
				if words[i] == "Name" && !strings.HasPrefix(words[i+1], "LOD") && words[i+1] != "HIDEINABAND" && words[i+1] != p.Name {
					p.Detail = words[i+1]
				}
			}
			add(p)
		}
		prev = end
	}
	return out, desc
}

func commentAbove(b []byte, pos int) string {
	lines := strings.Split(string(b[:pos]), "\n")
	var got []string
	for i := len(lines) - 2; i >= 0; i-- {
		l := strings.TrimSpace(lines[i])
		if !strings.HasPrefix(l, "--") || strings.HasPrefix(l, "--[[") {
			break
		}
		if t := strings.Trim(l, "- "); t != "" {
			got = append([]string{t}, got...)
		}
	}
	return strings.Join(got, " ")
}

func splitWords(n string) []string {
	var w []string
	cur := ""
	r := []rune(n)
	for i, c := range r {
		if c == '_' || c == ' ' || c == '-' {
			if cur != "" {
				w = append(w, cur)
			}
			cur = ""
			continue
		}
		if i > 0 && unicode.IsUpper(c) && !unicode.IsUpper(r[i-1]) && cur != "" {
			w = append(w, cur)
			cur = ""
		}
		cur += string(c)
	}
	if cur != "" {
		w = append(w, cur)
	}
	return w
}

var offWords = map[string]bool{"disable": true, "disabled": true, "hide": true, "no": true, "skip": true, "block": true, "ignore": true}
var onWords = map[string]bool{"allow": true, "enable": true, "enabled": true, "use": true, "can": true, "is": true, "show": true, "has": true, "should": true}
var smallWords = map[string]bool{"of": true, "to": true, "in": true, "on": true, "the": true, "for": true, "and": true, "from": true, "with": true, "per": true, "by": true, "when": true}

// guess compose une phrase à partir du nom, ou avoue qu'il n'est pas assez clair.
// Beaucoup d'auteurs notent la valeur du jeu : « original 40 », « default = 1.5 ».
var origRe = regexp.MustCompile(`(?i)\b(?:original(?:ly)?|default|vanilla|was)\b(?:\s+(?:value|is|was|game))*\s*[:=(]*\s*(-?\d+(?:\.\d+)?|true|false)\b`)

// kinds relie la fin d'un nom à ce que fait la valeur quand elle monte.
var kinds = []struct {
	key   string
	words []string
}{
	{"guess_mult", []string{"multiplier", "mul", "mult", "factor", "modifier", "scaler"}},
	{"guess_chance", []string{"chance", "probability", "odds", "frequency", "percent", "percentage", "pct"}},
	{"guess_cost", []string{"cost", "price"}},
	{"guess_dmg", []string{"damage"}},
	{"guess_time", []string{"time", "duration", "delay", "cooldown", "timeout", "timer", "interval", "seconds"}},
	{"guess_speed", []string{"speed", "acceleration", "velocity"}},
	{"guess_dist", []string{"distance", "dist", "range", "radius", "height", "width", "length", "size", "scale", "depth"}},
	{"guess_max", []string{"limit"}},
}

func kindKey(p *Param) string {
	w := splitWords(strings.ToLower(strings.Join(splitWords(p.Name), "_")))
	for i := len(w) - 1; i >= 0; i-- { // le dernier mot connu décrit la valeur
		for _, k := range kinds {
			for _, x := range k.words {
				if w[i] == x {
					return k.key
				}
			}
		}
	}
	for _, x := range w {
		if x == "max" || x == "maximum" {
			return "guess_max"
		}
	}
	return "guess_num"
}

func (d *dict) guess(p *Param) string {
	var sujet []string
	seen := map[string]bool{}
	inconnus, sens := 0, 0
	for _, w := range splitWords(p.Name) {
		l := strings.ToLower(w)
		switch {
		case offWords[l] && p.Kind == "bool":
			sens = -1
		case onWords[l] && p.Kind == "bool":
			if sens == 0 {
				sens = 1
			}
		case smallWords[l] || len(l) < 2 || numRe.MatchString(l):
		default:
			t := d.Words[l]
			if t == "" {
				inconnus++
			} else if !seen[t] {
				seen[t] = true
				sujet = append(sujet, t)
			}
		}
	}
	if len(sujet) == 0 || inconnus > len(sujet) {
		return T("guess_none")
	}
	s := strings.Join(sujet, ", ")
	switch {
	case p.Kind == "bool" && sens < 0:
		return T("guess_off", "w", s)
	case p.Kind == "bool":
		return T("guess_on", "w", s)
	}
	return T(kindKey(p), "w", s)
}

// describe ajoute le libellé et l'explication en français.
func (d *dict) describe(p *Param) {
	if e, ok := d.Params[p.Name]; ok {
		g := p.Game
		p.Label, p.Help, p.Warn, p.Game, p.Unit, p.Min, p.Max, p.Step = e.L, e.H, e.W, e.G, e.U, e.Min, e.Max, e.S
		if g != "" {
			p.Game = g
		}
		p.Low, p.High = e.Low, e.High
		p.Advanced = p.Advanced || e.A
		p.Guess = e.I
	} else {
		p.Auto = true
		p.Label = strings.Join(splitWords(p.Name), " ")
		p.Help = d.guess(p)
	}
	if p.Source == "exml" && (p.Kind == "int") && p.Value != "" && (p.Name == "Rate" || p.Name == "DependentRate") {
		if v, _ := strconv.Atoi(p.Value); v < 0 {
			p.Label, p.Neg = T("use_l"), true
			p.Help, p.Warn = T("use_h"), T("use_w")
			z := 0.0
			p.Max = &z
		}
	}
	if p.Game == "" && p.Kind != "text" {
		if m := origRe.FindStringSubmatch(p.Comment); m != nil && kindOf(m[1]) != "text" && (kindOf(m[1]) == "bool") == (p.Kind == "bool") {
			p.Game, p.GameBy = m[1], true
		}
	}
	if t := d.Objects[p.Group]; t != "" {
		p.Group = t
	} else if t := d.Lights[p.Group]; t != "" {
		p.Group = t
	}
	if p.Group == "" {
		if strings.HasSuffix(p.base, ".GLOBAL") {
			p.Group = T("g_general")
		} else if p.base == "" {
			p.Group = T("g_script")
		} else {
			p.Group = strings.TrimSuffix(strings.TrimSuffix(p.base, ".SCENE"), ".ENTITY")
			if t := d.Lights[p.Group]; t != "" {
				p.Group = t
			}
		}
	}
}

// checkValue contrôle et met en forme une valeur saisie.
func checkValue(p *Param, v string) (string, error) {
	v = strings.TrimSpace(v)
	switch p.Kind {
	case "bool":
		l := strings.ToLower(v)
		if l != "true" && l != "false" {
			return "", errors.New(T("e_bool", "l", p.Label))
		}
		if p.Value != strings.ToLower(p.Value) {
			l = strings.ToUpper(l[:1]) + l[1:]
			if p.Value == strings.ToUpper(p.Value) {
				l = strings.ToUpper(l)
			}
		}
		return l, nil
	case "int", "float":
		v = strings.Replace(v, ",", ".", 1)
		if !numRe.MatchString(v) {
			return "", errors.New(T("e_num", "l", p.Label))
		}
		f, _ := strconv.ParseFloat(v, 64)
		if p.Min != nil && f < *p.Min || p.Max != nil && f > *p.Max {
			return "", errors.New(T("e_range", "l", p.Label, "v", v))
		}
		if p.Kind == "int" {
			if f != float64(int64(f)) {
				return "", errors.New(T("e_int", "l", p.Label))
			}
			return strconv.FormatInt(int64(f), 10), nil
		}
		dec := len(p.Value) - strings.IndexByte(p.Value, '.') - 1
		if i := strings.IndexByte(v, '.'); i >= 0 && len(v)-i-1 > dec {
			dec = min(len(v)-i-1, 6)
		}
		return strconv.FormatFloat(f, 'f', dec, 64), nil
	}
	if len(v) > 200 || strings.ContainsAny(v, "\"<>&\\\r\n") {
		return "", errors.New(T("e_char", "l", p.Label))
	}
	return v, nil
}

var contentRe = regexp.MustCompile(`REWARD|DIALOG|SPAWNTABLE|PURCHASEABLE|PRODUCT|SAVEDATA|COSTSTABLE|PARTSDATA|PARTSTABLE|LEVELLED|RECIPE|WORDTABLE|WIKI`)

const maxPlain = 30

// sortParams sépare les vrais réglages du contenu ajouté par le mod (articles,
// dialogues, personnages). Il rend les réglages et le nombre de valeurs écartées.
func (d *dict) sortParams(ps []*Param) ([]*Param, int) {
	var keep, plain []*Param
	for _, p := range ps {
		e, ok := d.Params[p.Name]
		if ok && !e.A && !e.I || strings.HasSuffix(p.base, ".GLOBAL") {
			keep = append(keep, p)
		} else {
			plain = append(plain, p)
		}
	}
	// Une poignée de valeurs inconnues reste visible ; une longue liste est du contenu.
	n := 0
	for _, p := range plain {
		if !d.Params[p.Name].A {
			n++
		}
	}
	if n > maxPlain || contentRe.MatchString(baseOf(ps)) && len(keep) == 0 {
		return keep, len(plain)
	}
	return ps, 0
}

func baseOf(ps []*Param) string {
	if len(ps) == 0 {
		return ""
	}
	return ps[0].base
}

func readSmall(p string) []byte {
	st, err := os.Stat(p)
	if err != nil || st.Size() > maxFile {
		return nil
	}
	b, _ := os.ReadFile(p)
	return b
}
