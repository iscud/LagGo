package main

import (
	"math"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"

	"laggo/internal/app"
)

var (
	shlwapi      = windows.NewLazySystemDLL("shlwapi.dll")
	memoryStream = shlwapi.NewProc("SHCreateMemStream")
	fromStream   = gdiplus.NewProc("GdipCreateBitmapFromStream")
	imageWide    = gdiplus.NewProc("GdipGetImageWidth")
	imageTall    = gdiplus.NewProc("GdipGetImageHeight")
	drawImage    = gdiplus.NewProc("GdipDrawImageRectRectI")
	quality      = gdiplus.NewProc("GdipSetInterpolationMode")
	pixelOffset  = gdiplus.NewProc("GdipSetPixelOffsetMode")
	newTexture   = gdiplus.NewProc("GdipCreateTexture")
	moveTexture  = gdiplus.NewProc("GdipTranslateTextureTransform")
	moveWorld    = gdiplus.NewProc("GdipTranslateWorldTransform")
	scaleWorld   = gdiplus.NewProc("GdipScaleWorldTransform")
	resetWorld   = gdiplus.NewProc("GdipResetWorldTransform")
	addBezier    = gdiplus.NewProc("GdipAddPathBezier")
	drawCurve    = gdiplus.NewProc("GdipDrawCurve")
	roundEnds    = gdiplus.NewProc("GdipSetPenLineCap197819")
	trimming     = gdiplus.NewProc("GdipSetStringFormatTrimming")
)

const (
	cardWide  = 356
	cardTall  = 106
	cardSpace = 18
)

func toastSize(s float32) (int32, int32) {
	return int32((cardWide + cardSpace*2) * s), int32((cardTall + cardSpace*2) * s)
}

func decode(data []byte) uintptr {
	if len(data) < 32 || len(data) > 4<<20 {
		return 0
	}
	stream, _, _ := memoryStream.Call(uintptr(unsafe.Pointer(&data[0])), uintptr(len(data)))
	if stream == 0 {
		return 0
	}
	var source, small uintptr
	fromStream.Call(stream, uintptr(unsafe.Pointer(&source)))
	if source != 0 {
		small = shrink(source, 256)
		freeImage.Call(source)
	}
	table := *(**[3]uintptr)(*(*unsafe.Pointer)(unsafe.Pointer(&stream)))
	callRelease(table[2], stream)
	return small
}

func shrink(source uintptr, side int32) uintptr {
	var w, h uint32
	imageWide.Call(source, uintptr(unsafe.Pointer(&w)))
	imageTall.Call(source, uintptr(unsafe.Pointer(&h)))
	if w == 0 || h == 0 || w > 8192 || h > 8192 {
		return 0
	}
	var out, g uintptr
	bitmapFrom.Call(uintptr(side), uintptr(side), 0, 0xE200B, 0, uintptr(unsafe.Pointer(&out)))
	if out == 0 {
		return 0
	}
	graphicsOf.Call(out, uintptr(unsafe.Pointer(&g)))
	quality.Call(g, 7)
	pixelOffset.Call(g, 2)
	cut := min(w, h)
	drawImage.Call(g, source, 0, 0, uintptr(side), uintptr(side), uintptr((w-cut)/2), uintptr((h-cut)/2), uintptr(cut), uintptr(cut), 2, 0, 0, 0)
	freeContext.Call(g)
	return out
}

var skins = map[string][2]uint32{
	"coral": {0xFF7A59, 0xB63F2C}, "mint": {0x4CC7A0, 0x1F7A62}, "violet": {0xA88BF0, 0x5F41AD}, "blue": {0x5AA9F0, 0x2460A5}, "gold": {0xFFC04D, 0xB06C12},
	"rose": {0xFF8FB3, 0xB83A6D}, "night": {0x5868A6, 0x232B52}, "lime": {0xA9CF4A, 0x5C7D18}, "snow": {0xE9EEF5, 0x8296B4},
}

func plain(s string) string {
	s = strings.Map(func(r rune) rune {
		if r >= 0x1F000 || r >= 0x2600 && r <= 0x27BF || r >= 0xFE00 && r <= 0xFE0F || r == 0x200D {
			return -1
		}
		return r
	}, s)
	return strings.Join(strings.Fields(s), " ")
}

