package main

import (
	"os"
	"os/exec"
	"runtime"
	"syscall"
	"unsafe"

	"github.com/wailsapp/go-webview2/pkg/edge"
	"github.com/wailsapp/go-webview2/webviewloader"
)

// La fenêtre de l'outil : sans bandeau Windows, l'interface dessine le sien.
// Elle repose sur WebView2 ; s'il manque, l'outil s'ouvre dans Edge.

func init() { runtime.LockOSThread() } // Windows attend la fenêtre et ses messages sur le même fil

var (
	user32 = syscall.NewLazyDLL("user32.dll")
	dwmapi = syscall.NewLazyDLL("dwmapi.dll")

	pDefWindowProc = user32.NewProc("DefWindowProcW")
	pSendMessage   = user32.NewProc("SendMessageW")
	pPostMessage   = user32.NewProc("PostMessageW")
	pShowWindow    = user32.NewProc("ShowWindow")
	pIsZoomed      = user32.NewProc("IsZoomed")
	pMetrics       = user32.NewProc("GetSystemMetricsForDpi")
	pDpi           = user32.NewProc("GetDpiForWindow")
	pSetWindowPos  = user32.NewProc("SetWindowPos")
)

const (
	wmDestroy       = 0x0002
	wmMove          = 0x0003
	wmSize          = 0x0005
	wmSetFocus      = 0x0007
	wmClose         = 0x0010
	wmGetMinMaxInfo = 0x0024
	wmNcCalcSize    = 0x0083
	wmNcLButtonDown = 0x00A1
	wmTimer         = 0x0113
	wmDpiChanged    = 0x02E0

	minW, minH = 760, 520
)

type rect struct{ l, t, r, b int32 }
type point struct{ x, y int32 }
type placement struct {
	size, flags, show uint32
	min, max          point
	normal            rect
}

func dword(root syscall.Handle, path, name string, def uint32) uint32 {
	var k syscall.Handle
	p, _ := syscall.UTF16PtrFromString(path)
	if syscall.RegOpenKeyEx(root, p, 0, syscall.KEY_READ, &k) != nil {
		return def
	}
	defer syscall.RegCloseKey(k)
	n, _ := syscall.UTF16PtrFromString(name)
	var v, typ uint32
	size := uint32(4)
	if syscall.RegQueryValueEx(k, n, nil, &typ, (*byte)(unsafe.Pointer(&v)), &size) != nil || typ != syscall.REG_DWORD {
		return def
	}
	return v
}

func hasWebView() bool {
	if os.Getenv("NMSC_EDGE") != "" {
		return false
	}
	v, err := webviewloader.GetAvailableCoreWebView2BrowserVersionString("")
	return err == nil && v != ""
}

// window est la fenêtre ouverte, pour la fermer depuis un autre fil.
var window uintptr

func closeWindow() { pPostMessage.Call(window, wmClose, 0, 0) }

