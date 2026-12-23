package main

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"hash/maphash"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
)

// Deux mods qui touchent la même valeur se gênent ; deux mods qui touchent le
// même fichier, pas forcément. On compare donc valeur par valeur. Certaines
// tables pèsent plusieurs mégaoctets : ce lecteur évite les expressions régulières.

type leaf struct {
	group string // identifiant de l'objet, s'il y en a un
	name  string
	where string // chemin lisible dans le fichier
	val   string
}

var seedH = maphash.MakeSeed()

func sumLevel(up uint64, name, key []byte, index bool) uint64 {
	var h maphash.Hash
	var u [8]byte
	h.SetSeed(seedH)
	binary.LittleEndian.PutUint64(u[:], up)
	h.Write(u[:])
	h.Write(name)
	h.WriteByte(0)
	if index {
		h.WriteByte('#')
	}
	h.Write(key)
	return h.Sum64()
}

// walkLeaves donne chaque valeur dont la place dans le fichier est certaine.
func walkLeaves(b []byte, f func(h uint64, l func() leaf, val []byte)) {
	type lvl struct {
		name, id []byte
		h        uint64
		lost     bool // élément ajouté sans identifiant : sa place n'est pas certaine
	}
	st := make([]lvl, 0, 24)
	attr := func(t []byte, k string) []byte {
		i := bytes.Index(t, []byte(k))
		if i < 0 || i > 0 && t[i-1] != ' ' {
			return nil
		}
		t = t[i+len(k):]
		if e := bytes.IndexByte(t, '"'); e >= 0 {
			return t[:e]
		}
		return nil
	}
	for i := 0; ; {
		s := bytes.IndexByte(b[i:], '<')
		if s < 0 {
			return
		}
		i += s
		if bytes.HasPrefix(b[i:], []byte("<!--")) {
			e := bytes.Index(b[i:], []byte("-->"))
			if e < 0 {
				return
			}
			i += e + 3
			continue
		}
		e := bytes.IndexByte(b[i:], '>')
		if e < 0 {
			return
		}
		t := b[i : i+e]
		i += e + 1
		if bytes.HasPrefix(t, []byte("</Property")) {
			if len(st) > 0 {
				st = st[:len(st)-1]
			}
			continue
		}
		if !bytes.HasPrefix(t, []byte("<Property ")) {
			continue
		}
		name, val, id, idx := attr(t, `name="`), attr(t, `value="`), attr(t, `_id="`), attr(t, `_index="`)
		self := t[len(t)-1] == '/'
		var up lvl
		if len(st) > 0 {
			up = st[len(st)-1]
		}
		key := id
		if key == nil {
			key = idx
		}
		item := len(st) > 0 && bytes.Equal(up.name, name)
		n := lvl{name, id, sumLevel(up.h, name, key, id == nil && idx != nil), up.lost || item && key == nil}
		if !self {
			st = append(st, n)
			continue
		}
		// Un objet ajouté sans _id se reconnaît à son propre champ ID.
		if k := len(st) - 1; k >= 0 && string(name) == "ID" && st[k].id == nil && len(val) > 0 {
			o, ph, pl := &st[k], uint64(0), false
			if k > 0 {
				ph, pl = st[k-1].h, st[k-1].lost
			}
			if o.lost && !pl {
				o.id, o.lost, o.h = val, false, sumLevel(ph, o.name, val, false)
			}
		}
		if n.lost || val == nil || bytes.Contains(t, []byte(`_remove="true"`)) || string(name) == "ID" {
			continue
		}
		f(n.h, func() leaf {
			l := leaf{name: string(name), val: unxml(string(val))}
			var w []string
			for _, x := range st {
				p := string(x.name)
				if x.id != nil {
					p += "[" + string(x.id) + "]"
					if l.group == "" {
						l.group = string(x.id)
					}
				}
				if len(w) == 0 || w[len(w)-1] != string(x.name) || x.id != nil {
					w = append(w, p)
				}
			}
			l.where = strings.Join(append(w, l.name), " / ")
			return l
		}, val)
	}
}

// modFile est un fichier du jeu fourni par un mod.
type modFile struct {
	rel, path string // rel : place dans le jeu, en majuscules et sans extension
	whole     bool   // remplace tout le fichier, au lieu d'en changer des valeurs
	stamp     string
}

type ClashItem struct {
	Group string   `json:"group"`
	Label string   `json:"label"`
	Where string   `json:"where"`
	Vals  []string `json:"vals"` // une par mod, dans l'ordre de Clash.Mods ; vide si le mod n'y touche pas
	Kind  string   `json:"kind"`
	Neg   bool     `json:"neg"`
	Game  string   `json:"game,omitempty"` // ce que le jeu a vraiment gardé
}

