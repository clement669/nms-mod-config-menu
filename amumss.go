package main

import (
	"bytes"
	"errors"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Pilotage d'AMUMSS : l'outil répond d'avance à ses questions, lui fait créer
// les mods sans toucher au jeu, puis les installe lui-même avec une copie.

type Built struct {
	Folder  string `json:"folder"`
	Known   bool   `json:"known"`   // déjà présent dans MODS
	Changed int    `json:"changed"` // fichiers différents ou nouveaux
}

type Job struct {
	Phase   string   `json:"phase"` // idle, run, ready, error
	Script  int      `json:"script"`
	Total   int      `json:"total"`
	Name    string   `json:"name"`
	Line    string   `json:"line"`
	Seconds int      `json:"seconds"`
	Error   string   `json:"error"`
	Details []string `json:"details"`
	Errors  int      `json:"errors"`
	Mods    []Built  `json:"mods"`
}

type builder struct {
	mu    sync.Mutex
	job   Job
	start time.Time
	cmd   *exec.Cmd
	stop  bool
}

var (
	ansiRe     = regexp.MustCompile(`\x1b\[[0-9;]*[A-Za-z]`)
	choiceRe   = regexp.MustCompile(`\[[A-Z0-9](?:,[A-Z0-9])*\]\?\s*$`)
	pauseRe    = regexp.MustCompile(`(?i)press any key to continue|appuyez sur une touche|beliebige taste|presione una tecla|pressione qualquer tecla|premere un tasto`)
	progressRe = regexp.MustCompile(`Starting to process script'? #(\d+)/(\d+) \['(.*)'\]`)
	errCountRe = regexp.MustCompile(`^\s*(\d+) \[ERROR\] detected`)
	optRe      = regexp.MustCompile(`(?m)^\s*set\s+_O=%_O%\s+(-\w+)\s+(\S+)`)
)

const buildIdle = 10 * time.Minute

// buildOptions reprend les choix fixés par le joueur dans BUILDMOD_AUTO.bat,
// sauf ceux dont l'outil a besoin pour travailler seul.
func buildOptions(dir string) []string {
	o := map[string]string{"-CombineModPak": "N", "-GameVersion": "P", "-UseExtraFilesInPAK": "Y"}
	if b, err := os.ReadFile(filepath.Join(dir, "BUILDMOD_AUTO.bat")); err == nil {
		for _, m := range optRe.FindAllStringSubmatch(string(b), -1) {
			if _, ok := o[m[1]]; ok && !strings.EqualFold(m[2], "ASK") && plainRe.MatchString(m[2]) {
				o[m[1]] = strings.ToUpper(m[2])
			}
		}
	}
	r := []string{"-CopyToGamefolder", "NONE", "-AutoUpdateAMUMSS", "N", "-DEV_MODE", "L", "-UseLuaScriptInPak", "N",
		"-CheckForModConflicts", "N", "-GUIF_AllowRequests", "N", "-NMSreStart", "N", "-ReCreateMapFileTree", "N", "-SOUND", "N"}
	for _, k := range []string{"-CombineModPak", "-GameVersion", "-UseExtraFilesInPAK"} {
		r = append(r, k, o[k])
	}
	return r
}

var plainRe = regexp.MustCompile(`^\w+$`)

func (b *builder) begin(dir string) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.job.Phase == "run" {
		return nil
	}
	c := buildCmd(dir, buildOptions(dir))
	in, err := c.StdinPipe()
	if err != nil {
		return err
	}
	pr, pw, err := os.Pipe()
	if err != nil {
		return err
	}
	c.Stdout, c.Stderr = pw, pw
	err = c.Start()
	pw.Close()
	if err != nil {
		pr.Close()
		return errors.New(T("rb_nostart", "e", err.Error()))
	}
	b.cmd, b.stop, b.start = c, false, time.Now()
	b.job = Job{Phase: "run"}
	go b.follow(pr, in)
	return nil
}

func (b *builder) status() Job {
	b.mu.Lock()
	defer b.mu.Unlock()
	j := b.job
	if j.Phase == "" {
		j.Phase = "idle"
	}
	if j.Phase == "run" {
		j.Seconds = int(time.Since(b.start).Seconds())
	}
	return j
}

func (b *builder) cancel() {
	b.mu.Lock()
	c := b.cmd
	b.stop = true
	b.mu.Unlock()
	if c != nil {
		killTree(c)
	}
}

func (b *builder) reset() {
	b.mu.Lock()
	if b.job.Phase != "run" {
		b.job = Job{}
	}
	b.mu.Unlock()
}

