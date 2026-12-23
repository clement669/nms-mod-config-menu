package main

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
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

func TestComments(t *testing.T) {
	x := `<?xml version="1.0" encoding="utf-8"?>
<!-- Mon mod.
  @mod Jet
  @author Moi
  @about Fly higher. @about.fr Vole plus haut.
  @setting JetpackMaxUpSpeed @label Climb @label.fr Montée
    @info Higher is faster. @info.fr Plus haut, tu montes plus vite.
    @warning.fr Écris-moi : moi@exemple.fr, ou @nexus 1234
  @setting JetpackMaxUpSpeed @vanilla 30 @range 200..10 @step 5 @unit m/s
  @preset Doux = x0.5
  @preset Rocket = JetpackMaxUpSpeed 120, Mystere 9
    @preset.fr Fusée @info Hold on.
-->
<Data template="GcPlayerGlobals">
  <Property name="JetpackMaxUpSpeed" value="45.0" />
  <Property name="Mystere" value="3" /> <!-- @label Mystery @info Who knows. @range 1..9 -->
  <!-- @info Dessus. @range oups @steep 3 -->
  <Property name="Autre" value="3" />
</Data>`
	a := fakeGame(t)
	addMod(t, a, "Jet", map[string]string{"GCPLAYERGLOBALS.GLOBAL.EXML": x})
	m := mod(t, a, "Jet")
	p, q, r := m.Params[0], m.Params[1], m.Params[2]
	if m.Author != "Moi" || m.Desc != "Vole plus haut." || m.Nexus != 1234 || p.Label != "Montée" || p.Help != "Plus haut, tu montes plus vite." || p.Game != "30" || *p.Low != 10 || *p.High != 200 || p.Step != 5 || p.Unit != "m/s" || p.Warn != "Écris-moi : moi@exemple.fr, ou" {
		t.Fatalf("%+v\n%+v", m, p)
	}
	if q.Label != "Mystery" || q.Help != "Who knows." || q.Doc != "" && q.Doc != "en" || *q.High != 9 || r.Help != "Dessus." {
		t.Fatalf("%+v\n%+v", q, r)
	}
	if len(m.Presets) != 2 || m.Presets[1].Name != "Fusée" || m.Presets[1].Info != "Hold on." || m.Presets[1].Values[q.ID] != "9" {
		t.Fatalf("%+v", m.Presets)
	}
	t.Logf("%+v", m.Score)
	if len(m.Score.Problems) != 2 || m.Score.Total <= 50 || m.Score.Total >= 100 {
		t.Fatal(m.Score.Problems)
	}
}

func TestOrdinaryScore(t *testing.T) {
	a := fakeGame(t)
	addMod(t, a, "Brut", map[string]string{"GCINCONNU.EXML": `<Data><Property name="Truc" value="4" /></Data>`})
	addMod(t, a, "Modele", map[string]string{"MODELS/X.SCENE.MBIN": "xx"})
	if s := mod(t, a, "Brut").Score; s == nil || s.Total != 50 {
		t.Fatalf("%+v", s)
	}
	if s := mod(t, a, "Modele").Score; s != nil {
		t.Fatalf("%+v", s)
	}
}

func TestLuaNotes(t *testing.T) {
	s := `-- @mod Lampes
-- @author Moi
-- @preset Fort = FORCE 9
local x = "pas -- @info un commentaire"
FORCE = 4 -- Mon mot. @info Plus haut, plus fort. @range 1..10
--[[ @info Portée de la lampe.
     @vanilla 20 ]]
PORTEE = 30
`
	f := newManifest()
	ps, _ := parseLua("x.lua", []byte(s))
	if !f.gather([]byte(s), true) || f.Author != "Moi" || len(f.Presets) != 1 {
		t.Fatalf("%+v", f)
	}
	f.attach([]byte(s), true, ps)
	if len(ps) != 2 || f.at[ps[0]].Info[""] != "Plus haut, plus fort." || rawValue(f.at[ps[1]].Vanilla) != "20" || len(f.problems) != 0 {
		t.Fatalf("%+v %v", f.at, f.problems)
	}
}