// runWindow affiche la fenêtre et rend la main quand elle est fermée.
func runWindow(url, data string, pos WinPos, save func(WinPos)) {
	dark := dword(syscall.HKEY_CURRENT_USER, `Software\Microsoft\Windows\CurrentVersion\Themes\Personalize`, "AppsUseLightTheme", 1) == 0
	bg := [3]uint8{0xe6, 0xee, 0xeb}
	if dark {
		bg = [3]uint8{0x17, 0x28, 0x2c}
	}

	cr := edge.NewChromium()
	cr.DataPath = data
	edgeInstead := func(error) {
		// La bibliothèque ferme le programme après une erreur : on repart dans Edge.
		if exe, err := os.Executable(); err == nil {
			c := exec.Command(exe)
			c.Env = append(os.Environ(), "NMSC_EDGE=1", "NMSC_RESUME=", "NMSC_PORT=", "NMSC_TOKEN=")
			c.Start()
		}
	}
	cr.SetErrorCallback(edgeInstead)
	ready, shown := false, false
	scale := func(h uintptr) float64 {
		d, _, _ := pDpi.Call(h)
		if d == 0 {
			d = 96
		}
		return float64(d) / 96
	}
	applyScale := func(h uintptr) {
		if c := cr.GetController(); c != nil {
			if c3 := c.GetICoreWebView2Controller3(); c3 != nil {
				c3.PutRasterizationScale(scale(h))
			}
		}
	}
	show := func(h uintptr) {
		if shown {
			return
		}
		shown = true
		cmd := uintptr(1)
		if pos.Max {
			cmd = 3
		}
		pShowWindow.Call(h, cmd)
		user32.NewProc("SetForegroundWindow").Call(h)
		cr.Hide() // créée dans une fenêtre cachée, la page ne se dessine qu'après ce rappel
		cr.Show()
		cr.Resize()
		cr.Focus()
	}

	proc := syscall.NewCallback(func(h, msg, w, l uintptr) uintptr {
		def := func() uintptr { r, _, _ := pDefWindowProc.Call(h, msg, w, l); return r }
		switch msg {
		case wmNcCalcSize:
			if w == 0 {
				return def()
			}
			// On garde les bords (redimensionnement, ombre, coins) et on rend le bandeau à l'interface.
			rc := (*rect)(ptr(l))
			top := rc.t
			if r := def(); r != 0 {
				return r
			}
			rc.t = top
			if z, _, _ := pIsZoomed.Call(h); z != 0 {
				d, _, _ := pDpi.Call(h)
				a, _, _ := pMetrics.Call(33, d) // SM_CYSIZEFRAME
				b, _, _ := pMetrics.Call(92, d) // SM_CXPADDEDBORDER
				rc.t += int32(a + b)
			}
			return 0
		case wmGetMinMaxInfo:
			m := (*[5]point)(ptr(l))
			s := scale(h)
			m[3] = point{int32(minW * s), int32(minH * s)}
			return 0
		case wmSize:
			if ready && w != 1 {
				cr.Resize()
				if w == 2 {
					cr.Eval("window.onMax&&onMax(true)")
				} else {
					cr.Eval("window.onMax&&onMax(false)")
				}
			}
			return 0
		case wmMove:
			if ready {
				cr.NotifyParentWindowPositionChanged()
			}
			return 0
		case wmSetFocus:
			if ready && shown {
				cr.Focus()
			}
			return 0
		case wmDpiChanged:
			r := (*rect)(ptr(l))
			pSetWindowPos.Call(h, 0, uintptr(r.l), uintptr(r.t), uintptr(r.r-r.l), uintptr(r.b-r.t), 0x14)
			if ready {
				applyScale(h)
				cr.Resize()
			}
			return 0
		case wmTimer: // la page tarde : mieux vaut une fenêtre vide que rien
			user32.NewProc("KillTimer").Call(h, w)
			show(h)
			return 0
		case wmClose:
			p := placement{size: uint32(unsafe.Sizeof(placement{}))}
			if ok, _, _ := user32.NewProc("GetWindowPlacement").Call(h, uintptr(unsafe.Pointer(&p))); ok != 0 && shown {
				s := scale(h)
				z, _, _ := pIsZoomed.Call(h)
				save(WinPos{W: int(float64(p.normal.r-p.normal.l)/s + .5), H: int(float64(p.normal.b-p.normal.t)/s + .5), Max: z != 0})
			}
			cr.ShuttingDown()
			user32.NewProc("DestroyWindow").Call(h)
			return 0
		case wmDestroy:
			user32.NewProc("PostQuitMessage").Call(0)
			return 0
		}
		return def()
	})

	inst, _, _ := syscall.NewLazyDLL("kernel32.dll").NewProc("GetModuleHandleW").Call(0)
	icon, _, _ := user32.NewProc("LoadIconW").Call(inst, 1)
	cursor, _, _ := user32.NewProc("LoadCursorW").Call(0, 32512)
	brush, _, _ := syscall.NewLazyDLL("gdi32.dll").NewProc("CreateSolidBrush").Call(uintptr(bg[0]) | uintptr(bg[1])<<8 | uintptr(bg[2])<<16)
	name, _ := syscall.UTF16PtrFromString("NMSModConfigMenu")
	title, _ := syscall.UTF16PtrFromString("NMS Mod Config Menu")
	wc := struct {
		size, style            uint32
		proc                   uintptr
		clsExtra, wndExtra     int32
		inst, icon, cursor, bg uintptr
		menu, name             *uint16
		small                  uintptr
	}{style: 3, proc: proc, inst: inst, icon: icon, cursor: cursor, bg: brush, name: name, small: icon}
	wc.size = uint32(unsafe.Sizeof(wc))
	user32.NewProc("RegisterClassExW").Call(uintptr(unsafe.Pointer(&wc)))

	var work rect
	user32.NewProc("SystemParametersInfoW").Call(0x30, 0, uintptr(unsafe.Pointer(&work)), 0)
	d, _, _ := user32.NewProc("GetDpiForSystem").Call()
	s := max(float64(d)/96, 1)
	if pos.W < minW || pos.H < minH {
		pos.W, pos.H = 1280, 860
	}
	ww, wh := min(int32(float64(pos.W)*s), work.r-work.l), min(int32(float64(pos.H)*s), work.b-work.t)
	x, y := work.l+(work.r-work.l-ww)/2, work.t+(work.b-work.t-wh)/2
	h, _, _ := user32.NewProc("CreateWindowExW").Call(0, uintptr(unsafe.Pointer(name)), uintptr(unsafe.Pointer(title)),
		0x00CF0000, // WS_OVERLAPPEDWINDOW
		uintptr(x), uintptr(y), uintptr(ww), uintptr(wh), 0, 0, inst, 0)
	if h == 0 {
		edgeInstead(nil)
		return
	}
	window = h
	attr := func(id, v uint32) {
		dwmapi.NewProc("DwmSetWindowAttribute").Call(h, uintptr(id), uintptr(unsafe.Pointer(&v)), 4)
	}
	attr(33, 2) // coins arrondis (Windows 11)
	if dark {
		attr(20, 1)
	}
	pSetWindowPos.Call(h, 0, 0, 0, 0, 0, 0x37) // recalcule le cadre

	cr.MessageCallback = func(m string, _ *edge.ICoreWebView2, _ *edge.ICoreWebView2WebMessageReceivedEventArgs) {
		grab := func(ht uintptr) {
			var p point
			user32.NewProc("GetCursorPos").Call(uintptr(unsafe.Pointer(&p)))
			user32.NewProc("ReleaseCapture").Call()
			pPostMessage.Call(h, wmNcLButtonDown, ht, uintptr(uint32(uint16(p.x))|uint32(uint16(p.y))<<16))
		}
		switch m {
		case "drag":
			grab(2)
		case "top":
			grab(12)
		case "min":
			pShowWindow.Call(h, 6)
		case "max":
			cmd := uintptr(3)
			if z, _, _ := pIsZoomed.Call(h); z != 0 {
				cmd = 9
			}
			pShowWindow.Call(h, cmd)
		case "close":
			pPostMessage.Call(h, wmClose, 0, 0)
		}
	}
	cr.NavigationCompletedCallback = func(*edge.ICoreWebView2, *edge.ICoreWebView2NavigationCompletedEventArgs) { show(h) }
	cr.Embed(h)
	ready = true
	if set, err := cr.GetSettings(); err == nil {
		set.PutIsStatusBarEnabled(false)
		set.PutAreDevToolsEnabled(false)
		set.PutAreDefaultContextMenusEnabled(false)
	}
	cr.PutIsPasswordAutosaveEnabled(false)
	cr.SetBackgroundColour(bg[0], bg[1], bg[2], 255)
	applyScale(h)
	cr.Resize()
	cr.Navigate(url)
	user32.NewProc("SetTimer").Call(h, 1, 6000, 0)

	var msg struct {
		h       uintptr
		m       uint32
		w, l    uintptr
		time    uint32
		pt      point
		private uint32
	}
	get, trans, disp := user32.NewProc("GetMessageW"), user32.NewProc("TranslateMessage"), user32.NewProc("DispatchMessageW")
	for {
		r, _, _ := get.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
		if int32(r) <= 0 {
			return
		}
		trans.Call(uintptr(unsafe.Pointer(&msg)))
		disp.Call(uintptr(unsafe.Pointer(&msg)))
	}
}

// ptr lit une adresse reçue de Windows.
func ptr(p uintptr) unsafe.Pointer { return *(*unsafe.Pointer)(unsafe.Pointer(&p)) }
