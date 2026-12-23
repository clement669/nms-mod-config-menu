package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"syscall"
	"unsafe"
)

// Variables pour que les tests puissent viser un faux serveur.
var apiBase = "https://api.github.com"
var dlBase = "https://github.com"
var rawBase = "https://raw.githubusercontent.com"

func osName() string {
	v := regString(syscall.HKEY_LOCAL_MACHINE, `SOFTWARE\Microsoft\Windows NT\CurrentVersion`, "CurrentBuildNumber")
	return "Windows " + v
}

func validExe(b []byte) bool { return len(b) > 1<<20 && b[0] == 'M' && b[1] == 'Z' }

func dataDir() string { return filepath.Join(os.Getenv("LOCALAPPDATA"), "NMSModConfig") }

func fatal(s string) {
	t, _ := syscall.UTF16PtrFromString(s)
	c, _ := syscall.UTF16PtrFromString("NMS Mod Config Menu")
	syscall.NewLazyDLL("user32.dll").NewProc("MessageBoxW").Call(0, uintptr(unsafe.Pointer(t)), uintptr(unsafe.Pointer(c)), 0x10)
}

// systemLang donne la langue d'affichage de Windows.
func systemLang() string {
	id, _, _ := syscall.NewLazyDLL("kernel32.dll").NewProc("GetUserDefaultUILanguage").Call()
	return map[uintptr]string{0x07: "de", 0x09: "en", 0x0a: "es", 0x0c: "fr", 0x16: "pt"}[id&0x3ff]
}

func gameRunning() bool {
	h, err := syscall.CreateToolhelp32Snapshot(syscall.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return false
	}
	defer syscall.CloseHandle(h)
	var e syscall.ProcessEntry32
	e.Size = uint32(unsafe.Sizeof(e))
	for err = syscall.Process32First(h, &e); err == nil; err = syscall.Process32Next(h, &e) {
		if strings.EqualFold(syscall.UTF16ToString(e.ExeFile[:]), "NMS.exe") {
			return true
		}
	}
	return false
}

func regString(root syscall.Handle, path, name string) string {
	var k syscall.Handle
	p, _ := syscall.UTF16PtrFromString(path)
	if syscall.RegOpenKeyEx(root, p, 0, syscall.KEY_READ, &k) != nil {
		return ""
	}
	defer syscall.RegCloseKey(k)
	n, _ := syscall.UTF16PtrFromString(name)
	buf := make([]uint16, 1024)
	size, typ := uint32(len(buf)*2), uint32(0)
	if syscall.RegQueryValueEx(k, n, nil, &typ, (*byte)(unsafe.Pointer(&buf[0])), &size) != nil || typ != syscall.REG_SZ {
		return ""
	}
	return syscall.UTF16ToString(buf)
}

func drives() []string {
	var r []string
	for c := 'C'; c <= 'Z'; c++ {
		if d := string(c) + `:\`; isDir(d) {
			r = append(r, d)
		}
	}
	return r
}

var libRe = regexp.MustCompile(`"path"\s+"([^"]+)"`)

func findGame() string {
	var libs []string
	for _, s := range []string{
		regString(syscall.HKEY_CURRENT_USER, `Software\Valve\Steam`, "SteamPath"),
		regString(syscall.HKEY_LOCAL_MACHINE, `SOFTWARE\WOW6432Node\Valve\Steam`, "InstallPath"),
		`C:\Program Files (x86)\Steam`} {
		if s == "" {
			continue
		}
		s = filepath.FromSlash(s)
		libs = append(libs, s)
		if b, err := os.ReadFile(filepath.Join(s, "steamapps", "libraryfolders.vdf")); err == nil {
			for _, m := range libRe.FindAllStringSubmatch(string(b), -1) {
				libs = append(libs, strings.ReplaceAll(m[1], `\\`, `\`))
			}
		}
	}
	for _, d := range drives() {
		libs = append(libs, d+"SteamLibrary")
	}
	for _, l := range libs {
		if g := filepath.Join(l, "steamapps", "common", "No Man's Sky"); isGame(g) {
			return g
		}
	}
	for _, d := range drives() {
		for _, g := range []string{d + `GOG Galaxy\Games\No Man's Sky`, d + `GOG Games\No Man's Sky`, d + `Program Files (x86)\GOG Galaxy\Games\No Man's Sky`} {
			if isGame(g) {
				return g
			}
		}
	}
	return ""
}

func findAmumss() string {
	for _, d := range drives() {
		es, _ := os.ReadDir(d)
		for _, e := range es {
			if e.IsDir() && isAmumss(filepath.Join(d, e.Name())) {
				return filepath.Join(d, e.Name())
			}
		}
	}
	return ""
}

func openFolder(p string) error { return exec.Command("explorer.exe", p).Start() }

// openText ouvre toujours le Bloc-notes : le fichier vient d'un mod, on ne lance rien d'autre.
func openText(p string) error { return exec.Command("notepad.exe", p).Start() }

func openURL(u string) error {
	return exec.Command("rundll32.exe", "url.dll,FileProtocolHandler", u).Start()
}

func runBuild(dir string) error {
	c := exec.Command("cmd.exe", "/c", "BUILDMOD.bat")
	c.Dir = dir
	c.SysProcAttr = &syscall.SysProcAttr{CreationFlags: 0x10} // nouvelle console
	return c.Start()
}

// buildCmd prépare AMUMSS sans fenêtre : l'outil lit sa sortie et lui répond.
func buildCmd(dir string, opts []string) *exec.Cmd {
	c := exec.Command("cmd.exe", append([]string{"/d", "/c", "BUILDMOD.bat"}, opts...)...)
	c.Dir = dir
	c.SysProcAttr = &syscall.SysProcAttr{CreationFlags: 0x08000000}
	return c
}

func killTree(c *exec.Cmd) {
	k := exec.Command("taskkill.exe", "/T", "/F", "/PID", strconv.Itoa(c.Process.Pid))
	k.SysProcAttr = &syscall.SysProcAttr{CreationFlags: 0x08000000}
	k.Run()
}

func openEdge(u, profile string) error {
	for _, v := range []string{"ProgramFiles(x86)", "ProgramFiles"} {
		e := filepath.Join(os.Getenv(v), "Microsoft", "Edge", "Application", "msedge.exe")
		if _, err := os.Stat(e); err == nil {
			return exec.Command(e, "--app="+u, "--user-data-dir="+profile, "--window-size=1280,860", "--no-first-run", "--no-default-browser-check", "--disable-extensions", "--disable-sync", "--disable-background-mode").Start()
		}
	}
	return openURL(u)
}