func TestGuideExamples(t *testing.T) {
	const top = "<?xml version=\"1.0\" encoding=\"utf-8\"?>\n"
	const code = `<Data template="GcPlayerGlobals">
  <Property name="JetpackMaxUpSpeed" value="45.000000" />
  <Property name="JetpackFillRate" value="0.700000" />
</Data>`
	for _, g := range []string{"mod-authors", "createurs-de-mods"} {
		b, _ := os.ReadFile("docs/" + g + ".md")
		get := func(k string) string {
			m := regexp.MustCompile("(?s)```" + k + "\r?\n([@<-].*?)```").FindSubmatch(b)
			return strings.ReplaceAll(string(m[1]), "\r", "")
		}
		txt, inline, lua := get(""), get("xml"), get("lua")
		const file = "GCPLAYERGLOBALS.GLOBAL.EXML"
		for i, files := range []map[string]string{
			{file: top + code, "nmsMCM_infos.txt": txt},
			{file: top + code, "NMSMCM_Infos.txt.txt": "\xef\xbb\xbf" + strings.ReplaceAll(txt, "\n", "\r\n")},
			{file: top + "<!--\n" + txt + "-->\n" + code},
			{file: top + inline},
		} {
			a := fakeGame(t)
			addMod(t, a, "Jet", files)
			m := mod(t, a, "Jet")
			p := m.Params
			if m.Author != "You" || m.Desc != "Fly higher, for longer." || p[0].Label != "Climb speed" || p[0].Step != 5 || p[1].Step != 0.1 || *p[1].High != 3 || p[0].Help != "Higher makes you climb faster." || len(m.Score.Problems) != 0 {
				t.Fatalf("%d %+v %+v %+v", i, m, p[0], m.Score)
			}
			if want := 95; i < 3 && (m.Score.Total != want || m.Name != "Faster Jetpack" || p[0].Warn == "" || len(m.Presets) != 1) || i == 3 && m.Score.Total != 90 {
				t.Fatalf("%d %+v", i, m.Score)
			}
		}
		f := newManifest()
		ps, _ := parseLua("x.lua", []byte(lua))
		f.gather([]byte(lua), true)
		f.attach([]byte(lua), true, ps)
		if s := f.at[ps[0]]; f.Author != "You" || s.Step != 5 || *s.High != 200 || len(f.Presets) != 1 || len(f.problems) != 0 {
			t.Fatalf("%+v %v", f, f.problems)
		}
	}
}

func TestMixedPlaces(t *testing.T) {
	a := fakeGame(t)
	addMod(t, a, "Mix", map[string]string{
		"GCX.GLOBAL.EXML": `<!-- @mod Haut @step 2 @setting A @info haut @unit u
 @preset P = A 1 -->
<Data><Property name="A" value="5.0" />
<Property name="B" value="5.0" /> <!-- @info ligne -->
</Data>`,
		"nmsMCM_infos.txt": "Mes notes \xe0 moi.\n\n@mod Fichier\n@setting A @info fichier\n\nCeci reste entre nous.\n@setting B @info fichier @unit \xb0\n@preset P = A 9",
	})
	m := mod(t, a, "Mix")
	p := m.Params
	if m.Name != "Fichier" || p[0].Help != "fichier" || p[0].Unit != "u" || p[0].Step != 2 || p[1].Help != "ligne" || p[1].Unit != "°" || len(m.Presets) != 1 || !strings.HasPrefix(m.Presets[0].Values[p[0].ID], "9") {
		t.Fatalf("%+v %+v %+v", m, p[0], p[1])
	}
}

func TestGiftUpdate(t *testing.T) {
	a := fakeGame(t)
	if err := a.installGift(); err != nil {
		t.Fatal(err)
	}
	m := mod(t, a, giftFolder)
	if m.Score.Total != 100 || len(m.Score.Problems) != 0 || a.gift().Old {
		t.Fatalf("%+v", m.Score)
	}
	// Une version plus ancienne, avec un réglage changé : la mise à jour le garde.
	dome := func(m *Mod) *Param {
		return m.Params[slices.IndexFunc(m.Params, func(p *Param) bool { return p.rawGroup == "BIOROOM" })]
	}
	p := dome(m)
	if _, err := a.save([]Change{{p.ID, "-7"}}); err != nil {
		t.Fatal(err)
	}
	if a.gift().Old {
		t.Fatal("changer une valeur ne rend pas le mod ancien")
	}
	old := filepath.Join(a.modsDir(), giftFolder, manifestName)
	os.WriteFile(old, []byte("{}"), 0o644)
	a.rescan()
	if !a.gift().Old {
		t.Fatal("ancienne version non vue")
	}
	if err := a.installGift(); err != nil {
		t.Fatal(err)
	}
	m = mod(t, a, giftFolder)
	if _, err := os.Stat(old); err == nil || a.gift().Old || dome(m).Value != "-7" {
		t.Fatal("mise à jour")
	}
}

