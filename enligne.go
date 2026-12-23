package main

import (
	"encoding/json"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Les explications peuvent être complétées sans publier une nouvelle version :
// l'outil prend celles du dépôt, les vérifie et les garde sur le disque.

const textFormat = 1

func (a *App) onlineDir() string { return filepath.Join(a.data, "explications") }

func parseMeta(b []byte) *metaFile {
	m := &metaFile{}
	if json.Unmarshal(b, m) != nil || m.Format != textFormat || len(m.Params) == 0 {
		return nil
	}
	return m
}

func parseLang(b []byte) *Lang {
	l := &Lang{}
	if json.Unmarshal(b, l) != nil || len(l.Params) == 0 {
		return nil
	}
	return l
}

// fetchTexts télécharge les explications. Il rend vrai si elles ont changé.
func (a *App) fetchTexts(lang string) bool {
	changed := false
	for _, n := range []string{"reglages.json", "contributions.json", "lang/" + fallback + ".json", "lang/" + lang + ".json"} {
		r, err := get(rawBase+"/"+repo+"/main/"+n, 10*time.Second)
		if err != nil {
			return changed
		}
		b, err := io.ReadAll(io.LimitReader(r.Body, 2<<20))
		r.Body.Close()
		good := err == nil && r.StatusCode == 200
		switch {
		case !good:
		case n == "reglages.json":
			good = parseMeta(b) != nil
		case n == "contributions.json":
			good = json.Valid(b)
		default:
			good = parseLang(b) != nil
		}
		if !good {
			return changed
		}
		p := filepath.Join(a.onlineDir(), filepath.Base(n))
		if old, err := os.ReadFile(p); err == nil && sum(old) == sum(b) {
			continue
		}
		os.MkdirAll(a.onlineDir(), 0o755)
		if os.WriteFile(p+".tmp", b, 0o644) == nil && os.Rename(p+".tmp", p) == nil {
			changed = true
		}
	}
	return changed
}

// online rend un fichier déjà téléchargé, si la version de l'outil qui l'a pris est toujours là.
func (a *App) online(name string) []byte {
	if b, err := os.ReadFile(filepath.Join(a.onlineDir(), "version")); err != nil || string(b) != version {
		return nil // une nouvelle version embarque des textes plus récents que le disque
	}
	b, _ := os.ReadFile(filepath.Join(a.onlineDir(), name))
	return b
}

func (a *App) markOnline() {
	os.WriteFile(filepath.Join(a.onlineDir(), "version"), []byte(version), 0o644)
}

// --- Nexus Mods et GitHub ---

// Vortex range le numéro du mod dans le nom de l'archive, sous deux formes.
var (
	vortexNew = regexp.MustCompile(`^.+? (\d{1,6}) \S+ \d{4}-\d\d-\d\dT`)
	vortexOld = regexp.MustCompile(`-(\d{1,6})(?:-[0-9A-Za-z]+)*-\d{10}$`)
)

func nexusFromSource(s string) int {
	for _, re := range []*regexp.Regexp{vortexNew, vortexOld} {
		if m := re.FindStringSubmatch(s); m != nil {
			n, _ := strconv.Atoi(m[1])
			return n
		}
	}
	return 0
}

// nexusIDs lit la liste de déploiement de Vortex.
func nexusIDs(deploy []byte) map[string]int {
	var d struct {
		Files []struct{ RelPath, Source string }
	}
	r := map[string]int{}
	json.Unmarshal(deploy, &d)
	for _, f := range d.Files {
		dir := strings.ToLower(f.RelPath)
		if i := strings.IndexAny(dir, `\/`); i > 0 {
			dir = dir[:i]
		}
		if r[dir] == 0 {
			r[dir] = nexusFromSource(f.Source)
		}
	}
	return r
}

func nexusURL(m *Mod) string {
	if m.Nexus > 0 {
		return "https://www.nexusmods.com/nomanssky/mods/" + strconv.Itoa(m.Nexus)
	}
	return "https://www.nexusmods.com/games/nomanssky/mods?keyword=" + url.QueryEscape(strings.NewReplacer("_", " ", ".", " ").Replace(verTail.ReplaceAllString(m.Name, "")))
}

func issueURL(title, body string) string {
	if len(body) > 5000 {
		body = strings.ToValidUTF8(body[:5000], "") + "…"
	}
	return "https://github.com/" + repo + "/issues/new?title=" + url.QueryEscape(title) + "&body=" + url.QueryEscape(body)
}

// report prépare un rapport sans chemin ni nom d'utilisateur.
func (a *App) report() string {
	var b strings.Builder
	b.WriteString("<!-- " + T("rp_h") + " -->\n\n\n---\n")
	b.WriteString("NMS Mod Config Menu " + version + ", " + osName() + ", " + a.lang + "\n\n")
	for _, m := range a.cur.Mods {
		s := "off"
		if m.Enabled {
			s = "on"
		}
		b.WriteString("- " + m.Folder + " (" + s + ", " + strconv.Itoa(len(m.Params)) + ")\n")
	}
	return issueURL("", b.String())
}

// suggest ouvre le formulaire du dépôt, avec le tableau des réglages du mod déjà rempli.
func (a *App) suggest(m *Mod) string {
	var b strings.Builder
	b.WriteString("| Setting | Name shown | What it does | Warning | Default | Min | Max | Recommended min | Recommended max | Step |\n|---|---|---|---|---|---|---|---|---|---|\n")
	seen := map[string]bool{}
	for _, p := range m.Params {
		if seen[p.Name] || p.Advanced || b.Len() > 4500 {
			continue
		}
		seen[p.Name] = true
		label, help, warn := "", "", ""
		if !p.Auto { // une explication existe déjà : elle sert de point de départ
			label, help, warn = p.Label, p.Help, p.Warn
		}
		b.WriteString("| " + strings.Join([]string{p.Name, cell(label), cell(help), cell(warn), cell(p.Orig), "", "", "", "", ""}, " | ") + " |\n")
	}
	n := ""
	if m.Nexus > 0 {
		n = strconv.Itoa(m.Nexus)
	}
	return "https://github.com/" + repo + "/issues/new?template=document-a-mod.yml&title=" + url.QueryEscape("[Mod] "+m.Name) +
		"&mod=" + url.QueryEscape(m.Name) + "&nexus=" + n + "&language=" + url.QueryEscape(texts.Load().Name) + "&folder=" + url.QueryEscape(m.Folder) + "&settings=" + url.QueryEscape(b.String())
}

func cell(s string) string {
	return strings.NewReplacer("|", "/", "\n", " ", "\r", "").Replace(s)
}
