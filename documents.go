package main

import (
	"encoding/json"
	"strconv"
	"strings"
)

// Les joueurs et les auteurs peuvent documenter un mod avec le formulaire du
// dépôt. Une fois acceptées, leurs explications arrivent dans contributions.json.

type ModDoc struct {
	Name   string
	Folder string
	Params map[string]ParamDoc
}

type ParamDoc struct {
	Default   string
	Min, Max  *float64 // bornes absolues : l'outil refuse au-delà
	Low, High *float64 // bornes conseillées
	Step      float64
	Text      map[string]struct{ L, H, W string }
}

func parseDocs(b []byte) map[string]ModDoc {
	r := map[string]ModDoc{}
	if json.Unmarshal(b, &r) != nil {
		return map[string]ModDoc{}
	}
	return r
}

func (a *App) docOf(m *Mod) (ModDoc, bool) {
	if d, ok := a.docs[strconv.Itoa(m.Nexus)]; ok && m.Nexus > 0 {
		return d, true
	}
	for _, d := range a.docs {
		if d.Folder != "" && family(d.Folder) == family(m.Folder) {
			return d, true
		}
	}
	return ModDoc{}, false
}

// document remplace l'explication générale par celle écrite pour ce mod.
func (a *App) document(m *Mod, p *Param) {
	d, ok := a.docOf(m)
	if !ok {
		return
	}
	e, ok := d.Params[p.Name]
	if !ok {
		return
	}
	lang := ""
	for _, l := range []string{a.lang, fallback, "fr", "es", "pt", "de"} {
		if e.Text[l].H != "" {
			lang = l
			break
		}
	}
	if t := e.Text[lang]; t.H != "" {
		if t.L != "" {
			p.Label, p.named = t.L, true
		}
		p.langs = len(e.Text)
		p.Help, p.Warn, p.Doc, p.Auto, p.Guess = t.H, t.W, lang, false, false
	}
	if p.Kind != "int" && p.Kind != "float" {
		return
	}
	// Une borne qui exclut la valeur livrée par le mod est forcément fausse.
	v, err := strconv.ParseFloat(strings.TrimSpace(p.Value), 64)
	if err == nil && (e.Min == nil || v >= *e.Min) && (e.Max == nil || v <= *e.Max) {
		if e.Min != nil {
			p.Min = e.Min
		}
		if e.Max != nil {
			p.Max = e.Max
		}
	}
	p.Low, p.High = e.Low, e.High
	p.ranged = e.Low != nil && e.High != nil || e.Min != nil && e.Max != nil
	if e.Step > 0 {
		p.setStep(e.Step)
	}
}
