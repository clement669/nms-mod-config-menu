package main

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func fakeGame(t *testing.T) *App {
	d := t.TempDir()
	os.MkdirAll(filepath.Join(d, "GAMEDATA", "MODS"), 0o755)
	os.MkdirAll(filepath.Join(d, "Binaries", "SETTINGS"), 0o755)
	a := &App{data: t.TempDir()}
	a.cfg.Game = d
	a.st.Orig = map[string]string{}
	a.setLang("fr")
	return a
}

func addMod(t *testing.T, a *App, name string, files map[string]string) {
	for f, s := range files {
		p := filepath.Join(a.modsDir(), name, f)
		os.MkdirAll(filepath.Dir(p), 0o755)
		if err := os.WriteFile(p, []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func mod(t *testing.T, a *App, folder string) *Mod {
	for _, m := range a.rescan().Mods {
		if m.Folder == folder {
			return m
		}
	}
	t.Fatal("mod absent : " + folder)
	return nil
}

const jet = `<Data template="GcPlayerGlobals"><Property name="JetpackMaxUpSpeed" value="45.0" /><Property name="Mystere" value="3" /></Data>`

func TestGuideExample(t *testing.T) {
	for _, g := range []string{"mod-authors", "createurs-de-mods"} {
		b, _ := os.ReadFile("docs/" + g + ".md")
		x := regexp.MustCompile("(?s)```json\r?\n(.*?)```").FindSubmatch(b)
		a := fakeGame(t)
		addMod(t, a, "Jet", map[string]string{"GCPLAYERGLOBALS.GLOBAL.EXML": jet, manifestName: string(x[1])})
		m := mod(t, a, "Jet")
		p := m.Params[0]
		if m.Bad != "" || m.Name != "Faster Jetpack" || m.Author != "You" || m.Nexus != 1234 || p.Label != "Vitesse de montée" || p.Warn == "" || p.Game != "30" || p.Step != 5 || *p.High != 200 {
			t.Fatalf("%+v %+v", m, p)
		}
		if len(m.Presets) != 2 || m.Presets[1].Name != "Fusée" || m.Presets[1].Values[p.ID] != "120" && m.Presets[1].Values[p.ID] != "120.0" {
			t.Fatalf("%+v", m.Presets)
		}
	}
}

func TestBadManifests(t *testing.T) {
	for _, s := range []string{"", "null", "[]", "{", `{"format":2}`, `{"format":1,"settings":[1]}`, "{\n\"format\":1,\n}", strings.Repeat(" ", 600<<10)} {
		a := fakeGame(t)
		addMod(t, a, "Jet", map[string]string{"GCPLAYERGLOBALS.GLOBAL.EXML": jet, manifestName: s})
		m := mod(t, a, "Jet")
		if m.Bad == "" || m.Rich || len(m.Params) != 2 {
			t.Fatalf("%.30q : %+v", s, m)
		}
		t.Log(m.Bad)
	}
	// Lisible, mais avec des valeurs absurdes : elles sont écartées une à une.
	a := fakeGame(t)
	addMod(t, a, "Jet", map[string]string{"GCPLAYERGLOBALS.GLOBAL.EXML": jet, manifestName: "\xef\xbb\xbf" + `{"format":1,"name":{"xx":"?"},"nexus":-4,"settings":{"JetpackMaxUpSpeed":{"min":90,"max":10,"step":-1,"vanilla":null},"Absent":{}},
	"presets":[{"name":""},{"name":"A","values":{"JetpackMaxUpSpeed":"\" /><x"}},{"name":"B","factor":1e308},{"name":"C","values":{"JetpackMaxUpSpeed":{"a":1}}}]}`})
	m := mod(t, a, "Jet")
	if m.Bad != "" || m.Name != "Jet" || m.Nexus != 0 || m.Params[0].Min != nil || m.Params[0].Max != nil || m.Params[0].Step < 0 || len(m.Presets) > 1 {
		t.Fatalf("%+v %+v", m, m.Params[0])
	}
}

func TestListedSettings(t *testing.T) {
	// Une grosse table : seuls les réglages listés par l'auteur ressortent.
	var b strings.Builder
	b.WriteString("<Data><Property name=\"Table\">")
	for i := 0; i < 400; i++ {
		b.WriteString(`<Property name="Table" value="X" _id="OBJ` + strings.Repeat("A", i%7) + string(rune('A'+i%26)) + `"><Property name="Truc" value="5" /></Property>`)
	}
	b.WriteString(`<Property name="Table" value="X" _id="CIBLE"><Property name="Truc" value="5" /></Property></Property></Data>`)
	f := map[string]string{"METADATA/TRUCTABLE.EXML": b.String()}
	a := fakeGame(t)
	addMod(t, a, "Gros", f)
	if n := len(mod(t, a, "Gros").Params); n != 0 {
		t.Fatal(n)
	}
	f[manifestName] = `{"format":1,"settings":{"CIBLE/Truc":{"info":"Voilà.","vanilla":8}},"presets":[{"name":"Moitié","factor":0.01}]}`
	addMod(t, a, "Gros", f)
	m := mod(t, a, "Gros")
	if len(m.Params) != 1 || m.Params[0].Help != "Voilà." || m.Content != 400 || m.Presets[0].Values[m.Params[0].ID] != "1" {
		t.Fatalf("%+v", m)
	}
}

func TestGift(t *testing.T) {
	a := fakeGame(t)
	b, _ := giftFS.ReadFile("cadeau/METADATA/REALITY/TABLES/BASEBUILDINGOBJECTSTABLE.EXML")
	addMod(t, a, giftBefore, map[string]string{"METADATA/REALITY/TABLES/BASEBUILDINGOBJECTSTABLE.EXML": string(b)})
	a.want = Choice{}
	var p *Param
	for _, x := range mod(t, a, giftBefore).Params {
		if x.rawGroup == "BIOROOM" {
			p = x
		}
	}
	if _, err := a.save([]Change{{p.ID, "-7"}}); err != nil {
		t.Fatal(err)
	}
	a.rescan()
	if err := a.installGift(); err != nil {
		t.Fatal(err)
	}
	m := mod(t, a, giftFolder)
	if isDir(filepath.Join(a.modsDir(), giftBefore)) || len(m.Presets) != 4 {
		t.Fatal("ancien dossier ou préréglages")
	}
	for _, x := range m.Params {
		if x.rawGroup == "BIOROOM" && (x.Value != "-7" || x.Game != "-50") {
			t.Fatalf("%+v", x)
		}
	}
	if err := a.removeGift(); err != nil || isDir(filepath.Join(a.modsDir(), giftFolder)) {
		t.Fatal(err, "reste un dossier")
	}
}
