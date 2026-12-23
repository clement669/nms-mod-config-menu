package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func order(t *testing.T, a *App, names ...string) {
	s := "\xef\xbb\xbf<?xml version=\"1.0\" encoding=\"utf-8\"?>\r\n<Data template=\"GcModSettings\">\r\n\t<Property name=\"DisableAllMods\" value=\"false\" />\r\n\t<Property name=\"Data\">\r\n"
	for i, n := range names {
		s += strings.ReplaceAll("\t\t<Property name=\"Data\" value=\"GcModSettingsInfo\" _index=\"0\">\r\n\t\t\t<Property name=\"Name\" value=\""+strings.ToUpper(n)+"\" />\r\n\t\t\t<Property name=\"ModPriority\" value=\"#\" />\r\n\t\t\t<Property name=\"Enabled\" value=\"true\" />\r\n\t\t\t<Property name=\"EnabledVR\" value=\"true\" />\r\n\t\t</Property>\r\n", "#", string(rune('0'+i)))
	}
	if err := os.WriteFile(a.settingsFile(), []byte(s+"\t</Property>\r\n</Data>"), 0o644); err != nil {
		t.Fatal(err)
	}
}

const tbl = "METADATA/REALITY/TABLES/BASEBUILDINGOBJECTSTABLE"

func objs(s string) string {
	return "<Data><Property name=\"Objects\">\n" + s + "\n</Property></Data>"
}
func rate(id, v string) string {
	return `<Property name="Objects" value="GcBaseBuildingEntry" _id="` + id + `"><Property name="LinkGridData" value="X"><Property name="Rate" value="` + v + `" /></Property></Property>`
}

func TestClashes(t *testing.T) {
	a := fakeGame(t)
	// Même fichier, mais des objets différents ou la même valeur : aucun conflit.
	addMod(t, a, "A", map[string]string{tbl + ".EXML": objs(rate("BIOROOM", "-25") + rate("PLANTER", "-3"))})
	addMod(t, a, "B", map[string]string{tbl + ".EXML": objs(rate("TELEPORTER", "-9") + rate("PLANTER", "-3.0"))})
	addMod(t, a, "Ajout", map[string]string{tbl + ".EXML": objs(`<Property name="Objects" value="E"><Property name="ID" value="NEUF" /><Property name="Prix" value="5" /></Property><Property name="Objects" value="E"><Property name="Prix" value="8" /></Property>`)})
	order(t, a, "A", "B", "Ajout", "C", "Ajout2")
	if c := a.rescan().Clashes; len(c) != 0 {
		t.Fatalf("%+v", c)
	}
	addMod(t, a, "C", map[string]string{tbl + ".EXML": objs(rate("BIOROOM", "-50") + "<!-- " + rate("PLANTER", "-9") + " -->")})
	addMod(t, a, "Ajout2", map[string]string{tbl + ".EXML": objs(`<Property name="Objects" value="E"><Property name="ID" value="NEUF" /><Property name="Prix" value="6" /></Property>`)})
	s := a.rescan()
	id := func(f string) string { return mod(t, a, f).ID }
	if len(s.Clashes) != 2 {
		t.Fatalf("%+v", s.Clashes)
	}
	c, d := s.Clashes[0], s.Clashes[1]
	if d.Mods[0] == id("A") {
		c, d = d, c
	}
	if c.Mods[0] != id("A") || c.Mods[1] != id("C") || !c.Sure || c.Count != 1 || c.Items[0].Group != "Biodôme" || !c.Items[0].Neg || c.Items[0].Vals[0] != "-25" || c.Items[0].Vals[1] != "-50" || d.Items[0].Group != "NEUF" {
		t.Fatalf("%+v\n%+v", c, d)
	}
	// La table exportée par le jeu, plus récente que tout, dit ce qu'il a gardé.
	x := filepath.Join(a.modsDir(), "EXPORTED", tbl+".MXML")
	os.MkdirAll(filepath.Dir(x), 0o755)
	os.WriteFile(x, []byte(objs(rate("BIOROOM", "-25.0"))), 0o644)
	os.Chtimes(x, time.Now().Add(time.Minute), time.Now().Add(time.Minute))
	if g := a.rescan().Clashes; g[0].Items[0].Game != "-25.0" && g[1].Items[0].Game != "-25.0" {
		t.Fatalf("%+v", g)
	}
	// Donner la priorité à C.
	if err := a.prefer(id("C"), []string{id("A")}); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(a.settingsFile())
	if strings.Count(string(b), "ModPriority") != 5 || !strings.HasPrefix(string(b), "\xef\xbb\xbf<?xml") {
		t.Fatal(string(b))
	}
	o := map[string]int{}
	for _, m := range a.rescan().Mods {
		o[m.Folder] = m.Order
	}
	if o["C"] != 0 || o["A"] != 1 || o["B"] != 2 || o["Ajout"] != 3 || o["Ajout2"] != 4 {
		t.Fatal(o)
	}
	// Désactiver l'un des deux met fin au conflit.
	if err := a.toggle(id("A"), false); err != nil {
		t.Fatal(err)
	}
	if n := len(a.rescan().Clashes); n != 1 {
		t.Fatal(n)
	}
}

