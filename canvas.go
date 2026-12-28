package main

import (
	"errors"
	"math"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"

	"laggo/internal/app"
)

var (
	gdiplus     = windows.NewLazySystemDLL("gdiplus.dll")
	gdipStart   = gdiplus.NewProc("GdiplusStartup")
	gdipStop    = gdiplus.NewProc("GdiplusShutdown")
	bitmapFrom  = gdiplus.NewProc("GdipCreateBitmapFromScan0")
	freeImage   = gdiplus.NewProc("GdipDisposeImage")
	graphicsOf  = gdiplus.NewProc("GdipGetImageGraphicsContext")
	freeContext = gdiplus.NewProc("GdipDeleteGraphics")
	smoothing   = gdiplus.NewProc("GdipSetSmoothingMode")
	textHint    = gdiplus.NewProc("GdipSetTextRenderingHint")
	wipe        = gdiplus.NewProc("GdipGraphicsClear")
	solid       = gdiplus.NewProc("GdipCreateSolidFill")
	freeBrush   = gdiplus.NewProc("GdipDeleteBrush")
	newPen      = gdiplus.NewProc("GdipCreatePen1")
	freePen     = gdiplus.NewProc("GdipDeletePen")
	penJoin     = gdiplus.NewProc("GdipSetPenLineJoin")
	newPath     = gdiplus.NewProc("GdipCreatePath")
	freePath    = gdiplus.NewProc("GdipDeletePath")
	addArc      = gdiplus.NewProc("GdipAddPathArc")
	closePath   = gdiplus.NewProc("GdipClosePathFigure")
	addString   = gdiplus.NewProc("GdipAddPathString")
	fillPath    = gdiplus.NewProc("GdipFillPath")
	drawPath    = gdiplus.NewProc("GdipDrawPath")
	drawLines   = gdiplus.NewProc("GdipDrawLines")
	fillEllipse = gdiplus.NewProc("GdipFillEllipse")
	drawString  = gdiplus.NewProc("GdipDrawString")
	measureText = gdiplus.NewProc("GdipMeasureString")
	newFamily   = gdiplus.NewProc("GdipCreateFontFamilyFromName")
	freeFamily  = gdiplus.NewProc("GdipDeleteFontFamily")
	newFont     = gdiplus.NewProc("GdipCreateFont")
	freeFont    = gdiplus.NewProc("GdipDeleteFont")
	typographic = gdiplus.NewProc("GdipStringFormatGetGenericTypographic")
	cloneFormat = gdiplus.NewProc("GdipCloneStringFormat")
	formatFlags = gdiplus.NewProc("GdipSetStringFormatFlags")
	freeFormat  = gdiplus.NewProc("GdipDeleteStringFormat")
)

type box struct{ x, y, w, h float32 }

type spot struct{ x, y float32 }

type canvas struct {
	token         uintptr
	family        uintptr
	normal, right uintptr
	image, ink    uintptr
	size          float32
	big, small    uintptr
	fit, fitOf    uintptr
	fitSide       int32
}

type cell struct {
	label, value box
}

type plan struct {
	wide, tall   int32
	unit, radius float32
	dot          box
	cause        box
	cells        []cell
	graph        box
}

func number(f float32) uintptr { return uintptr(math.Float32bits(f)) }

func newCanvas() (*canvas, error) {
	c := &canvas{}
	input := struct {
		version uint32
		debug   uintptr
		a, b    int32
	}{version: 1}
	if r, _, _ := gdipStart.Call(uintptr(unsafe.Pointer(&c.token)), uintptr(unsafe.Pointer(&input)), 0); r != 0 {
		return nil, errors.New("gdiplus")
	}
	newFamily.Call(uintptr(unsafe.Pointer(windows.StringToUTF16Ptr("Segoe UI"))), 0, uintptr(unsafe.Pointer(&c.family)))
	var base uintptr
	typographic.Call(uintptr(unsafe.Pointer(&base)))
	cloneFormat.Call(base, uintptr(unsafe.Pointer(&c.normal)))
	cloneFormat.Call(base, uintptr(unsafe.Pointer(&c.right)))
	formatFlags.Call(c.normal, 0x1000|0x4000|0x800)
	formatFlags.Call(c.right, 0x1000|0x4000|0x800|0x1)
	trimming.Call(c.normal, 3)
	trimming.Call(c.right, 3)
	bitmapFrom.Call(1, 1, 0, 0xE200B, 0, uintptr(unsafe.Pointer(&c.image)))
	graphicsOf.Call(c.image, uintptr(unsafe.Pointer(&c.ink)))
	textHint.Call(c.ink, 4)
	return c, nil
}