func (c *canvas) toast(t app.Toast, picture uintptr, pixels unsafe.Pointer, s, slide, walked, age float32) {
	wide, tall := toastSize(s)
	var image, g uintptr
	bitmapFrom.Call(uintptr(wide), uintptr(tall), uintptr(wide*4), 0xE200B, uintptr(pixels), uintptr(unsafe.Pointer(&image)))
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
	quality.Call(g, 7)
	wipe.Call(g, 0)
	skin, ok := skins[t.Shell]
	if !ok {
		skin = skins["coral"]
	}
	move := slide * 70 * s
	if strings.HasSuffix(t.Corner, "left") {
		move = -move
	}
	card := box{cardSpace*s + move, cardSpace * s, cardWide * s, cardTall * s}
	for i := 7; i > 0; i-- {
		grow := float32(i) * 1.7 * s
		path := rounded(box{card.x - grow, card.y - grow + 3*s, card.w + grow*2, card.h + grow*2}, 20*s+grow)
		paint(alpha(0x12060F, 9), func(brush uintptr) { fillPath.Call(g, brush, path) })
		freePath.Call(path)
	}
	path := rounded(card, 20*s)
	paint(alpha(0x2A1024, 246), func(brush uintptr) { fillPath.Call(g, brush, path) })
	stroke(alpha(0xFFFFFF, 30), max(1, s), func(pen uintptr) { drawPath.Call(g, pen, path) })
	freePath.Call(path)

	side, pad := 56*s, 16*s
	frame := box{card.x + pad, card.y + 14*s, side, side}
	text := box{frame.x + side + 14*s, card.y + 11*s, card.w - side - pad*2 - 14*s, 0}
	if t.RTL {
		frame.x = card.x + card.w - pad - side
		text.x = card.x + pad
	}
	shape := rounded(frame, 14*s)
	if small := c.fitted(picture, int32(math.Round(float64(side)))); small != 0 {
		var texture uintptr
		newTexture.Call(small, 0, uintptr(unsafe.Pointer(&texture)))
		moveTexture.Call(texture, number(frame.x), number(frame.y), 0)
		fillPath.Call(g, texture, shape)
		freeBrush.Call(texture)
	} else {
		paint(alpha(0x4A1D3C, 255), func(brush uintptr) { fillPath.Call(g, brush, shape) })
		snail(g, skin, t.Hat, frame.x+side/2, frame.y+side*.56, .14*s, false, 0)
	}
	freePath.Call(shape)

	format := c.normal
	if t.RTL {
		format = c.right
	}
	line := func(value string, size, tall float32, style uintptr, colour uint32) {
		u, ok := letters(plain(value))
		if ok {
			var font uintptr
			newFont.Call(c.family, number(size*s), style, 2, uintptr(unsafe.Pointer(&font)))
			area := box{text.x, text.y, text.w, tall * s}
			paint(alpha(colour, 255), func(brush uintptr) {
				drawString.Call(g, uintptr(unsafe.Pointer(&u[0])), uintptr(len(u)-1), font, uintptr(unsafe.Pointer(&area)), format, brush)
			})
			freeFont.Call(font)
		}
		text.y += tall * s
	}
	line(t.Head, 12.5, 18, 1, 0xFFB35C)
	line(t.Title, 17, 25, 1, 0xFFFFFF)
	line(t.Text, 13, 19, 0, 0xD9C3D1)

	ground := card.y + card.h - 10*s
	from, to := card.x+20*s, card.x+card.w-20*s
	if t.RTL {
		from, to = to, from
	}
	spotX := from + (to-from)*walked
	track := func(a, b float32, colour uintptr) {
		points := []spot{{a, ground}, {b, ground}}
		stroke(colour, 3*s, func(pen uintptr) {
			roundEnds.Call(pen, 2, 2, 0)
			drawLines.Call(g, pen, uintptr(unsafe.Pointer(&points[0])), 2)
		})
	}
	track(from, to, alpha(0xFFFFFF, 26))
	if walked > .01 {
		track(from, spotX, alpha(skin[0], 255))
	}
	snail(g, skin, t.Hat, spotX, ground-9.6*s, .092*s, t.RTL, age)
}

