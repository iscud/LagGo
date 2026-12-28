package main

import (
	"math"
	goruntime "runtime"
	"strings"
	"sync"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"

	"laggo/internal/app"
)

const (
	enterTime = 460 * time.Millisecond
	leaveTime = 320 * time.Millisecond
	toastTick = 9
)

var toastClassName = windows.StringToUTF16Ptr("LagGoToast")

type toaster struct {
	mu      sync.Mutex
	window  uintptr
	next    *app.Toast
	now     app.Toast
	pen     *canvas
	picture uintptr
	scale   float32
	at      point
	began   time.Time
	last    time.Time
	ended   chan struct{}
}

var toasts toaster

func (o *toaster) start() {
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
		c := windowClass{proc: windows.NewCallback(toastProc), name: toastClassName}
		c.size = uint32(unsafe.Sizeof(c))
		registerClass.Call(uintptr(unsafe.Pointer(&c)))
		w, _, _ := createWindow.Call(0x80000|0x20|0x8|0x80|0x8000000, uintptr(unsafe.Pointer(toastClassName)), 0, 0x80000000, 0, 0, 10, 10, 0, 0, 0, 0)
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
				break
			}
			dispatchMessage.Call(uintptr(unsafe.Pointer(&m)))
		}
		o.forget()
	}()
	<-ready
}

func (o *toaster) stop() {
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

func (o *toaster) show(t app.Toast) {
	o.mu.Lock()
	defer o.mu.Unlock()
	if o.window != 0 {
		o.next = &t
		postMessage.Call(o.window, badgeChanged, 0, 0)
	}
}

func toastProc(w, msg, wp, lp uintptr) uintptr {
	switch msg {
	case badgeChanged:
		toasts.open(w)
		return 0
	case badgeClose:
		destroyWindow.Call(w)
		return 0
	case 0x2:
		postQuit.Call(0)
		return 0
	case 0x113:
		toasts.frame(w)
		return 0
	case 0x84:
		return ^uintptr(0)
	}
	r, _, _ := defWindow.Call(w, msg, wp, lp)
	return r
}

func (o *toaster) forget() {
	if o.picture != 0 {
		freeImage.Call(o.picture)
		o.picture = 0
	}
}

func (o *toaster) open(w uintptr) {
	o.mu.Lock()
	next := o.next
	o.next = nil
	o.mu.Unlock()
	if next == nil {
		return
	}
	o.forget()
	o.now = *next
	o.picture = decode(o.now.Picture)
	target := uintptr(o.now.Window)
	if target == 0 {
		target = uintptr(windows.GetForegroundWindow())
	}
	o.scale = scaleOf(target)
	area := screenOf(target)
	if o.now.Window != 0 {
		if inside, ok := clientOf(target); ok && inside.right-inside.left > 700 && inside.bottom-inside.top > 400 {
			area = inside
		}
	}
	wide, tall := toastSize(o.scale)
	o.at = point{area.right - wide, area.top + int32(float32(o.now.Bar)*o.scale)}
	if strings.HasSuffix(o.now.Corner, "left") {
		o.at.x = area.left
	}
	if strings.HasPrefix(o.now.Corner, "bottom") {
		o.at.y = area.bottom - tall
	}
	o.began, o.last = time.Now(), time.Time{}
	o.frame(w)
	setTimer.Call(w, toastTick, 15, 0)
}

func (o *toaster) frame(w uintptr) {
	age, stay := time.Since(o.began), time.Duration(max(2, o.now.Seconds))*time.Second
	if age > enterTime+stay+leaveTime {
		killTimer.Call(w, toastTick)
		showWindow.Call(w, 0)
		o.forget()
		return
	}
	resting := age > enterTime && age < enterTime+stay
	if resting && time.Since(o.last) < 40*time.Millisecond {
		return
	}
	o.last = time.Now()
	slide, fade := float32(0), float32(1)
	if age < enterTime {
		k := float64(age) / float64(enterTime)
		slide = float32(1 - (1 + 2.1*math.Pow(k-1, 3) + 1.1*math.Pow(k-1, 2)))
		fade = float32(min(1, k*2.4))
	} else if !resting {
		k := float32(age-enterTime-stay) / float32(leaveTime)
		slide, fade = k*k, 1-k
	}
	walked := min(1, max(0, float32(age-enterTime/2)/float32(stay+enterTime/2)))
	wide, tall := toastSize(o.scale)
	present(w, o.at, wide, tall, fade, func(pixels unsafe.Pointer) {
		o.pen.toast(o.now, o.picture, pixels, o.scale, slide, walked, float32(age.Seconds()))
	})
}

func (d *desktop) Toast(t app.Toast) { toasts.show(t) }
