package main

import (
	"embed"
	"encoding/json"
	"sort"
	"strings"
	"sync/atomic"
)

//go:embed lang/*.json
var langFS embed.FS

//go:embed reglages.json
var metaJSON []byte

//go:embed contributions.json
var docsJSON []byte

// Lang est le contenu d'un fichier lang/xx.json.
type Lang struct {
	Name    string
	UI      map[string]string
	Mods    map[string]string
	Names   map[string]string
	Params  map[string]struct{ L, H, W string }
	Objects map[string]string
	Lights  map[string]string
	Words   map[string]string
}

// dict réunit les textes de la langue choisie et les limites des réglages.
type dict struct {
	Names   map[string]string // nom affiché des mods connus
	Descs   map[string]string
	Params  map[string]dictParam
	Objects map[string]string
	Lights  map[string]string
	Words   map[string]string
}

const fallback = "en"

var texts atomic.Pointer[Lang]

func readLang(id string) *Lang {
	b, err := langFS.ReadFile("lang/" + id + ".json")
	if err != nil {
		return nil
	}
	l := &Lang{}
	if json.Unmarshal(b, l) != nil {
		return nil
	}
	return l
}

type langName struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

func langNames() []langName {
	es, _ := langFS.ReadDir("lang")
	var r []langName
	for _, e := range es {
		id := strings.TrimSuffix(e.Name(), ".json")
		if l := readLang(id); l != nil {
			r = append(r, langName{id, l.Name})
		}
	}
	sort.Slice(r, func(i, j int) bool { return r[i].Name < r[j].Name })
	return r
}

func merge(base, over map[string]string) map[string]string {
	r := map[string]string{}
	for k, v := range base {
		r[k] = v
	}
	for k, v := range over {
		if v != "" {
			r[k] = v
		}
	}
	return r
}

type metaFile struct {
	Format int
	Mods   map[string]string
	Params map[string]dictParam
	Nexus  map[string]int
}

// add ajoute les explications d'un fichier plus récent, jamais les textes de l'interface.
func (l *Lang) add(o *Lang) {
	for k, v := range o.Params {
		if v.L != "" {
			l.Params[k] = v
		}
	}
	l.Mods, l.Names = merge(l.Mods, o.Mods), merge(l.Names, o.Names)
	l.Objects, l.Lights, l.Words = merge(l.Objects, o.Objects), merge(l.Lights, o.Lights), merge(l.Words, o.Words)
}

// setLang charge une langue. Un texte absent est repris de l'anglais.
func (a *App) setLang(id string) {
	if id == "" {
		id = systemLang()
	}
	en, l := readLang(fallback), readLang(id)
	if l == nil {
		id, l = fallback, en
	}
	l.UI = merge(en.UI, l.UI)
	meta := parseMeta(metaJSON)
	if m := parseMeta(a.online("reglages.json")); m != nil { // compléments publiés depuis
		for k, v := range m.Params {
			meta.Params[k] = v
		}
		meta.Mods, a.nexus = merge(meta.Mods, m.Mods), m.Nexus
	} else {
		a.nexus = meta.Nexus
	}
	if o := parseLang(a.online(fallback + ".json")); o != nil {
		en.add(o)
	}
	if o := parseLang(a.online(id + ".json")); o != nil {
		l.add(o)
	}
	a.d = dict{Names: merge(meta.Mods, l.Names), Descs: merge(en.Mods, l.Mods), Params: meta.Params,
		Objects: merge(en.Objects, l.Objects), Lights: merge(en.Lights, l.Lights), Words: merge(en.Words, l.Words)}
	for k, p := range a.d.Params {
		t := l.Params[k]
		if t.L == "" {
			t = en.Params[k]
		}
		p.L, p.H, p.W = t.L, t.H, t.W
		a.d.Params[k] = p
	}
	a.docs = parseDocs(docsJSON)
	for k, v := range parseDocs(a.online("contributions.json")) {
		a.docs[k] = v
	}
	a.lang = id
	texts.Store(l)
}

// T rend un texte de l'interface. Les paires suivantes remplacent {clé} par valeur.
func T(key string, kv ...string) string {
	s := texts.Load().UI[key]
	if s == "" {
		s = key
	}
	for i := 0; i+1 < len(kv); i += 2 {
		s = strings.ReplaceAll(s, "{"+kv[i]+"}", kv[i+1])
	}
	return s
}
