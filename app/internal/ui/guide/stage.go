package guide

import (
	"github.com/egoist/mygo/ui"

	"tomoru/internal/core"
	"tomoru/internal/ui/kit"
)

func (g *Guide) stage(c *ui.Context) {
	kit.NightSky(c, kit.RadiusTile, true).Grow(1).Children(func() {
		fade := ui.ElementTransition{Animation: &kit.Spring, Enter: &ui.Motion{Scale: .97}}
		key := g.Step
		if key == stepTranslation {
			key = stepRecognition
		}
		ui.Column(c.Key(key)).Absolute().Left(0).Right(0).Top(0).Bottom(0).Transition(fade).Children(func() {
			switch g.Step {
			case stepWelcome:
				g.welcomeStage(c)
			case stepPermission:
				g.permissionStage(c)
			case stepExtension:
				g.extensionStage(c)
			case stepRecognition:
				g.enginesStage(c, core.ASR)
			case stepTranslation:
				g.enginesStage(c, core.MT)
			case stepTry:
				g.tryStage(c)
			case stepPicture:
				g.pictureStage(c)
			case stepShortcuts:
				g.shortcutsStage(c)
			case stepSelection:
				g.selectionStage(c)
			case stepReady:
				g.readyStage(c)
			}
		})
	})
}

func glass(c *ui.Context, e ui.Element) ui.Element {
	p := kit.Colors(c)
	return e.Background(p.Glass).Border(1, p.GlassLine).Radius(kit.RadiusField)
}

func onStage(c *ui.Context, s string, size float32, alpha float32) ui.Element {
	return ui.Text(c, s).FontSize(size).TextColor(kit.Colors(c).Starlight.Alpha(alpha))
}

func tint(c *ui.Context, d float32, icon func()) ui.Element {
	return ui.Box(c).Size(d, d).Radius(kit.RadiusInner).Background(kit.Colors(c).Lantern.Alpha(.16)).Center().Shrink(0).Children(icon)
}
