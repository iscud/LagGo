package main

import (
	goruntime "runtime"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	user32         = windows.NewLazySystemDLL("user32.dll")
	registerHotKey = user32.NewProc("RegisterHotKey")
	getMessage     = user32.NewProc("GetMessageW")
	postThread     = user32.NewProc("PostThreadMessageW")
	messageBeep    = user32.NewProc("MessageBeep")
	playSound      = windows.NewLazySystemDLL("winmm.dll").NewProc("PlaySoundW")
)

const (
	modControl  = 0x2
	modShift    = 0x4
	modNoRepeat = 0x4000
	keyF9       = 0x78
	wmQuit      = 0x12
	wmHotkey    = 0x312
)

type message struct {
	window  uintptr
	id      uint32
	w, l    uintptr
	time    uint32
	x, y    int32
	private uint32
}

func (d *desktop) Hotkey(on bool, press, toggle func()) bool {
	d.keys.Lock()
	defer d.keys.Unlock()
	if d.thread != 0 {
		postThread.Call(uintptr(d.thread), wmQuit, 0, 0)
		<-d.released
		d.thread = 0
	}
	if !on {
		return true
	}
	ready, released := make(chan uint32), make(chan struct{})
	go func() {
		goruntime.LockOSThread()
		defer goruntime.UnlockOSThread()
		defer close(released)
		if r, _, _ := registerHotKey.Call(0, 1, modControl|modShift|modNoRepeat, keyF9); r == 0 {
			ready <- 0
			return
		}
		defer user32.NewProc("UnregisterHotKey").Call(0, 1)
		if r, _, _ := registerHotKey.Call(0, 2, modControl|modShift|modNoRepeat, keyF9+1); r != 0 {
			defer user32.NewProc("UnregisterHotKey").Call(0, 2)
		}
		ready <- windows.GetCurrentThreadId()
		var m message
		for {
			r, _, _ := getMessage.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
			if int32(r) <= 0 {
				return
			}
			if m.id == wmHotkey && m.w == 2 {
				go toggle()
			} else if m.id == wmHotkey {
				messageBeep.Call(0x40)
				go press()
			}
		}
	}()
	d.thread, d.released = <-ready, released
	return d.thread != 0
}