func (c *canvas) close() {
	c.fonts(0)
	if c.fit != 0 {
		freeImage.Call(c.fit)
	}
	freeContext.Call(c.ink)
	freeImage.Call(c.image)
	freeFormat.Call(c.normal)
	freeFormat.Call(c.right)
	freeFamily.Call(c.family)
	gdipStop.Call(c.token)
}

func (c *canvas) fonts(size float32) {
	if size == c.size {
		return
	}
	for _, f := range []*uintptr{&c.big, &c.small} {
		if *f != 0 {
			freeFont.Call(*f)
			*f = 0
		}
	}
	c.size = size
	if size > 0 {
		newFont.Call(c.family, number(size), 1, 2, uintptr(unsafe.Pointer(&c.big)))
		newFont.Call(c.family, number(size*.68), 1, 2, uintptr(unsafe.Pointer(&c.small)))
	}
}

func letters(s string) ([]uint16, bool) {
	u, err := windows.UTF16FromString(strings.ReplaceAll(s, "\x00", ""))
	return u, err == nil && len(u) > 1
}

func (c *canvas) width(s string, font uintptr) float32 {
	u, ok := letters(s)
	if !ok {
		return 0
	}
	var out box
	limit := box{0, 0, 2000, 200}
	measureText.Call(c.ink, uintptr(unsafe.Pointer(&u[0])), uintptr(len(u)-1), font, uintptr(unsafe.Pointer(&limit)), c.normal, uintptr(unsafe.Pointer(&out)), 0, 0)
	return float32(math.Ceil(float64(out.w)))
}

func (c *canvas) arrange(b app.Badge, scale float32) plan {
	unit := map[string]float32{"small": 13, "medium": 16, "large": 22}[b.Size] * scale
	if unit == 0 {
		unit = 16 * scale
	}
	c.fonts(unit)
	p := plan{unit: unit, radius: unit * .7}
	pad, gap, line := unit*.7, unit*.95, unit*1.36
	space := unit * .34
	x, y, wide := pad+unit*.95, pad*.62, float32(0)
	p.dot = box{pad, y + (line-unit*.52)/2, unit * .52, unit * .52}
	for i, item := range b.Items {
		if i > 0 && !b.Column {
			x += gap
		}
		label, value := float32(0), c.width(item.Value, c.big)
		if item.Label != "" {
			label = c.width(item.Label, c.small) + space
		}
		if b.Column {
			if i > 0 {
				y += line * 1.04
			}
			value += unit * .2
		}
		p.cells = append(p.cells, cell{box{x, y + unit*.22, label, line}, box{x + label, y, value + 1, line}})
		if b.Column {
			wide = max(wide, x+label+value)
		} else {
			x += label + value
			wide = max(wide, x)
		}
	}
	if b.Column && len(p.cells) > 0 {
		left := p.cells[0].label.x
		most := float32(0)
		for _, k := range p.cells {
			most = max(most, k.label.w)
		}
		wide = 0
		for i := range p.cells {
			p.cells[i].value.x = left + most
			wide = max(wide, left+most+p.cells[i].value.w)
		}
	}
	if b.Cause != "" {
		w := c.width(b.Cause, c.big) + unit*.3
		if b.Column || len(b.Items) == 0 {
			y += line * 1.04
			p.cause = box{pad, y, w, line}
		} else {
			p.cause = box{wide + gap, y, w, line}
		}
		wide = max(wide, p.cause.x+w)
	}
	y += line
	if len(b.Graph) > 1 {
		wide = max(wide, pad+unit*8)
		p.graph = box{pad, y + unit*.25, wide - pad, unit * 1.5}
		y += unit * 1.9
	}
	p.wide, p.tall = int32(wide+pad)+2, int32(y+pad*.62)+2
	return p
}

type ink struct{ ground, edge, text, soft uint32 }

var looks = map[string]ink{
	"card":  {0x2A1024, 0xFFFFFF, 0xFFFFFF, 0xD9C3D1},
	"light": {0xFFF8F1, 0x3F2438, 0x2C1826, 0x75606C},
	"text":  {0, 0, 0xFFFFFF, 0xE3DCE1},
}

func shade(level int, light bool) uint32 {
	if light {
		return [3]uint32{0x1B7F58, 0xA35A00, 0xC23B28}[level]
	}
	return [3]uint32{0x6FDCAA, 0xFFB35C, 0xFF7864}[level]
}

func alpha(colour uint32, a int) uintptr { return uintptr(uint32(a)<<24 | colour) }

func rounded(r box, radius float32) uintptr {
	var path uintptr
	newPath.Call(0, uintptr(unsafe.Pointer(&path)))
	d := min(radius*2, r.h, r.w)
	for i, at := range []spot{{r.x, r.y}, {r.x + r.w - d, r.y}, {r.x + r.w - d, r.y + r.h - d}, {r.x, r.y + r.h - d}} {
		addArc.Call(path, number(at.x), number(at.y), number(d), number(d), number(float32(180+i*90)), number(90))
	}
	closePath.Call(path)
	return path
}