// follow lit ce qu'écrit AMUMSS. Une question ou une pause se reconnaît à une
// ligne laissée ouverte.
func (b *builder) follow(out *os.File, in io.WriteCloser) {
	ch := make(chan []byte)
	go func() {
		defer close(ch)
		for {
			buf := make([]byte, 32<<10)
			n, err := out.Read(buf)
			if n > 0 {
				ch <- buf[:n]
			}
			if err != nil {
				return
			}
		}
	}()
	var tail []byte
	var recent, errs []string
	fail, finished, nerr := "", false, 0
	last, closing := time.Now(), time.Time{}
	tick := time.NewTicker(500 * time.Millisecond)
	defer tick.Stop()
	exited := make(chan struct{})
	go func() { b.cmd.Wait(); close(exited) }()
	var drain <-chan time.Time

	line := func(s string) {
		if m := progressRe.FindStringSubmatch(s); m != nil {
			b.mu.Lock()
			b.job.Script, _ = strconv.Atoi(m[1])
			b.job.Total, _ = strconv.Atoi(m[2])
			b.job.Name = strings.TrimSuffix(m[3][strings.LastIndex(m[3], `\`)+1:], ".lua")
			b.mu.Unlock()
		}
		if m := errCountRe.FindStringSubmatch(s); m != nil {
			nerr, _ = strconv.Atoi(m[1])
		} else if strings.Contains(s, "[ERROR]") && len(errs) < 6 {
			errs = append(errs, s)
		}
		if strings.Contains(s, "AMUMSS v") && strings.Contains(s, " finished ") {
			finished = true
		}
		if strings.Contains(s, "PRESS ANY KEY to close this window") && closing.IsZero() {
			in.Write([]byte("\r\n"))
			closing = time.Now()
		}
		if strings.Trim(s, " -=*_.") != "" {
			if recent = append(recent, s); len(recent) > 6 {
				recent = recent[1:]
			}
			b.mu.Lock()
			b.job.Line = s
			b.mu.Unlock()
		}
	}
loop:
	for {
		select {
		case d, ok := <-ch:
			if !ok {
				break loop
			}
			last = time.Now()
			tail = append(tail, d...)
			for {
				i := bytes.IndexByte(tail, '\n')
				if i < 0 {
					break
				}
				line(clean(tail[:i]))
				tail = tail[i+1:]
			}
		case <-exited: // un programme lancé à part peut garder la sortie ouverte
			exited, drain = nil, time.After(2*time.Second)
		case <-drain:
			break loop
		case <-tick.C:
			s, quiet := clean(tail), time.Since(last)
			switch {
			case fail != "":
			case !closing.IsZero():
				if time.Since(closing) > 20*time.Second {
					killTree(b.cmd)
					closing = time.Now()
				}
			case quiet > time.Second && choiceRe.MatchString(s):
				if strings.Contains(s, "UPDATE AMUMSS") { // la mise à jour d'AMUMSS reste au choix du joueur
					in.Write([]byte("N"))
					tail = nil
				} else {
					fail = T("rb_question")
					recent = append(recent, s)
					killTree(b.cmd)
				}
			case quiet > time.Second && pauseRe.MatchString(s):
				fail = T("rb_blocked")
				killTree(b.cmd)
			case quiet > buildIdle:
				fail = T("rb_stall")
				killTree(b.cmd)
			}
		}
	}
	in.Close()
	out.Close()
	go func() { // vide la lecture restée en attente
		for range ch {
		}
	}()
	if exited != nil {
		<-exited
	}

	b.mu.Lock()
	defer b.mu.Unlock()
	b.cmd = nil
	switch {
	case b.stop:
		b.job = Job{}
	case fail == "" && finished:
		b.job.Phase, b.job.Errors, b.job.Details = "ready", nerr, errs
	default:
		if fail == "" {
			fail = T("rb_blocked")
		}
		b.job.Phase, b.job.Error, b.job.Details = "error", fail, recent
	}
}

// clean retire les couleurs et ne garde que l'état final d'une ligne réécrite.
func clean(b []byte) string {
	s := strings.TrimRight(ansiRe.ReplaceAllString(strings.ToValidUTF8(string(b), "?"), ""), "\r")
	return strings.TrimSpace(s[strings.LastIndexByte(s, '\r')+1:])
}

func isAmumssTool(folder string) bool { return strings.HasPrefix(folder, "__________AMUMSS") }

// diffBuilt compare un mod créé par AMUMSS à celui du jeu.
func (a *App) diffBuilt(folder string) (map[string][]byte, error) {
	src, r := filepath.Join(a.cfg.Amumss, "CreatedMODS", folder), map[string][]byte{}
	err := filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
		if err != nil || !d.Type().IsRegular() {
			return err
		}
		rel, err := filepath.Rel(src, p)
		if err != nil {
			return err
		}
		nb, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		dst := filepath.Join(a.modsDir(), folder, rel)
		ob, err := os.ReadFile(dst)
		if errors.Is(err, fs.ErrNotExist) || err == nil && !bytes.Equal(ob, nb) {
			r[dst] = nb
			return nil
		}
		return err
	})
	return r, err
}

func (a *App) built() ([]Built, error) {
	es, err := os.ReadDir(filepath.Join(a.cfg.Amumss, "CreatedMODS"))
	if err != nil {
		return nil, err
	}
	r := []Built{}
	for _, e := range es {
		if !e.IsDir() || isAmumssTool(e.Name()) {
			continue
		}
		f, err := a.diffBuilt(e.Name())
		if err != nil {
			return nil, explain(err, e.Name())
		}
		r = append(r, Built{e.Name(), isDir(filepath.Join(a.modsDir(), e.Name())), len(f)})
	}
	return r, nil
}

// installBuilt copie dans le jeu les mods choisis, en une seule opération annulable.
func (a *App) installBuilt(folders []string) error {
	if gameRunning() {
		return errRunning()
	}
	l, err := a.built()
	if err != nil {
		return err
	}
	files := map[string][]byte{}
	var names []string
	for _, m := range l {
		for _, f := range folders {
			if f != m.Folder || m.Changed == 0 {
				continue
			}
			d, err := a.diffBuilt(f)
			if err != nil {
				return explain(err, f)
			}
			for p, b := range d {
				files[p] = b
			}
			names = append(names, f)
		}
	}
	if len(files) == 0 {
		return nil
	}
	sort.Strings(names)
	return a.commit(T("rb_h"), names, files)
}
