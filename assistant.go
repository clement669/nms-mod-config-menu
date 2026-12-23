package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
)

// L'assistant prépare nmsMCM_infos.txt : tous les réglages sont déjà là, avec
// ce que l'outil sait d'eux. L'auteur n'a plus qu'à écrire ses phrases.

const guideURL = "https://github.com/" + repo + "/blob/main/docs/"

func (a *App) guideURL() string {
	if a.lang == "fr" {
		return guideURL + "createurs-de-mods.md"
	}
	return guideURL + "mod-authors.md"
}

// told dit si l'auteur a déjà parlé d'un réglage.
func (f *Manifest) told(p *Param) bool {
	if f == nil {
		return false
	}
	for _, q := range append([]*Param{p}, p.twins...) {
		if _, ok := f.at[q]; ok {
			return true
		}
		for _, n := range names(q) {
			if _, ok := f.Settings[n]; ok {
				return true
			}
		}
	}
	return false
}

// todo donne les réglages dont le mod ne dit encore rien.
func (m *Mod) todo() (r []*Param) {
	if m.Tool {
		return nil
	}
	for _, p := range m.Params {
		if !p.Advanced && !m.file.told(p) {
			r = append(r, p)
		}
	}
	return
}

func (a *App) template(m *Mod, head bool) string {
	var b strings.Builder
	line := func(s ...string) { b.WriteString(strings.TrimRight(strings.Join(s, ""), " ") + "\r\n") }
	suffix := ""
	if a.lang != fallback {
		suffix = "." + a.lang
	}
	if head {
		line(T("tp_head"))
		line(T("tp_guide", "u", a.guideURL()))
		line()
		line(T("tp_place", "d", m.Folder))
		line(T("tp_place2"))
		line()
		line("@mod ", m.Name)
		line("@author ", m.Author)
		line("@about")
		if suffix != "" {
			line("@about", suffix)
		}
	}
	todo, by, order := m.todo(), map[string][]*Param{}, []string{}
	for _, p := range todo {
		if by[p.Name] == nil {
			order = append(order, p.Name)
		}
		by[p.Name] = append(by[p.Name], p)
	}
	num := func(p *Param) bool { return p.Kind == "int" || p.Kind == "float" }
	span := func(p *Param) string {
		if p.Low != nil && p.High != nil {
			return ftoa(*p.Low) + ".." + ftoa(*p.High)
		}
		return ""
	}
	for _, n := range order {
		p, many := by[n][0], len(by[n]) > 1
		line()
		line("@setting ", n)
		known := !p.Auto && !p.Guess && p.Doc == ""
		txt := func(tag, v string) {
			if !known {
				v = ""
			}
			if suffix != "" {
				line("  @", tag)
			}
			line("  @", tag, suffix, " ", v)
		}
		txt("label", p.Label)
		txt("info", p.Help)
		txt("warning", p.Warn)
		if num(p) && p.Unit != "" {
			line("  @unit ", p.Unit)
		}
		if num(p) {
			s := ""
			if p.Step > 0 {
				s = ftoa(p.Step)
			}
			line("  @step ", s)
		}
		if !many {
			line("  @vanilla ", p.Game)
			if num(p) {
				line("  @range ", span(p))
			}
			continue
		}
		seen := map[string]bool{}
		for i, q := range by[n] {
			if q.rawGroup == "" || seen[q.rawGroup] || i >= 400 {
				continue
			}
			seen[q.rawGroup] = true
			s := "@setting " + q.rawGroup + "/" + n + "  @vanilla " + q.Game
			if num(q) {
				s += "  @range " + span(q)
			}
			line(s)
		}
	}
	if head {
		line()
		line(T("tp_preset"))
		if len(order) > 0 {
			line("  ", strings.TrimPrefix(T("tp_example", "n", order[0]), "@"))
		}
	}
	return b.String()
}

func (a *App) infosPath(m *Mod) string {
	if m.infos != "" {
		return m.infos
	}
	return filepath.Join(m.dir, infosName)
}

// prepare crée le fichier d'infos, ou le complète, puis l'ouvre.
func (a *App) prepare(id string, open bool) error {
	for _, m := range a.cur.Mods {
		if m.ID != id {
			continue
		}
		p := a.infosPath(m)
		if !open {
			old, err := os.ReadFile(p)
			if err != nil && !errors.Is(err, os.ErrNotExist) {
				return explain(err, p)
			}
			nb := []byte("\xef\xbb\xbf" + a.template(m, true))
			if err == nil {
				nb = append([]byte(strings.TrimRight(string(old), "\r\n ")+"\r\n"), a.template(m, false)...)
			}
			if err := a.commit(m.Name, []string{T("bk_infos")}, map[string][]byte{p: nb}); err != nil {
				return err
			}
		}
		return openText(p)
	}
	return errChanged()
}
