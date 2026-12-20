//go:build bcm2835 || bcm2836 || bcm2837

// Command corewar-bcmfb runs the Core War demonstration on the framebuffer of
// a Raspberry Pi under TinyGo. The 320×240 UI is scaled by the largest whole
// factor that fits the display and centred. There are no buttons, so the demo
// stays in attract mode.
package main

import (
	"image/color"
	"time"

	"github.com/davecheney/corewar/mars"
	"github.com/davecheney/corewar/ui"
	"github.com/davecheney/corewar/warriors"
	"tinygo.org/x/drivers/bcmfb"
)

const frameInterval = time.Second / 60

type display struct {
	fb         *bcmfb.Device
	scale      int
	offX, offY int
	rgba       [ui.NumColors]color.RGBA
}

func (d *display) FillRect(x, y, w, h int, c ui.Color) {
	rgba := d.rgba[c]
	x0, y0 := d.offX+x*d.scale, d.offY+y*d.scale
	for py := y0; py < y0+h*d.scale; py++ {
		for px := x0; px < x0+w*d.scale; px++ {
			d.fb.SetPixel(int16(px), int16(py), rgba)
		}
	}
}

func main() {
	fb := bcmfb.New()
	if err := fb.Configure(bcmfb.Config{}); err != nil {
		println("corewar: framebuffer:", err.Error())
		return
	}
	w, h := fb.Size()
	scale := min(int(w)/ui.ScreenWidth, int(h)/ui.ScreenHeight)
	if scale < 1 {
		println("corewar: display too small")
		return
	}
	out := &display{
		fb:    fb,
		scale: scale,
		offX:  (int(w) - ui.ScreenWidth*scale) / 2,
		offY:  (int(h) - ui.ScreenHeight*scale) / 2,
	}
	for i, c := range ui.Palette {
		out.rgba[i] = color.RGBA{R: c.R, G: c.G, B: c.B, A: 0xff}
	}
	println("corewar:", w, "x", h, "scale", scale)

	// Clear the whole screen, including the border around the scaled UI.
	black := color.RGBA{A: 0xff}
	for y := int16(0); y < h; y++ {
		for x := int16(0); x < w; x++ {
			fb.SetPixel(x, y, black)
		}
	}
	out.FillRect(0, 0, ui.ScreenWidth, ui.ScreenHeight, ui.ColorBackground)

	cfg := mars.DefaultConfig()
	game := ui.NewGame(cfg, uint64(time.Now().UnixNano()))
	roster, err := warriors.NewRoster(warriors.FS, cfg)
	if err != nil {
		println("corewar:", err.Error())
		return
	}
	if roster.Len() < 2 {
		println("corewar: need at least 2 warriors")
		return
	}
	game.Warn = func(err error) { println("corewar: skipped:", err.Error()) }
	game.Start(roster)

	// The Pi targets use scheduler none, so pace frames with time.Sleep.
	next := time.Now()
	for {
		game.Update(0)
		game.Draw(out)
		fb.Display()
		next = next.Add(frameInterval)
		if d := time.Until(next); d > 0 {
			time.Sleep(d)
		} else {
			next = time.Now()
		}
	}
}
