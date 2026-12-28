package main

import (
	goruntime "runtime"
	"strings"
	"sync"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"

	"laggo/internal/app"
)

var (
	gdi32            = windows.NewLazySystemDLL("gdi32.dll")
	registerClass    = user32.NewProc("RegisterClassExW")
	createWindow     = user32.NewProc("CreateWindowExW")
	destroyWindow    = user32.NewProc("DestroyWindow")
	defWindow        = user32.NewProc("DefWindowProcW")
	postQuit         = user32.NewProc("PostQuitMessage")
	postMessage      = user32.NewProc("PostMessageW")
	dispatchMessage  = user32.NewProc("DispatchMessageW")
	updateLayered    = user32.NewProc("UpdateLayeredWindow")
	setWindowPos     = user32.NewProc("SetWindowPos")
	showWindow       = user32.NewProc("ShowWindow")
	setTimer         = user32.NewProc("SetTimer")
	killTimer        = user32.NewProc("KillTimer")
	monitorFrom      = user32.NewProc("MonitorFromWindow")
	monitorInfo      = user32.NewProc("GetMonitorInfoW")
	clientRect       = user32.NewProc("GetClientRect")
	clientToScreen   = user32.NewProc("ClientToScreen")
	isIconic         = user32.NewProc("IsIconic")
	systemMetrics    = user32.NewProc("GetSystemMetrics")
	windowAt         = user32.NewProc("WindowFromPoint")
	windowDPI        = user32.NewProc("GetDpiForWindow")
	createDC         = gdi32.NewProc("CreateCompatibleDC")
	deleteDC         = gdi32.NewProc("DeleteDC")
	createDIB        = gdi32.NewProc("CreateDIBSection")
	selectObject     = gdi32.NewProc("SelectObject")
	deleteObject     = gdi32.NewProc("DeleteObject")
	overlayClassName = windows.StringToUTF16Ptr("LagGoOverlay")
)

const (
	badgeChanged = 0x8001
	badgeClose   = 0x8002
	followTimer  = 7
)

type rect struct{ left, top, right, bottom int32 }

type point struct{ x, y int32 }

type windowClass struct {
	size, style                        uint32
	proc                               uintptr
	extra, more                        int32
	instance, icon, cursor, background uintptr
	menu, name                         *uint16
	small                              uintptr
}

type overlay struct {
	mu         sync.Mutex
	window     uintptr
	badge      app.Badge
	pen        *canvas
	wide, tall int32
	spot       point
	shown      bool
	covered    int
	ended      chan struct{}
}

var layer overlay

func (o *overlay) start() {
	ready := make(chan struct{})
	o.ended = make(chan struct{})
	go func() {
		goruntime.LockOSThread()
		defer close(o.ended)
		pen, err := newCanvas()
		if err != nil {
			close(ready)
			return
		}
		defer pen.close()
		c := windowClass{proc: windows.NewCallback(overlayProc), name: overlayClassName}
		c.size = uint32(unsafe.Sizeof(c))
		registerClass.Call(uintptr(unsafe.Pointer(&c)))
		w, _, _ := createWindow.Call(0x80000|0x20|0x8|0x80|0x8000000, uintptr(unsafe.Pointer(overlayClassName)), 0, 0x80000000, 0, 0, 10, 10, 0, 0, 0, 0)
		o.mu.Lock()
		o.window, o.pen = w, pen
		o.mu.Unlock()
		close(ready)
		if w == 0 {
			return
		}
		var m message
		for {
			r, _, _ := getMessage.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
			if int32(r) <= 0 {
				return
			}
			dispatchMessage.Call(uintptr(unsafe.Pointer(&m)))
		}
	}()
	<-ready
}

func (o *overlay) set(b app.Badge) {
	o.mu.Lock()
	defer o.mu.Unlock()
	if o.window == 0 || !b.Show && !o.badge.Show {
		return
	}
	o.badge = b
	postMessage.Call(o.window, badgeChanged, 0, 0)
}

func (o *overlay) stop() {
	o.mu.Lock()
	w := o.window
	o.window = 0
	o.mu.Unlock()
	if w != 0 {
		postMessage.Call(w, badgeClose, 0, 0)
		select {
		case <-o.ended:
		case <-time.After(3 * time.Second):
		}
	}
}

