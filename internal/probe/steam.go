package probe

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
)

var (
	steamLibrary = regexp.MustCompile(`(?i)^(.+\\steamapps)\\common\\([^\\]+)\\`)
	steamDir     = regexp.MustCompile(`"installdir"\s+"([^"]+)"`)
	steamID      = regexp.MustCompile(`^appmanifest_(\d{1,10})\.acf$`)
	steamKnown   sync.Map
)

func SteamImage(path string) string {
	m := steamLibrary.FindStringSubmatch(path)
	if m == nil {
		return ""
	}
	key := strings.ToLower(m[1] + `\` + m[2])
	if v, ok := steamKnown.Load(key); ok {
		return v.(string)
	}
	image := ""
	list, _ := os.ReadDir(m[1])
	for _, e := range list {
		id := steamID.FindStringSubmatch(e.Name())
		if id == nil {
			continue
		}
		if i, err := e.Info(); err != nil || i.Size() > 1<<20 {
			continue
		}
		data, err := os.ReadFile(filepath.Join(m[1], e.Name()))
		if err != nil {
			continue
		}
		if d := steamDir.FindSubmatch(data); d != nil && strings.EqualFold(string(d[1]), m[2]) {
			image = "https://cdn.cloudflare.steamstatic.com/steam/apps/" + id[1] + "/header.jpg"
			break
		}
	}
	steamKnown.Store(key, image)
	return image
}