func TestStepPerSetting(t *testing.T) {
	a := fakeGame(t)
	addMod(t, a, "Pas", map[string]string{"GCX.GLOBAL.EXML": `<!-- @setting Fin @step 0.1 @setting Large @step 1000 -->
<Data><Property name="Fin" value="3" /><Property name="Large" value="30000" /></Data>`})
	p := mod(t, a, "Pas").Params
	if p[0].Step != 0.1 || p[0].Kind != "float" || p[1].Step != 1000 || p[1].Kind != "int" {
		t.Fatalf("%+v %+v", p[0], p[1])
	}
	if _, err := a.save([]Change{{p[0].ID, "3.1"}, {p[1].ID, "31000"}}); err != nil {
		t.Fatal(err)
	}
	p = mod(t, a, "Pas").Params
	if p[0].Value != "3.1" || p[0].Step != 0.1 || p[1].Value != "31000" {
		t.Fatalf("%+v %+v", p[0], p[1])
	}
}

func TestDefaultStep(t *testing.T) {
	const body = `<Data><Property name="Libre" value="8.0" /><Property name="Fin" value="3" /><Property name="Large" value="30000" /><Property name="Actif" value="true" /></Data>`
	for _, x := range []string{"<!-- @mod Pas @step 5 @setting Fin @step 0.1 @setting Large @step 1000 -->\n", "<!-- @step 5 -->\n\n<!-- @setting Fin @step 0.1 @setting Large @step 1000 -->\n"} {
		a := fakeGame(t)
		addMod(t, a, "Pas", map[string]string{"GCX.GLOBAL.EXML": x + body})
		m := mod(t, a, "Pas")
		p := m.Params
		if p[0].Step != 5 || p[1].Step != 0.1 || p[2].Step != 1000 || p[3].Step != 0 || len(m.Score.Problems) != 0 {
			t.Fatalf("%+v %+v", p[0], m.Score)
		}
	}
	// Un défaut à virgule ne transforme pas les entiers du jeu.
	a := fakeGame(t)
	addMod(t, a, "Pas", map[string]string{"GCX.GLOBAL.EXML": "<!-- @mod Pas @step 0.1 -->\n" + body, manifestName: `{"format":1,"step":0.5}`})
	if p := mod(t, a, "Pas").Params; p[0].Step != 0.5 || p[1].Kind != "int" {
		t.Fatalf("%+v %+v", p[0], p[1])
	}
}

func TestGiftKeepsUnknownChanges(t *testing.T) {
	// Des valeurs changées avant que l'outil ne connaisse ce mod.
	for _, folder := range []string{giftBefore, giftFolder} {
		a := fakeGame(t)
		b, _ := giftFS.ReadFile("cadeau/METADATA/REALITY/TABLES/BASEBUILDINGOBJECTSTABLE.EXML")
		addMod(t, a, folder, map[string]string{"METADATA/REALITY/TABLES/BASEBUILDINGOBJECTSTABLE.EXML": strings.ReplaceAll(string(b), `value="-25"`, `value="-9"`)})
		vals := func(m *Mod) (n int) {
			for _, p := range m.Params {
				if p.Value == "-9" {
					n++
				}
			}
			return
		}
		n := vals(mod(t, a, folder))
		if err := a.installGift(); err != nil {
			t.Fatal(err)
		}
		if n == 0 || vals(mod(t, a, giftFolder)) != n {
			t.Fatal(folder, n)
		}
	}
}

func TestCommentedValues(t *testing.T) {
	p, _ := parseTree("X.GLOBAL.EXML", []byte(`<!-- a --><Data><!-- <Property name="A" value="1" /> --><Property name="B" value="2" /><!-- x --><!-- <Property name="C" value="3" />
<Property name="D" value="4" /> --> <Property name="E" value="5" /><!-- <Property name="F" value="6" />`))
	s := ""
	for _, x := range p {
		s += x.Name
	}
	if s != "BE" {
		t.Fatal(s)
	}
}

func TestSections(t *testing.T) {
	a := fakeGame(t)
	addMod(t, a, "Rang", map[string]string{"GCX.GLOBAL.EXML": `<Data><Property name="A" value="1.0" /><Property name="B" value="1.0" /><Property name="C" value="1.0" /><Property name="D" value="1.0" />
<Property name="E" value="1.0" /> <!-- @info Seule. @section Alone @section.fr Seul -->
</Data>`,
		infosName: "@section Move\n@section.fr Bouger\n@setting D @info d\n@setting B @info b\n@section Look\n@setting A @info a\n@section\n@setting C @info c\n@preset P = A 2\n"})
	m := mod(t, a, "Rang")
	s := ""
	for _, p := range m.Params {
		s += p.Name + ":" + p.Section + " "
	}
	if s != "D:Bouger B:Bouger A:Look E:Seul C: " || len(m.Score.Problems) != 0 || len(m.Presets) != 1 {
		t.Fatal(s, m.Score)
	}
}