func overlayProc(w, msg, wp, lp uintptr) uintptr {
	switch msg {
	case badgeChanged:
		layer.apply(w)
		return 0
	case badgeClose:
		destroyWindow.Call(w)
		return 0
	case 0x2:
		postQuit.Call(0)
		return 0
	case 0x113:
		layer.follow(w)
		return 0
	case 0x84:
		return ^uintptr(0)
	}
	r, _, _ := defWindow.Call(w, msg, wp, lp)
	return r
}

func (o *overlay) hide(w uintptr) {
	killTimer.Call(w, followTimer)
	o.conceal(w)
}

func (o *overlay) conceal(w uintptr) {
	if o.shown {
		showWindow.Call(w, 0)
		o.shown = false
	}
}

func scaleOf(target uintptr) float32 {
	dpi, _, _ := windowDPI.Call(target)
	if dpi == 0 {
		dpi = 96
	}
	return float32(dpi) / 96
}

func screenOf(target uintptr) rect {
	info := struct {
		size       uint32
		full, work rect
		flags      uint32
	}{size: 40}
	m, _, _ := monitorFrom.Call(target, 1)
	monitorInfo.Call(m, uintptr(unsafe.Pointer(&info)))
	return info.work
}

func clientOf(target uintptr) (rect, bool) {
	var inside rect
	var corner point
	hidden, _, _ := isIconic.Call(target)
	r, _, _ := clientRect.Call(target, uintptr(unsafe.Pointer(&inside)))
	if hidden != 0 || r == 0 || inside.right <= 0 || inside.bottom <= 0 {
		return rect{}, false
	}
	clientToScreen.Call(target, uintptr(unsafe.Pointer(&corner)))
	left, _, _ := systemMetrics.Call(76)
	top, _, _ := systemMetrics.Call(77)
	wide, _, _ := systemMetrics.Call(78)
	tall, _, _ := systemMetrics.Call(79)
	x, y := int32(left), int32(top)
	return rect{max(corner.x, x), max(corner.y, y), min(corner.x+inside.right, x+int32(wide)), min(corner.y+inside.bottom, y+int32(tall))}, true
}

func (o *overlay) place(b app.Badge) (point, bool) {
	target := uintptr(b.Window)
	if target == 0 {
		target = uintptr(windows.GetForegroundWindow())
	}
	area := screenOf(target)
	if b.Window != 0 {
		inside, ok := clientOf(target)
		if !ok || inside.right-inside.left < o.wide || inside.bottom-inside.top < o.tall {
			return point{}, false
		}
		area = inside
	}
	s := scaleOf(target)
	gapX, gapY := int32(float32(b.ShiftX)*s), int32(float32(b.ShiftY+b.Bar)*s)
	at := point{area.left + gapX, area.top + gapY}
	if strings.HasSuffix(b.Corner, "right") {
		at.x = area.right - gapX - o.wide
	} else if strings.HasSuffix(b.Corner, "center") {
		at.x = (area.left + area.right - o.wide) / 2
	}
	if strings.HasPrefix(b.Corner, "bottom") {
		at.y = area.bottom - gapY - o.tall
	}
	at.x = max(area.left, min(at.x, area.right-o.wide))
	at.y = max(area.top, min(at.y, area.bottom-o.tall))
	return at, true
}

func owner(w uintptr) uint32 {
	var pid uint32
	_, _ = windows.GetWindowThreadProcessId(windows.HWND(w), &pid)
	return pid
}

func (o *overlay) clearView(b app.Badge, at point) bool {
	if b.Window == 0 || uintptr(windows.GetForegroundWindow()) == uintptr(b.Window) {
		return true
	}
	game := owner(uintptr(b.Window))
	for _, x := range []int32{at.x + 2, at.x + o.wide/2, at.x + o.wide - 3} {
		under, _, _ := windowAt.Call(uintptr(uint32(x)) | uintptr(uint32(at.y+o.tall/2))<<32)
		if under == 0 || owner(under) != game {
			return false
		}
	}
	return true
}

