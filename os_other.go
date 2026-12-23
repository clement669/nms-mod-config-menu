//go:build !windows

package main

import (
	"fmt"
	"os"
)

var apiBase = os.Getenv("NMSC_API")
var dlBase = os.Getenv("NMSC_API")

func validExe(b []byte) bool { return len(b) > 1<<20 }

func dataDir() string              { return os.Getenv("NMSC_DATA") }
func systemLang() string           { return os.Getenv("NMSC_LANG") }
func fatal(s string)               { fmt.Println(s) }
func gameRunning() bool            { _, e := os.Stat(os.Getenv("NMSC_RUNFILE")); return e == nil }
func findGame() string             { return os.Getenv("NMSC_GAME") }
func findAmumss() string           { return os.Getenv("NMSC_AMUMSS") }
func openFolder(string) error      { return nil }
func openURL(string) error         { return nil }
func runBuild(string) error        { return nil }
func openWindow(_, _ string) error { return nil }