func (c *canvas) fitted(picture uintptr, side int32) uintptr {
	if picture == 0 {
		return 0
	}
	if c.fit != 0 && c.fitOf == picture && c.fitSide == side {
		return c.fit
	}
	if c.fit != 0 {
		freeImage.Call(c.fit)
	}
	c.fit, c.fitOf, c.fitSide = shrink(picture, side), picture, side
	return c.fit
}

type shape struct {
	path uintptr
	x, y float32
}

func newShape() *shape {
	s := &shape{}
	newPath.Call(0, uintptr(unsafe.Pointer(&s.path)))
	return s
}

func (s *shape) add(kind rune, n []float32) {
	curve := func(a, b, c, d, e, f float32) {
		addBezier.Call(s.path, number(s.x), number(s.y), number(a), number(b), number(c), number(d), number(e), number(f))
		s.x, s.y = e, f
	}
	switch {
	case kind == 'M' && len(n) == 2:
		s.x, s.y = n[0], n[1]
	case kind == 'L' && len(n) == 2:
		curve(s.x, s.y, n[0], n[1], n[0], n[1])
	case kind == 'C' && len(n) == 6:
		curve(n[0], n[1], n[2], n[3], n[4], n[5])
	case kind == 'Z':
		closePath.Call(s.path)
	}
}

func snail(g uintptr, skin [2]uint32, hat string, x, y, size float32, mirrored bool, age float32) {
	stretch := 1 + float32(math.Sin(float64(age)*7))*.05
	across := size * stretch
	if mirrored {
		across = -across
	}
	moveWorld.Call(g, number(x), number(y), 0)
	scaleWorld.Call(g, number(across), number(size*(2-stretch)), 0)
	defer resetWorld.Call(g)
	const skinTone, dark = 0xFFD9B0, 0x4A1A35
	stalk := func(a, b spot) {
		points := []spot{a, b}
		stroke(alpha(skinTone, 255), 13, func(pen uintptr) {
			roundEnds.Call(pen, 2, 2, 0)
			drawLines.Call(g, pen, uintptr(unsafe.Pointer(&points[0])), 2)
		})
	}
	disc := func(cx, cy, r float32, colour uint32) {
		paint(alpha(colour, 255), func(brush uintptr) {
			fillEllipse.Call(g, brush, number(cx-r), number(cy-r), number(r*2), number(r*2))
		})
	}
	stalk(spot{98, -14}, spot{88, -62})
	stalk(spot{124, -14}, spot{138, -60})
	disc(87, -70, 17, 0xFFFFFF)
	disc(139, -68, 17, 0xFFFFFF)
	disc(91, -68, 8, dark)
	disc(143, -66, 8, dark)
	var body uintptr
	newPath.Call(0, uintptr(unsafe.Pointer(&body)))
	for _, b := range [][8]float32{{-150, 104, -120, 104, -108, 74, -70, 74}, {66, 74, 84, 74, 80, 40, 82, 8}, {82, 8, 84, -30, 142, -32, 144, 6}, {144, 6, 146, 62, 128, 104, 88, 104}} {
		addBezier.Call(body, number(b[0]), number(b[1]), number(b[2]), number(b[3]), number(b[4]), number(b[5]), number(b[6]), number(b[7]))
	}
	closePath.Call(body)
	paint(alpha(skinTone, 255), func(brush uintptr) { fillPath.Call(g, brush, body) })
	freePath.Call(body)
	disc(-18, 2, 88, skin[0])
	turn := make([]spot, 0, 40)
	for i := range 40 {
		k := float64(i) / 39
		a, r := k*4.4*math.Pi, 6+k*50
		turn = append(turn, spot{-18 + float32(math.Cos(a)*r), 2 + float32(math.Sin(a)*r)})
	}
	stroke(alpha(skin[1], 255), 13, func(pen uintptr) {
		roundEnds.Call(pen, 2, 2, 0)
		drawCurve.Call(g, pen, uintptr(unsafe.Pointer(&turn[0])), uintptr(len(turn)))
	})
	for _, x := range hats[hat] {
		path := outline(x.path)
		paint(alpha(x.colour, 255), func(brush uintptr) { fillPath.Call(g, brush, path) })
		freePath.Call(path)
	}
}