type Clash struct {
	Mods  []string    `json:"mods"` // identifiants, le mod prioritaire d'abord
	File  string      `json:"file"`
	Kind  string      `json:"kind"` // values, whole ou mixed
	Sure  bool        `json:"sure"` // l'ordre est connu du jeu
	Count int         `json:"count"`
	Items []ClashItem `json:"items,omitempty"`
}

const maxClash = 60 // valeurs détaillées par conflit

type clashCache struct {
	key string
	val []Clash
}

var wholeExt = []string{".mbin", ".mbin.pc", ".dds", ".wem", ".bnk", ".ttf", ".spv", ".bin"}

// asGameFile dit si un fichier de mod vise un fichier du jeu, et comment.
func asGameFile(rel string) (string, bool, bool) {
	r := strings.ToUpper(filepath.ToSlash(rel))
	if !strings.Contains(r, "/") {
		return "", false, false // à la racine : notice, image, infos…
	}
	if x := strings.TrimSuffix(r, ".EXML"); x != r {
		return x, false, true
	}
	for _, e := range wholeExt {
		if x := strings.TrimSuffix(r, strings.ToUpper(e)); x != r {
			if e == ".mbin" {
				return x, true, true
			}
			return r, true, true
		}
	}
	return "", false, false
}

// clashes compare les mods activés, valeur par valeur.
func (a *App) clashes(mods []*Mod) []Clash {
	l := []*Mod{}
	for _, m := range mods {
		if m.Enabled && !m.Tool && !m.Empty {
			l = append(l, m)
		}
	}
	// Le jeu donne la main au plus petit numéro ; un mod qu'il n'a pas encore vu passe après.
	sort.SliceStable(l, func(i, j int) bool {
		if l[i].Listed != l[j].Listed {
			return l[i].Listed
		}
		return l[i].Order < l[j].Order
	})
	type use struct {
		m *Mod
		f modFile
	}
	by, key := map[string][]use{}, a.lang
	for _, m := range l {
		for _, f := range m.files {
			by[f.rel] = append(by[f.rel], use{m, f})
		}
	}
	var rels []string
	for r, u := range by {
		n := map[*Mod]bool{}
		for _, x := range u {
			n[x.m] = true
		}
		if len(n) > 1 {
			rels = append(rels, r)
		}
	}
	sort.Strings(rels)
	export := func(rel string) string {
		return filepath.Join(a.modsDir(), "EXPORTED", filepath.FromSlash(rel)+".MXML")
	}
	stamp := func(p string) string {
		st, err := os.Stat(p)
		if err != nil {
			return "-"
		}
		return fmt.Sprint(st.ModTime().UnixNano(), ":", st.Size())
	}
	for _, r := range rels {
		key += "|" + r + stamp(export(r))
		for _, u := range by[r] {
			key += ";" + u.m.ID + u.f.stamp + fmt.Sprint(u.m.Order, u.m.Listed)
		}
	}
	key += stamp(a.settingsFile())
	if a.clash.key == key {
		return a.clash.val
	}
	out := []Clash{}
	for _, rel := range rels {
		us := by[rel]
		var whole, vals []use
		for _, u := range us {
			if u.f.whole {
				whole = append(whole, u)
			} else {
				vals = append(vals, u)
			}
		}
		add := func(kind string, us []use) *Clash {
			c := Clash{File: rel, Kind: kind, Sure: true}
			seen := map[string]bool{}
			for _, u := range us {
				if !seen[u.m.ID] {
					c.Mods = append(c.Mods, u.m.ID)
					c.Sure = c.Sure && u.m.Listed
				}
				seen[u.m.ID] = true
			}
			if len(c.Mods) < 2 {
				return nil
			}
			out = append(out, c)
			return &out[len(out)-1]
		}
		if len(whole) > 0 && len(vals) > 0 {
			add("mixed", us)
		} else if len(whole) > 1 {
			// Deux copies identiques ne se gênent pas.
			first, same := readWhole(whole[0].f.path), true
			for _, u := range whole[1:] {
				same = same && first != nil && bytes.Equal(first, readWhole(u.f.path))
			}
			if !same {
				add("whole", whole)
			}
		}
		if len(vals) < 2 {
			continue
		}
		// Première lecture : qui touche à quoi. Seules les places disputées sont décrites.
		type holder struct {
			who int
			val string
		}
		held, fight := map[uint64]holder{}, map[uint64]map[int]string{}
		desc, order := map[uint64]leaf{}, []uint64{}
		for i, u := range vals {
			walkLeaves(readWhole(u.f.path), func(h uint64, d func() leaf, v []byte) {
				val := string(v)
				o, ok := held[h]
				if !ok {
					held[h] = holder{i, val}
					return
				}
				if vals[o.who].m == u.m || fight[h] == nil && sameValue(o.val, val) {
					return
				}
				if fight[h] == nil {
					fight[h] = map[int]string{o.who: o.val}
					desc[h] = d()
					order = append(order, h)
				}
				fight[h][i] = val
			})
		}
		if len(order) == 0 {
			continue
		}
		groups, keys := map[string][]uint64{}, []string{}
		for _, h := range order {
			k := ""
			for i := range vals {
				if _, ok := fight[h][i]; ok {
					k += fmt.Sprint(i, ",")
				}
			}
			if groups[k] == nil {
				keys = append(keys, k)
			}
			groups[k] = append(groups[k], h)
		}
		game := a.exported(mods, export(rel), order)
		for _, k := range keys {
			var who []int
			var us []use
			for i := range vals {
				if _, ok := fight[groups[k][0]][i]; ok {
					who, us = append(who, i), append(us, vals[i])
				}
			}
			c := add("values", us)
			if c == nil {
				continue
			}
			c.Count = len(groups[k])
			for _, h := range groups[k] {
				if len(c.Items) == maxClash {
					break
				}
				d := desc[h]
				p := &Param{Name: d.name, Value: d.val, Kind: kindOf(d.val), Group: d.group, Source: "exml", base: baseName(us[0].f.path)}
				a.d.describe(p)
				it := ClashItem{Group: p.Group, Label: p.Label, Where: d.where, Kind: p.Kind, Neg: p.Neg, Game: game[h]}
				for _, i := range who {
					it.Vals = append(it.Vals, unxml(fight[h][i]))
				}
				c.Items = append(c.Items, it)
			}
		}
	}
	a.clash = clashCache{key, out}
	return out
}

