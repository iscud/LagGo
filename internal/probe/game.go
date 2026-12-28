package probe

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/color"
	"image/png"
	"net/netip"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

var (
	user32               = windows.NewLazySystemDLL("user32.dll")
	gdi32                = windows.NewLazySystemDLL("gdi32.dll")
	getWindowText        = user32.NewProc("GetWindowTextW")
	getWindow            = user32.NewProc("GetWindow")
	getWindowLong        = user32.NewProc("GetWindowLongPtrW")
	extractIcons         = user32.NewProc("PrivateExtractIconsW")
	drawIcon             = user32.NewProc("DrawIconEx")
	destroyIcon          = user32.NewProc("DestroyIcon")
	createDC             = gdi32.NewProc("CreateCompatibleDC")
	deleteDC             = gdi32.NewProc("DeleteDC")
	createDIB            = gdi32.NewProc("CreateDIBSection")
	selectObject         = gdi32.NewProc("SelectObject")
	deleteObject         = gdi32.NewProc("DeleteObject")
	gdiFlush             = gdi32.NewProc("GdiFlush")
	getExtendedTCPTable  = iphlpapi.NewProc("GetExtendedTcpTable")
	steamFolder          = regexp.MustCompile(`(?i)\\steamapps\\common\\([^\\]+)\\`)
	epicFolder           = regexp.MustCompile(`(?i)\\(?:epic games|gog galaxy\\games|gog games|xboxgames|ea games|ubisoft game launcher\\games)\\([^\\]+)\\`)
	gameFolders          = []string{`\steamapps\common\`, `\epic games\`, `\riot games\`, `\gog games\`, `\gog galaxy\games\`, `\xboxgames\`, `\ea games\`, `\ubisoft game launcher\games\`, `\rockstar games\`}
	helpers              = []string{"launcher", "crash", "setup", "install", "unins", "updater", "helper", "webhelper", "riotclient", "steamservice", "anticheat", "easyanticheat", "beservice", "wallpaper", "overlay", "redist"}
	launchers            = []string{"steam.exe", "epicgameslauncher.exe", "robloxstudiobeta.exe", "robloxstudio.exe", "discord.exe", "obs64.exe", "laggo.exe", "explorer.exe", "msedge.exe", "chrome.exe", "firefox.exe", "blender.exe", "code.exe", "unityhub.exe", "aseprite.exe", "soundpad.exe"}
	names                = map[string]string{"cs2": "Counter-Strike 2", "valorant-win64-shipping": "VALORANT", "fortniteclient-win64-shipping": "Fortnite", "gta5": "Grand Theft Auto V", "gta5_enhanced": "Grand Theft Auto V", "fivem": "FiveM", "league of legends": "League of Legends", "r5apex": "Apex Legends", "r5apex_dx12": "Apex Legends", "minecraft.windows": "Minecraft", "javaw": "Minecraft", "robloxplayerbeta": "Roblox", "rocketleague": "Rocket League", "overwatch": "Overwatch 2", "pubg": "PUBG", "tslgame": "PUBG"}
	webPorts             = []uint16{80, 443, 5222, 5223, 8080, 8443}
	fallbackWindowTitles = regexp.MustCompile(`^Minecraft\b`)
)

type Window struct {
	Handle windows.HWND
	PID    uint32
	Path   string
	Title  string
}

type Game struct {
	Exe    string
	Path   string
	Name   string
	Window windows.HWND
	PID    uint32
	Since  time.Time
	Front  bool
}

type Finder struct {
	known  map[string]bool
	read   time.Time
	paths  map[uint32]string
	looked time.Time
	game   *Game
	handle windows.Handle
}

func processPath(pid uint32) string {
	h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
	if err != nil {
		return ""
	}
	defer windows.CloseHandle(h)
	buf := make([]uint16, 1024)
	n := uint32(len(buf))
	if windows.QueryFullProcessImageName(h, 0, &buf[0], &n) != nil {
		return ""
	}
	return windows.UTF16ToString(buf[:n])
}

func title(w windows.HWND) string {
	buf := make([]uint16, 256)
	n, _, _ := getWindowText.Call(uintptr(w), uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	return windows.UTF16ToString(buf[:n])
}

var (
	found      []windows.HWND
	collectOne = syscall.NewCallback(func(w windows.HWND, _ uintptr) uintptr {
		found = append(found, w)
		return 1
	})
	listing = make(chan struct{}, 1)
)

func handles() []windows.HWND {
	listing <- struct{}{}
	defer func() { <-listing }()
	found = nil
	_ = windows.EnumWindows(collectOne, nil)
	return slices.Clone(found)
}

func Windows() []Window {
	var out []Window
	seen := map[uint32]bool{}
	for _, w := range handles() {
		if !windows.IsWindowVisible(w) {
			continue
		}
		owner, _, _ := getWindow.Call(uintptr(w), 4)
		style, _, _ := getWindowLong.Call(uintptr(w), ^uintptr(19))
		if owner != 0 || style&0x80 != 0 {
			continue
		}
		var pid uint32
		_, _ = windows.GetWindowThreadProcessId(w, &pid)
		text := title(w)
		if pid == 0 || seen[pid] || text == "" {
			continue
		}
		seen[pid] = true
		out = append(out, Window{w, pid, processPath(pid), text})
	}
	return out
}

func (f *Finder) refresh(now time.Time) {
	if f.known != nil && now.Sub(f.read) < 5*time.Minute {
		return
	}
	f.known, f.read = map[string]bool{}, now
	const root = `System\GameConfigStore\Children`
	k, err := registry.OpenKey(registry.CURRENT_USER, root, registry.ENUMERATE_SUB_KEYS)
	if err != nil {
		return
	}
	defer k.Close()
	list, _ := k.ReadSubKeyNames(2000)
	for _, name := range list {
		c, err := registry.OpenKey(registry.CURRENT_USER, root+`\`+name, registry.QUERY_VALUE)
		if err != nil {
			continue
		}
		if path, _, err := c.GetStringValue("MatchedExeFullPath"); err == nil {
			f.known[strings.ToLower(path)] = true
		}
		c.Close()
	}
}

func (f *Finder) IsGame(path, text string, added, ignored []string) bool {
	low := strings.ToLower(path)
	exe := filepath.Base(low)
	if low == "" || slices.Contains(ignored, exe) {
		return false
	}
	if slices.Contains(added, exe) {
		return true
	}
	if slices.Contains(launchers, exe) || slices.ContainsFunc(helpers, func(h string) bool { return strings.Contains(exe, h) }) {
		return false
	}
	if exe == "robloxplayerbeta.exe" || (exe == "javaw.exe" || exe == "minecraft.windows.exe") && fallbackWindowTitles.MatchString(text) {
		return true
	}
	return f.known[low] || slices.ContainsFunc(gameFolders, func(d string) bool { return strings.Contains(low, d) })
}

func gameName(path, text string) string {
	exe := strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	if n, ok := names[strings.ToLower(exe)]; ok {
		return n
	}
	for _, r := range []*regexp.Regexp{steamFolder, epicFolder} {
		if m := r.FindStringSubmatch(path); m != nil {
			return m[1]
		}
	}
	if text != "" && len([]rune(text)) <= 40 {
		return text
	}
	return exe
}

func Foreground() (windows.HWND, uint32) {
	w := windows.GetForegroundWindow()
	var pid uint32
	if w != 0 {
		_, _ = windows.GetWindowThreadProcessId(w, &pid)
	}
	return w, pid
}

func (f *Finder) drop() {
	if f.handle != 0 {
		_ = windows.CloseHandle(f.handle)
	}
	f.handle, f.game = 0, nil
}

func (f *Finder) Close() { f.drop() }

func (f *Finder) Find(now time.Time, added, ignored []string) *Game {
	f.refresh(now)
	if f.game != nil {
		e, err := windows.WaitForSingleObject(f.handle, 0)
		if err != nil || e != uint32(windows.WAIT_TIMEOUT) || !f.IsGame(f.game.Path, f.game.Name, append([]string{strings.ToLower(f.game.Exe)}, added...), ignored) {
			f.drop()
		}
	}
	w, pid := Foreground()
	if f.game != nil && pid == f.game.PID {
		f.game.Window, f.game.Front = w, true
		g := *f.game
		return &g
	}
	if f.paths == nil || len(f.paths) > 500 {
		f.paths = map[uint32]string{}
	}
	if pid != 0 {
		path := processPath(pid)
		if text := title(w); f.IsGame(path, text, added, ignored) {
			f.take(Window{w, pid, path, text}, now, true)
		}
	}
	if f.game == nil && now.Sub(f.looked) >= 3*time.Second {
		f.looked = now
		for _, x := range Windows() {
			if f.IsGame(x.Path, x.Title, added, ignored) {
				f.take(x, now, false)
				break
			}
		}
	}
	if f.game == nil {
		return nil
	}
	f.game.Front = pid == f.game.PID
	g := *f.game
	return &g
}

func (f *Finder) take(w Window, now time.Time, front bool) {
	h, err := windows.OpenProcess(windows.SYNCHRONIZE|windows.PROCESS_QUERY_LIMITED_INFORMATION, false, w.PID)
	if err != nil {
		return
	}
	f.drop()
	since := now
	var made, a, b, c windows.Filetime
	if windows.GetProcessTimes(h, &made, &a, &b, &c) == nil {
		since = time.Unix(0, made.Nanoseconds())
	}
	f.handle = h
	f.game = &Game{Exe: filepath.Base(w.Path), Path: w.Path, Name: gameName(w.Path, w.Title), Window: w.Handle, PID: w.PID, Since: since, Front: front}
}

func ServerOf(pid uint32) netip.Addr {
	size := uint32(32 << 10)
	for range 4 {
		buf := make([]uint32, size/4+1)
		r, _, _ := getExtendedTCPTable.Call(uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&size)), 0, windows.AF_INET, 4, 0)
		if r == uintptr(windows.ERROR_INSUFFICIENT_BUFFER) {
			continue
		}
		if r != 0 {
			return netip.Addr{}
		}
		var only netip.Addr
		for i := range int(buf[0]) {
			row := buf[1+i*6 : 7+i*6]
			port := uint16(row[4])<<8 | uint16(row[4])>>8
			if row[0] != 5 || row[5] != pid || slices.Contains(webPorts, port) {
				continue
			}
			a := netip.AddrFrom4(*(*[4]byte)(unsafe.Pointer(&row[3])))
			if !Public(a) || a == only {
				continue
			}
			if only.IsValid() {
				return netip.Addr{}
			}
			only = a
		}
		return only
	}
	return netip.Addr{}
}

type bitmapHeader struct {
	size          uint32
	width, height int32
	planes, bits  uint16
	compression   uint32
	rest          [6]uint32
}

func Icon(path string) string {
	const size = 64
	p, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return ""
	}
	var icon uintptr
	if n, _, _ := extractIcons.Call(uintptr(unsafe.Pointer(p)), 0, size, size, uintptr(unsafe.Pointer(&icon)), 0, 1, 0); n == 0 || n == 0xffffffff || icon == 0 {
		return ""
	}
	defer destroyIcon.Call(icon)
	dc, _, _ := createDC.Call(0)
	if dc == 0 {
		return ""
	}
	defer deleteDC.Call(dc)
	head := bitmapHeader{size: 40, width: size, height: -size, planes: 1, bits: 32}
	var bits unsafe.Pointer
	bmp, _, _ := createDIB.Call(dc, uintptr(unsafe.Pointer(&head)), 0, uintptr(unsafe.Pointer(&bits)), 0, 0)
	if bmp == 0 {
		return ""
	}
	defer deleteObject.Call(bmp)
	old, _, _ := selectObject.Call(dc, bmp)
	drawIcon.Call(dc, 0, 0, icon, size, size, 0, 0, 3)
	gdiFlush.Call()
	raw := bytes.Clone(unsafe.Slice((*byte)(bits), size*size*4))
	selectObject.Call(dc, old)
	img, seen := image.NewNRGBA(image.Rect(0, 0, size, size)), false
	for i := 3; i < len(raw); i += 4 {
		seen = seen || raw[i] != 0
	}
	for i := range size * size {
		b, g, r, a := raw[i*4], raw[i*4+1], raw[i*4+2], raw[i*4+3]
		if !seen {
			a = 255
		}
		c := color.NRGBAModel.Convert(color.RGBA{min(r, a), min(g, a), min(b, a), a}).(color.NRGBA)
		img.SetNRGBA(i%size, i/size, c)
	}
	var out bytes.Buffer
	if png.Encode(&out, img) != nil {
		return ""
	}
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(out.Bytes())
}
