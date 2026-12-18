package kit

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/shader"
)

var (
	skyShader = shader.MustCompile(`package main

var Time float
var Light float
var Breath float
var Pace float
var Drift float
var PX float
var PY float
var PS float
var Top vec4
var Bottom vec4
var Glow vec4
var Haze vec4

func light(uv vec2, at vec2, aspect float, spread float) float {
	d := (uv - at) * vec2(aspect, 1)
	return exp(-dot(d, d) * spread)
}

func Fragment(dst vec4, pos vec2) vec4 {
	size := rectSize()
	uv := pos / size
	aspect := size.x / size.y
	col := mix(Top.rgb, Bottom.rgb, uv.y)
	lantern := vec2(0.5+0.06*Drift*sin(Time*0.31)+(PX-0.5)*0.3*PS, 0.98)
	g := (0.42 + Breath*sin(Time*Pace)) * light(uv, lantern, aspect, 4.5-Breath*sin(Time*Pace)*6.0)
	violet := vec2(0.28+0.18*Drift*sin(Time*0.17), 0.16+0.07*Drift*cos(Time*0.23))
	h := 0.32 * light(uv, violet, aspect, 6.0)
	f := PS * light(uv, vec2(PX, PY), aspect, 9.0)
	v := uv - 0.5
	added := (col + Glow.rgb*(g+0.35*f) + Haze.rgb*h) * (1.0 - 0.55*dot(v, v))
	mixed := mix(mix(mix(col, Glow.rgb, g*0.6), Haze.rgb, h*0.8), Glow.rgb, f*0.4)
	return vec4(mix(added, mixed, Light), 1)
}
`)
	nightStart = time.Now()
	nightHaze  = ui.RGB(82, 56, 178)
)

const SlowFrame = time.Second / 30

type skyMotion struct {
	breath, pace, drift float32
	frame               time.Duration
	follow              bool
}

var (
	stageMotion = skyMotion{.08, .9, 1, SlowFrame, false}
	breathing   = skyMotion{.14, 1.3, 2.2, time.Second / 20, true}
)

func NightSky(c *ui.Context, radius float32, moving bool) ui.Element {
	p := Colors(c)
	return sky(c, radius, moving, stageMotion, 0, p.SkyTop, p.SkyBottom, p.Lantern, nightHaze)
}

func Sky(c *ui.Context, radius float32) ui.Element {
	t, _ := themeSteps(c)
	day := 1 - t
	mix := func(light, night ui.Color) ui.Color { return light.Mix(night, t) }
	return sky(c, radius, true, breathing, day,
		mix(Light.Band, Dark.SkyTop),
		mix(Light.LanternTint.Mix(Light.Lantern, .22), Dark.SkyBottom),
		Light.Lantern, mix(Light.Card, nightHaze))
}

func sky(c *ui.Context, radius float32, moving bool, m skyMotion, day float32, top, bottom, glow, haze ui.Color) ui.Element {
	moving = moving && !c.Preferences().ReduceMotion
	box := ui.Box(c)
	px, py, ps := pointerLight(box, m.follow && moving)
	return Colors(c).CardShadow.Cast(box).Radius(radius).Clip().Gradient(top, bottom, 180).
		Draw(func(p *ui.Painter, r ui.Rect) {
			if !p.Accelerated() {
				return
			}
			t := float32(0)
			if moving {
				t = float32(p.Now().Sub(nightStart).Seconds())
				p.After(m.frame)
			}
			skyShader.Draw(p, r, shader.Options{Radius: radius, Uniforms: map[string]any{
				"Time": t, "Light": day, "Breath": m.breath, "Pace": m.pace, "Drift": m.drift, "PX": px, "PY": py, "PS": ps, "Top": top, "Bottom": bottom, "Glow": glow, "Haze": haze,
			}})
		})
}

var pointerFollow = ui.Animation{Spring: ui.SpringOptions{Duration: 900 * time.Millisecond}}

func pointerLight(box ui.Element, follow bool) (x, y, strength float32) {
	if !follow {
		return 0, 0, 0
	}
	at := ui.Local(box, "pointer", func() [2]float32 { return [2]float32{.5, .9} })
	px, py, over := box.PointerPosition()
	if r := box.LayoutBounds(); over && r.W > 0 && r.H > 0 {
		*at = [2]float32{px / r.W, py / r.H}
	}
	return box.AnimateTo("px", at[0], pointerFollow), box.AnimateTo("py", at[1], pointerFollow), box.AnimateTo("ps", b2f(over), Spring)
}
