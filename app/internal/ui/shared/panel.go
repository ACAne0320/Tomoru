package shared

import (
	"github.com/egoist/mygo/ui"

	"tomoru/internal/ui/kit"
)

var PanelsSquare = linux

func PanelPaper(c *ui.Context) ui.Element {
	p := kit.Colors(c)
	if !PanelsSquare {
		c.Root().Background(p.Paper)
		return ui.Column(c).Fill()
	}
	c.Root().Background(ui.Transparent)
	return ui.Column(c).Fill().Radius(kit.RadiusCard).Background(p.Paper).Clip()
}