func (c *canvas) draw(b app.Badge, p plan, pixels unsafe.Pointer) {
	var image, g uintptr
	bitmapFrom.Call(uintptr(p.wide), uintptr(p.tall), uintptr(p.wide*4), 0xE200B, uintptr(pixels), uintptr(unsafe.Pointer(&image)))
	if image == 0 {
		return
	}
	defer freeImage.Call(image)
	graphicsOf.Call(image, uintptr(unsafe.Pointer(&g)))
	if g == 0 {
		return
	}
	defer freeContext.Call(g)
	smoothing.Call(g, 4)
	textHint.Call(g, 4)
	wipe.Call(g, 0)
	look, ok := looks[b.Style]
	if !ok {
		look = looks["card"]
	}
	light, bare := b.Style == "light", b.Style == "text"
	if !bare {
		path := rounded(box{.5, .5, float32(p.wide) - 1.5, float32(p.tall) - 1.5}, p.radius)
		paint(alpha(look.ground, max(20, min(b.Opacity, 100))*255/100), func(brush uintptr) { fillPath.Call(g, brush, path) })
		stroke(alpha(look.edge, 34), 1, func(pen uintptr) { drawPath.Call(g, pen, path) })
		freePath.Call(path)
	}
	text := func(s string, font uintptr, size float32, r box, colour uint32, rtl bool) {
		u, ok := letters(s)
		if !ok {
			return
		}
		format := c.normal
		if rtl {
			format = c.right
		}
		area := r
		area.w += 4
		if bare {
			var path uintptr
			newPath.Call(0, uintptr(unsafe.Pointer(&path)))
			addString.Call(path, uintptr(unsafe.Pointer(&u[0])), uintptr(len(u)-1), c.family, 1, number(size), uintptr(unsafe.Pointer(&area)), format)
			stroke(alpha(0x140810, 215), max(2.4, size*.2), func(pen uintptr) { drawPath.Call(g, pen, path) })
			paint(alpha(colour, 255), func(brush uintptr) { fillPath.Call(g, brush, path) })
			freePath.Call(path)
			return
		}
		paint(alpha(colour, 255), func(brush uintptr) {
			drawString.Call(g, uintptr(unsafe.Pointer(&u[0])), uintptr(len(u)-1), font, uintptr(unsafe.Pointer(&area)), format, brush)
		})
	}
	paint(alpha(shade(b.Level, light), 255), func(brush uintptr) {
		fillEllipse.Call(g, brush, number(p.dot.x), number(p.dot.y), number(p.dot.w), number(p.dot.h))
	})
	for i, item := range b.Items {
		if i >= len(p.cells) {
			break
		}
		text(item.Label, c.small, p.unit*.68, p.cells[i].label, look.soft, false)
		colour := look.text
		if item.Level > 0 {
			colour = shade(item.Level, light)
		}
		text(item.Value, c.big, p.unit, p.cells[i].value, colour, false)
	}
	if b.Cause != "" {
		text(b.Cause, c.big, p.unit, p.cause, shade(b.Level, light), b.RTL)
	}
	if len(b.Graph) > 1 {
		c.graph(g, b, p, light)
	}
}

func (c *canvas) graph(g uintptr, b app.Badge, p plan, light bool) {
	top := 80
	for _, v := range b.Graph {
		top = max(top, v)
	}
	step := p.graph.w / 59
	start := p.graph.x + p.graph.w - step*float32(len(b.Graph)-1)
	run := []spot{}
	flush := func() {
		if len(run) > 1 {
			stroke(alpha(shade(b.Level, light), 255), max(1.5, p.unit*.12), func(pen uintptr) {
				penJoin.Call(pen, 2)
				drawLines.Call(g, pen, uintptr(unsafe.Pointer(&run[0])), uintptr(len(run)))
			})
		}
		run = run[:0]
	}
	for i, v := range b.Graph {
		if v < 0 {
			flush()
			continue
		}
		run = append(run, spot{start + step*float32(i), p.graph.y + p.graph.h*(1-float32(v)/float32(top))})
	}
	flush()
}

func paint(colour uintptr, use func(uintptr)) {
	var brush uintptr
	if r, _, _ := solid.Call(colour, uintptr(unsafe.Pointer(&brush))); r == 0 {
		use(brush)
		freeBrush.Call(brush)
	}
}

func stroke(colour uintptr, width float32, use func(uintptr)) {
	var pen uintptr
	if r, _, _ := newPen.Call(colour, number(width), 0, uintptr(unsafe.Pointer(&pen))); r == 0 {
		penJoin.Call(pen, 2)
		use(pen)
		freePen.Call(pen)
	}
}