func readWhole(p string) []byte {
	if st, err := os.Stat(p); err != nil || st.Size() > 64<<20 {
		return nil
	}
	b, _ := os.ReadFile(p)
	return b
}

// exported lit ce que le jeu a gardé, s'il a écrit cette table après tous les changements.
func (a *App) exported(mods []*Mod, p string, want []uint64) map[uint64]string {
	st, err := os.Stat(p)
	if err != nil || st.Size() > 128<<20 {
		return nil
	}
	old := func(q string) bool {
		s, e := os.Stat(q)
		return e == nil && s.ModTime().After(st.ModTime())
	}
	if old(a.settingsFile()) {
		return nil
	}
	rel := strings.TrimSuffix(p, ".MXML")
	for _, m := range mods {
		for _, f := range m.files {
			if strings.HasSuffix(strings.ToUpper(filepath.ToSlash(rel)), "/"+f.rel) && old(f.path) {
				return nil
			}
		}
	}
	b, err := os.ReadFile(p)
	if err != nil {
		return nil
	}
	in, r := map[uint64]bool{}, map[uint64]string{}
	for _, h := range want {
		in[h] = true
	}
	walkLeaves(b, func(h uint64, _ func() leaf, v []byte) {
		if in[h] {
			r[h] = unxml(string(v))
		}
	})
	return r
}

// reorder donne la main à un mod sur d'autres : il passe juste devant le premier d'entre eux.
func reorder(b []byte, folder string, over []string) ([]byte, bool) {
	type ent struct {
		name string
		o    int
		at   int
	}
	var l []ent
	ms := entryRe.FindAllSubmatchIndex(b, -1)
	for i, x := range ms {
		o, _ := strconv.Atoi(string(b[x[4]:x[5]]))
		l = append(l, ent{unxml(string(b[x[2]:x[3]])), o, i})
	}
	sort.SliceStable(l, func(i, j int) bool { return l[i].o < l[j].o })
	from := slices.IndexFunc(l, func(e ent) bool { return strings.EqualFold(e.name, folder) })
	to := slices.IndexFunc(l, func(e ent) bool {
		return slices.ContainsFunc(over, func(f string) bool { return strings.EqualFold(f, e.name) })
	})
	if from < 0 || to < 0 || from < to {
		return b, false
	}
	x := l[from]
	l = slices.Insert(slices.Delete(l, from, from+1), to, x)
	rank := make([]int, len(ms))
	for i, e := range l {
		rank[e.at] = i
	}
	var r []byte
	last := 0
	for i, x := range ms {
		r = append(r, b[last:x[4]]...)
		r = strconv.AppendInt(r, int64(rank[i]), 10)
		last = x[5]
	}
	return append(r, b[last:]...), true
}

func (a *App) prefer(id string, over []string) error {
	if gameRunning() {
		return errRunning()
	}
	var win *Mod
	var names, folders []string
	for _, m := range a.cur.Mods {
		if m.ID == id {
			win = m
		} else if slices.Contains(over, m.ID) {
			names, folders = append(names, m.Name), append(folders, m.Folder)
		}
	}
	if win == nil {
		return errChanged()
	}
	p := a.settingsFile()
	b, err := os.ReadFile(p)
	if err != nil {
		return explain(err, p)
	}
	nb, done := reorder(b, win.Folder, folders)
	if !done {
		return errors.New(T("e_unlisted"))
	}
	return a.commit(win.Name, []string{T("bk_first", "m", strings.Join(names, ", "))}, map[string][]byte{p: nb})
}
