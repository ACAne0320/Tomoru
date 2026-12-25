package kit

import "github.com/egoist/mygo/ui"

const (
	tileWidth = 200
	tilesMax  = 3
)

func OptionTiles(c *ui.Context, rows []Option) int {
	clicked := -1
	TileGrid(c, len(rows), tileWidth, tilesMax, func(i int) {
		if optionTile(c.Key(rows[i].Key), rows[i]).Clicked() {
			clicked = i
		}
	})
	return clicked
}

func TileGrid(c *ui.Context, n int, width float32, most int, tile func(i int)) ui.Element {
	grid := ui.Grid(c)
	room, was := grid.LayoutBounds().W, ui.Local(grid, "room", func() float32 { return -1 })
	if room != *was {
		*was = room
		c.After(0)
	}
	cols := min(max(n, 2), most)
	if room > 0 {
		cols = min(max(int((room+Space(2))/(width+Space(2))), 1), cols)
	}
	return grid.Columns(cols).GapX(Space(2)).GapY(Space(2)).Children(func() {
		for i := range n {
			tile(i)
		}
	})
}

func optionTile(c *ui.Context, o Option) ui.Element {
	p := Colors(c)
	box := ui.Column(c).MinWidth(0).Padding(Space(3)).Gap(Space(2)).Radius(RadiusField)
	hovered := box.Hovered() && !o.On && !o.Off
	face := AnimateColor(c, box, "face", Fade, func(p *Palette) ui.Color {
		switch {
		case o.On:
			return p.Band
		case hovered:
			return p.Paper.Mix(p.Band, .5)
		}
		return p.Paper
	})
	var pick ui.Element
	box.Background(face).Children(func() {
		ui.Row(c).Grow(1).AlignItems(ui.Start).Children(func() { pick = optionPick(c, o) })
		if o.Amount != "" || o.Action != nil {
			ui.Row(c).Wrap().MinHeight(Small.IconSide()).Gap(Space(2)).AlignItems(ui.Center).Padding(0, 0, 0, dotSize+optGap).Children(func() {
				if o.Meter != nil {
					o.Meter().Grow(1).MinWidth(0)
				} else {
					ui.Text(c, o.Amount).NoWrap().FontSize(TextCaption).FontFeatures(Tabular).TextColor(p.InkMuted).Grow(1)
				}
				if o.Action != nil {
					o.Action()
				}
			})
		}
		if o.Below != nil {
			ui.Column(c).Gap(Space(1)).Padding(0, 0, 0, dotSize+optGap).Children(o.Below)
		}
	})
	return pick
}