func TestWholeClashes(t *testing.T) {
	a := fakeGame(t)
	addMod(t, a, "A", map[string]string{"UI/X.MBIN": "un", "UI/Y.MBIN": "pareil", "lisez.txt": "a", "MODELS/T.DDS": "1"})
	addMod(t, a, "B", map[string]string{"ui/x.mbin": "deux", "UI/Y.MBIN": "pareil", "lisez.txt": "b", "UI/Z.EXML": jet})
	addMod(t, a, "C", map[string]string{"UI/Z.MBIN": "z", "MODELS/T.DDS": "2"})
	order(t, a, "B", "A")
	k := map[string]string{}
	for _, c := range a.rescan().Clashes {
		k[c.File] = c.Kind
		if c.File == "UI/X" && (c.Mods[0] != mod(t, a, "B").ID || !c.Sure) || c.File == "UI/Z" && c.Sure {
			t.Fatalf("%+v", c)
		}
	}
	if len(k) != 3 || k["UI/X"] != "whole" || k["UI/Z"] != "mixed" || k["MODELS/T.DDS"] != "whole" {
		t.Fatal(k)
	}
}

func TestAssistant(t *testing.T) {
	for _, l := range []string{"fr", "en", "es", "pt", "de"} {
		a := fakeGame(t)
		a.setLang(l)
		addMod(t, a, "Mix", map[string]string{"GCX.GLOBAL.EXML": jet, tbl + ".EXML": objs(rate("BIOROOM", "-25") + rate("PLANTER", "-3"))})
		m := mod(t, a, "Mix")
		n := len(m.Params)
		if m.Todo == 0 || m.Infos {
			t.Fatalf("%+v", m)
		}
		if err := a.prepare(m.ID, false); err != nil && !strings.Contains(err.Error(), "/tmp/t") {
			t.Fatal(err)
		}
		b, err := os.ReadFile(filepath.Join(m.dir, infosName))
		if err != nil {
			t.Fatal(err)
		}
		if l == "fr" {
			t.Log("\n" + string(b))
		}
		m = mod(t, a, "Mix")
		if m.Todo != 0 || !m.Infos || len(m.Params) != n || len(m.Score.Problems) != 0 || len(m.Presets) != 0 {
			t.Fatalf("%s %+v %+v", l, m, m.Score)
		}
		// Un réglage arrive : on complète sans toucher au texte de l'auteur.
		addMod(t, a, "Mix", map[string]string{"GCX.GLOBAL.EXML": strings.Replace(jet, "Mystere", "Nouveau", 1), infosName: string(b) + "\r\n@author Moi\r\n"})
		if m = mod(t, a, "Mix"); m.Todo != 1 || m.Author != "Moi" {
			t.Fatalf("%+v", m)
		}
		a.prepare(m.ID, false)
		c, _ := os.ReadFile(filepath.Join(m.dir, infosName))
		if m = mod(t, a, "Mix"); m.Todo != 0 || !strings.HasPrefix(string(c), string(b)) || !strings.Contains(string(c), "@setting Nouveau") {
			t.Fatalf("%s", c)
		}
	}
}
