//go:build !windows

package main

import (
	"fmt"
	"os"
	"os/exec"
	"syscall"
)

var apiBase = os.Getenv("NMSC_API")
var dlBase = os.Getenv("NMSC_API")
var rawBase = os.Getenv("NMSC_API")

func osName() string { return "Test" }

func validExe(b []byte) bool { return len(b) > 1<<20 }

func dataDir() string         { return os.Getenv("NMSC_DATA") }
func systemLang() string      { return os.Getenv("NMSC_LANG") }
func fatal(s string)          { fmt.Println(s) }
func gameRunning() bool       { _, e := os.Stat(os.Getenv("NMSC_RUNFILE")); return e == nil }
func findGame() string        { return os.Getenv("NMSC_GAME") }
func findAmumss() string      { return os.Getenv("NMSC_AMUMSS") }
func openFolder(string) error { return nil }
func openText(p string) error { return openURL(p) }
func openURL(u string) error  { return os.WriteFile("/tmp/t/url", []byte(u), 0o644) }
func buildCmd(dir string, opts []string) *exec.Cmd {
	c := exec.Command(os.Getenv("NMSC_BUILD"), opts...)
	c.Dir = dir
	c.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	return c
}
func killTree(c *exec.Cmd)                           { syscall.Kill(-c.Process.Pid, syscall.SIGKILL) }
func runBuild(string) error                          { return nil }
func openEdge(_, _ string) error                     { return nil }
func hasWebView() bool                               { return false }
func closeWindow()                                   {}
func runWindow(string, string, WinPos, func(WinPos)) {}
