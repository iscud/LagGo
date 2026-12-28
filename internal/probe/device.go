package probe

import (
	"encoding/binary"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

type Card struct {
	Name   string `json:"name"`
	Driver string `json:"driver"`
	GB     int    `json:"gb"`
}

type Screen struct {
	Width  int  `json:"width"`
	Height int  `json:"height"`
	Hz     int  `json:"hz"`
	Main   bool `json:"main"`
}

type Device struct {
	Windows     string   `json:"windows"`
	Build       string   `json:"build"`
	CPU         string   `json:"cpu"`
	Cores       int      `json:"cores"`
	Threads     int      `json:"threads"`
	Cards       []Card   `json:"cards"`
	Memory      int      `json:"memory"`
	MemoryKind  string   `json:"memoryKind"`
	MemorySpeed int      `json:"memorySpeed"`
	Sticks      int      `json:"sticks"`
	Board       string   `json:"board"`
	Screens     []Screen `json:"screens"`
	Disk        int      `json:"disk"`
	DiskFree    int      `json:"diskFree"`
	Link        string   `json:"link"`
	Mbps        int      `json:"mbps"`
}

var (
	enumDisplayDevices   = user32.NewProc("EnumDisplayDevicesW")
	enumDisplaySettings  = user32.NewProc("EnumDisplaySettingsW")
	processorInformation = kernel32.NewProc("GetLogicalProcessorInformationEx")
	firmwareTable        = kernel32.NewProc("GetSystemFirmwareTable")
)

type displayDevice struct {
	size   uint32
	name   [32]uint16
	text   [128]uint16
	flags  uint32
	id     [128]uint16
	regKey [128]uint16
}

type displayMode struct {
	device        [32]uint16
	spec, driver  uint16
	size, extra   uint16
	fields        uint32
	x, y          int32
	turn, fixed   uint32
	short         [5]int16
	form          [32]uint16
	pixels        uint16
	bits          uint32
	width, height uint32
	flags, hz     uint32
	rest          [8]uint32
}

func readText(k registry.Key, name string) string {
	s, _, err := k.GetStringValue(name)
	if err != nil {
		return ""
	}
	return strings.Join(strings.Fields(s), " ")
}

func ReadDevice() Device {
	d := Device{Threads: runtime.NumCPU(), Cores: cores(), Cards: []Card{}, Screens: []Screen{}}
	d.Windows, d.Build = system()
	if k, err := registry.OpenKey(registry.LOCAL_MACHINE, `HARDWARE\DESCRIPTION\System\CentralProcessor\0`, registry.QUERY_VALUE); err == nil {
		d.CPU = readText(k, "ProcessorNameString")
		k.Close()
	}
	if k, err := registry.OpenKey(registry.LOCAL_MACHINE, `HARDWARE\DESCRIPTION\System\BIOS`, registry.QUERY_VALUE); err == nil {
		d.Board = strings.TrimSpace(readText(k, "BaseBoardManufacturer") + " " + readText(k, "BaseBoardProduct"))
		k.Close()
	}
	d.Cards, d.Screens = displays()
	d.Memory, d.MemoryKind, d.MemorySpeed, d.Sticks = memorySticks(firmware())
	if d.Memory == 0 {
		m := memoryStatus{}
		m.length = uint32(unsafe.Sizeof(m))
		if r, _, _ := globalMemoryStatusEx.Call(uintptr(unsafe.Pointer(&m))); r != 0 {
			d.Memory = int((m.total + 1<<29) >> 30)
		}
	}
	if dir, err := windows.GetSystemWindowsDirectory(); err == nil {
		p, _ := windows.UTF16PtrFromString(dir[:3])
		var free, total uint64
		if windows.GetDiskFreeSpaceEx(p, &free, &total, nil) == nil {
			d.Disk, d.DiskFree = int(total>>30), int(free>>30)
		}
	}
	return d
}

func system() (string, string) {
	k, err := registry.OpenKey(registry.LOCAL_MACHINE, `SOFTWARE\Microsoft\Windows NT\CurrentVersion`, registry.QUERY_VALUE)
	if err != nil {
		return "Windows", ""
	}
	defer k.Close()
	name, build := readText(k, "ProductName"), readText(k, "CurrentBuild")
	if n, _ := strconv.Atoi(build); n >= 22000 {
		name = strings.Replace(name, "Windows 10", "Windows 11", 1)
	}
	if v := readText(k, "DisplayVersion"); v != "" {
		name += " " + v
	}
	if patch, _, err := k.GetIntegerValue("UBR"); err == nil {
		build += "." + strconv.FormatUint(patch, 10)
	}
	return name, build
}

func cores() int {
	var size uint32
	processorInformation.Call(0, 0, uintptr(unsafe.Pointer(&size)))
	if size == 0 {
		return 0
	}
	buf := make([]byte, size)
	if r, _, _ := processorInformation.Call(0, uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&size))); r == 0 {
		return 0
	}
	n := 0
	for at := 0; at+8 <= int(size); n++ {
		step := int(binary.LittleEndian.Uint32(buf[at+4:]))
		if step == 0 {
			break
		}
		at += step
	}
	return n
}

