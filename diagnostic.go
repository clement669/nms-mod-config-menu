package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"math/bits"
	"os"
	"path/filepath"
	"sort"
)

// Recherche du mod en cause : on coupe la liste des suspects en deux à chaque
// essai. L'état est gardé sur disque, l'outil peut être fermé entre deux essais.

type Diag struct {
	Phase    string          `json:"phase"` // vide, first, half, found, clean
	Step     int             `json:"step"`
	Left     int             `json:"left"`
	Suspects []string        `json:"suspects"`
	Testing  []string        `json:"testing"`
	Good     []string        `json:"good"`
	Saved    map[string]bool `json:"saved"`
}

func (a *App) diagFile() string { return filepath.Join(a.data, "diagnostic.json") }

func (a *App) loadDiag() {
	if b, err := os.ReadFile(a.diagFile()); err == nil {
		json.Unmarshal(b, &a.diag)
	}
}

func (a *App) saveDiag() error {
	if a.diag.Phase == "" {
		os.Remove(a.diagFile())
		return nil
	}
	b, _ := json.MarshalIndent(a.diag, "", " ")
	return os.WriteFile(a.diagFile(), b, 0o644)
}

// only active seulement les mods donnés, parmi ceux du départ.
func (a *App) only(saved map[string]bool, lists ...[]string) error {
	on := map[string]bool{}
	for f, was := range saved {
		on[f] = false
		if lists == nil {
			on[f] = was
		}
	}
	for _, l := range lists {
		for _, f := range l {
			on[f] = true
		}
	}
	files, lines, err := a.enableFiles(on)
	if err != nil || len(files) == 0 {
		return err
	}
	return a.commit(T("dg_title"), lines, files)
}

func (a *App) diagStart() error {
	if gameRunning() {
		return errRunning()
	}
	if a.diag.Phase != "" {
		return nil
	}
	a.rescan()
	d := Diag{Phase: "first", Step: 1, Saved: a.enabledNow()}
	for f, on := range d.Saved {
		if on {
			d.Suspects = append(d.Suspects, f)
		}
	}
	if len(d.Suspects) == 0 {
		return errors.New(T("dg_few"))
	}
	sort.Strings(d.Suspects)
	d.Left = bits.Len(uint(len(d.Suspects) - 1))
	if err := a.only(d.Saved, []string{}); err != nil {
		return err
	}
	a.diag = d
	return a.saveDiag()
}

func (a *App) diagAnswer(bad bool) error {
	if gameRunning() {
		return errRunning()
	}
	d := a.diag
	switch d.Phase {
	case "first":
		if bad {
			d.Phase, d.Left = "clean", 0
			if err := a.only(d.Saved); err != nil {
				return err
			}
			a.diag = d
			return a.saveDiag()
		}
	case "half":
		if bad {
			d.Suspects = d.Testing
		} else {
			d.Good = append(append([]string{}, d.Good...), d.Testing...)
			d.Suspects = d.Suspects[len(d.Testing):]
		}
	default:
		return errChanged()
	}
	a.rescan()
	if len(d.Suspects) == 1 {
		d.Phase, d.Testing, d.Left = "found", nil, 0
		if err := a.only(d.Saved); err != nil {
			return err
		}
	} else {
		d.Phase, d.Testing = "half", d.Suspects[:len(d.Suspects)/2]
		d.Step++
		d.Left = bits.Len(uint(len(d.Suspects) - len(d.Testing) - 1))
		if err := a.only(d.Saved, d.Testing, d.Good); err != nil {
			return err
		}
	}
	a.diag = d
	return a.saveDiag()
}

// diagEnd remet les mods du départ, sauf le coupable si le joueur préfère.
func (a *App) diagEnd(without bool) error {
	if a.diag.Phase == "" {
		return nil
	}
	if gameRunning() {
		return errRunning()
	}
	a.rescan()
	on := a.diag.Saved
	if without && a.diag.Phase == "found" {
		on = map[string]bool{}
		for k, v := range a.diag.Saved {
			on[k] = v && k != a.diag.Suspects[0]
		}
	}
	if err := a.only(on); err != nil {
		return err
	}
	a.diag = Diag{}
	return a.saveDiag()
}

// gameStamp change quand le jeu est mis à jour.
func (a *App) gameStamp() string {
	s, err := os.Stat(filepath.Join(a.cfg.Game, "Binaries", "NMS.exe"))
	if err != nil {
		return ""
	}
	return fmt.Sprintf("%d-%d", s.Size(), s.ModTime().Unix())
}
