package main

import (
	"strconv"
	"strings"
)

type piece struct {
	path   string
	colour uint32
}

var hats = map[string][]piece{
	"cap":     {{"M20 -92C60 -96 86 -86 88 -74C62 -78 40 -76 20 -74Z", 0xB8323A}, {"M-68 -74C-68 -142 32 -142 32 -74Z", 0xE5484D}, {"M-28 -124C-28 -134 -8 -134 -8 -124Z", 0xB8323A}},
	"party":   {{"M-58 -76L-14 -168L28 -76Z", 0x5AA9F0}, {"M-44 -106L-31 -133L16 -102L23 -87Z", 0xFFD36B}, {"M-30 -168C-30 -188 2 -188 2 -168C2 -148 -30 -148 -30 -168Z", 0xFF7A59}},
	"headset": {{"M-114 4C-114 -130 78 -130 78 4L62 4C62 -108 -98 -108 -98 4Z", 0x3F2438}, {"M-126 -20L-90 -20L-90 42L-126 42Z", 0x5FD0C5}, {"M54 -20L90 -20L90 42L54 42Z", 0x5FD0C5}},
	"beanie":  {{"M-36 -132C-36 -156 0 -156 0 -132C0 -110 -36 -110 -36 -132Z", 0xFFF6EA}, {"M-74 -72C-74 -146 38 -146 38 -72Z", 0x23A276}, {"M-82 -88L46 -88L46 -62L-82 -62Z", 0xFFF6EA}},
	"crown":   {{"M-68 -70L-78 -138L-46 -108L-18 -152L10 -108L42 -138L32 -70Z", 0xFFC04D}, {"M-30 -88L-18 -104L-6 -88L-18 -74Z", 0xE5484D}},
	"wizard":  {{"M-58 -76L4 -184L26 -76Z", 0x6F4FC4}, {"M-94 -72C-60 -94 26 -94 60 -72C26 -60 -60 -60 -94 -72Z", 0x4A3190}, {"M-20 -112L-10 -128L0 -112L-10 -96Z", 0xFFD36B}},
}

func outline(path string) uintptr {
	out := newShape()
	for i, r := range path {
		if strings.ContainsRune("MCLZ", r) {
			rest := path[i+1:]
			if n := strings.IndexAny(rest, "MCLZ"); n >= 0 {
				rest = rest[:n]
			}
			out.add(r, numbers(rest))
		}
	}
	return out.path
}

func numbers(s string) []float32 {
	list := []float32{}
	for _, f := range strings.Fields(s) {
		if v, err := strconv.ParseFloat(f, 32); err == nil {
			list = append(list, float32(v))
		}
	}
	return list
}
