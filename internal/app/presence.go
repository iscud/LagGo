package app

import (
	"regexp"
	"strconv"
	"time"

	"laggo/internal/discord"
)

const (
	discordApp = "1587060936345124970"
	appIcon    = "https://cdn.discordapp.com/app-icons/1587060936345124970/2b118b23319e8665c60714e0b3d05f83.png?size=256"
)

var discordID = regexp.MustCompile(`^\d{17,20}$`)

func (a *App) presence() {
	c := &discord.Client{}
	t := time.NewTicker(3 * time.Second)
	defer t.Stop()
	defer func() {
		_ = c.Set(a.shownID, nil)
		c.Close()
	}()
	var last discord.Activity
	var sent, retry time.Time
	shown := false
	for {
		select {
		case <-a.done:
			return
		case <-t.C:
		}
		a.mu.Lock()
		id, want := a.discordID(), a.activity()
		a.mu.Unlock()
		now := time.Now()
		if want == nil || id == "" {
			if shown {
				_ = c.Set(a.shownID, nil)
				c.Close()
				shown = false
			}
			a.discordState("")
			continue
		}
		if now.Before(retry) || shown && (*want == last || now.Sub(sent) < 15*time.Second) && id == a.shownID {
			continue
		}
		if err := c.Set(id, want); err != nil {
			shown, retry = false, now.Add(20*time.Second)
			state := "discord_closed"
			if err.Error() == "discord_id" {
				state = "discord_id"
			}
			a.discordState(state)
			continue
		}
		last, sent, shown, a.shownID = *want, now, true, id
		a.discordState("on")
	}
}

func (a *App) discordState(s string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.rpc = s
}

func (a *App) discordID() string {
	if discordApp != "" {
		return discordApp
	}
	return a.set.DiscordID
}

func (a *App) shownFrames() string {
	if a.live.FPS <= 0 {
		return ""
	}
	return " · " + strconv.Itoa(a.live.FPS) + " FPS"
}

func (a *App) activity() *discord.Activity {
	p, ar := a.live.Playing, a.set.Language == "ar" || a.set.Language == "system" && systemArabic()
	if !a.set.Discord || p == nil {
		return nil
	}
	cut := func(s string) string {
		name := []rune(s)
		return string(name[:min(len(name), 100)])
	}
	game := p.Name
	if p.Exe == "robloxplayerbeta.exe" {
		game = "Roblox"
	}
	d := discord.Activity{Name: cut(game) + " with LagGo", Since: p.Since, Image: appIcon, Text: cut(game)}
	if a.set.Map && p.Place != "" {
		d.Details = cut(p.Place)
	}
	if p.Image != "" && (p.Place == "" || a.set.Map) {
		d.Image, d.Small, d.Text = p.Image, appIcon, cut(p.Name)
	}
	if !a.set.Stats {
		return &d
	}
	steady := 100
	if p.Seconds > 0 {
		steady = 100 - p.LagSeconds*100/p.Seconds
	}
	ping := a.ping()
	switch {
	case ping < 0 && ar:
		d.State = "الاتصال متقطّع"
	case ping < 0:
		d.State = "Connection is dropping"
	case ar:
		d.State = strconv.Itoa(ping) + " ms" + a.shownFrames() + " · الثبات " + strconv.Itoa(steady) + "%"
	default:
		d.State = strconv.Itoa(ping) + " ms" + a.shownFrames() + " · " + strconv.Itoa(steady) + "% steady"
	}
	return &d
}