func displays() ([]Card, []Screen) {
	cards, screens := []Card{}, []Screen{}
	for i := range uintptr(64) {
		v := displayDevice{}
		v.size = uint32(unsafe.Sizeof(v))
		if r, _, _ := enumDisplayDevices.Call(0, i, uintptr(unsafe.Pointer(&v)), 0); r == 0 {
			break
		}
		if v.flags&8 != 0 {
			continue
		}
		card := Card{Name: strings.Join(strings.Fields(windows.UTF16ToString(v.text[:])), " ")}
		path := windows.UTF16ToString(v.regKey[:])
		if at := strings.Index(strings.ToLower(path), `system\currentcontrolset\`); at >= 0 {
			if k, err := registry.OpenKey(registry.LOCAL_MACHINE, path[at:], registry.QUERY_VALUE); err == nil {
				card.Driver = driverName(card.Name, readText(k, "DriverVersion"))
				if n, _, err := k.GetIntegerValue("HardwareInformation.qwMemorySize"); err == nil {
					card.GB = int((n + 1<<29) >> 30)
				}
				k.Close()
			}
		}
		if card.Name != "" && !slices.Contains(cards, card) {
			cards = append(cards, card)
		}
		if v.flags&1 == 0 {
			continue
		}
		m := displayMode{}
		m.size = uint16(unsafe.Sizeof(m))
		if r, _, _ := enumDisplaySettings.Call(uintptr(unsafe.Pointer(&v.name[0])), uintptr(^uint32(0)), uintptr(unsafe.Pointer(&m))); r != 0 {
			screens = append(screens, Screen{int(m.width), int(m.height), int(m.hz), v.flags&4 != 0})
		}
	}
	return cards, screens
}

func driverName(card, version string) string {
	digits := strings.ReplaceAll(version, ".", "")
	if !strings.Contains(strings.ToUpper(card), "NVIDIA") || len(digits) < 5 {
		return version
	}
	digits = digits[len(digits)-5:]
	return digits[:3] + "." + digits[3:]
}

func firmware() []byte {
	const table = 'R'<<24 | 'S'<<16 | 'M'<<8 | 'B'
	size, _, _ := firmwareTable.Call(table, 0, 0, 0)
	if size < 8 {
		return nil
	}
	buf := make([]byte, size)
	if n, _, _ := firmwareTable.Call(table, 0, uintptr(unsafe.Pointer(&buf[0])), size); n < 8 || n > size {
		return nil
	}
	return buf[8:]
}

var memoryKinds = map[byte]string{24: "DDR3", 26: "DDR4", 27: "LPDDR", 28: "LPDDR2", 29: "LPDDR3", 30: "LPDDR4", 34: "DDR5", 35: "LPDDR5"}

func memorySticks(b []byte) (gb int, kind string, speed, sticks int) {
	mb := 0
	for len(b) >= 4 {
		id, size := b[0], int(b[1])
		if size < 4 || size > len(b) {
			break
		}
		if s := b[:size]; id == 17 && size > 0x16 {
			n := int(binary.LittleEndian.Uint16(s[0x0c:]))
			switch {
			case n == 0x7fff && size >= 0x20:
				n = int(binary.LittleEndian.Uint32(s[0x1c:]) & 0x7fffffff)
			case n == 0xffff:
				n = 0
			case n&0x8000 != 0:
				n = 0
			}
			if n > 0 {
				mb += n
				sticks++
				kind = memoryKinds[s[0x12]]
				rate := int(binary.LittleEndian.Uint16(s[0x15:]))
				if size >= 0x22 {
					if set := int(binary.LittleEndian.Uint16(s[0x20:])); set > 0 {
						rate = set
					}
				}
				if speed == 0 || rate < speed {
					speed = rate
				}
			}
		}
		b = b[size:]
		end := strings.Index(string(b), "\x00\x00")
		if end < 0 || id == 127 {
			break
		}
		b = b[end+2:]
	}
	return mb >> 10, kind, speed, sticks
}