func (o *overlay) follow(w uintptr) {
	o.mu.Lock()
	b := o.badge
	o.mu.Unlock()
	if b.Window == 0 || !b.Show {
		return
	}
	at, ok := o.place(b)
	if !ok || !o.clearView(b, at) {
		if o.covered++; o.covered >= 2 && !b.Force {
			o.conceal(w)
		}
		return
	}
	o.covered = 0
	if at != o.spot {
		o.spot = at
		setWindowPos.Call(w, ^uintptr(0), uintptr(at.x), uintptr(at.y), 0, 0, 0x1|0x10)
	}
	if !o.shown {
		o.apply(w)
	}
}

func (o *overlay) apply(w uintptr) {
	o.mu.Lock()
	b := o.badge
	o.mu.Unlock()
	if !b.Show {
		o.hide(w)
		return
	}
	setTimer.Call(w, followTimer, 120, 0)
	target := uintptr(b.Window)
	if target == 0 {
		target = uintptr(windows.GetForegroundWindow())
	}
	plan := o.pen.arrange(b, scaleOf(target))
	o.wide, o.tall = plan.wide, plan.tall
	at, ok := o.place(b)
	if ok = ok && o.clearView(b, at); !ok && b.Force {
		b.Window = 0
		at, ok = o.place(b)
	}
	if !ok {
		o.conceal(w)
		return
	}
	o.spot, o.covered = at, 0
	if present(w, at, plan.wide, plan.tall, 1, func(pixels unsafe.Pointer) { o.pen.draw(b, plan, pixels) }) {
		o.shown = true
	}
}

func present(w uintptr, at point, wide, tall int32, fade float32, draw func(unsafe.Pointer)) bool {
	screen, _, _ := createDC.Call(0)
	if screen == 0 {
		return false
	}
	defer deleteDC.Call(screen)
	head := struct {
		size                     uint32
		wide, tall               int32
		planes, bits             uint16
		compression, imageSize   uint32
		x, y                     int32
		used, important, padding uint32
	}{size: 40, wide: wide, tall: -tall, planes: 1, bits: 32}
	var pixels unsafe.Pointer
	image, _, _ := createDIB.Call(screen, uintptr(unsafe.Pointer(&head)), 0, uintptr(unsafe.Pointer(&pixels)), 0, 0)
	if image == 0 || pixels == nil {
		return false
	}
	defer deleteObject.Call(image)
	old, _, _ := selectObject.Call(screen, image)
	defer selectObject.Call(screen, old)
	draw(pixels)
	size, from := point{wide, tall}, point{}
	blend := uint32(max(0, min(fade, 1))*255)<<16 | 1<<24
	updateLayered.Call(w, 0, uintptr(unsafe.Pointer(&at)), uintptr(unsafe.Pointer(&size)), screen, uintptr(unsafe.Pointer(&from)), 0, uintptr(unsafe.Pointer(&blend)), 2)
	setWindowPos.Call(w, ^uintptr(0), 0, 0, 0, 0, 0x1|0x2|0x10|0x40)
	return true
}

func (d *desktop) Badge(b app.Badge) { layer.set(b) }

func (d *desktop) Play(sound []byte) {
	d.playing.Lock()
	defer d.playing.Unlock()
	if len(sound) == 0 {
		playSound.Call(0, 0, 0)
		d.sound = nil
		return
	}
	playSound.Call(uintptr(unsafe.Pointer(&sound[0])), 0, 0x1|0x2|0x4)
	d.sound = sound
}

func (d *desktop) Alert() { messageBeep.Call(0x30) }

func (d *desktop) Open(uri string) error {
	return windows.ShellExecute(0, windows.StringToUTF16Ptr("open"), windows.StringToUTF16Ptr(uri), nil, nil, 1)
}

func (d *desktop) Allow() error {
	user, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		return err
	}
	dir, err := windows.GetSystemDirectory()
	if err != nil {
		return err
	}
	command := "-NoProfile -WindowStyle Hidden -Command \"$env:PSModulePath=$PSHOME+'\\Modules';Add-LocalGroupMember -SID S-1-5-32-559 -Member " + user.User.Sid.String() + "\""
	return windows.ShellExecute(0, windows.StringToUTF16Ptr("runas"), windows.StringToUTF16Ptr(dir+`\WindowsPowerShell\v1.0\powershell.exe`), windows.StringToUTF16Ptr(command), nil, 0)
}
