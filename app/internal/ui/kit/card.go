package kit

import "github.com/egoist/mygo/ui"

var cardPadX = Space(5)

const cardBorder = 1

func Card(c *ui.Context) ui.Element {
	p := Colors(c)
	return p.CardShadow.Cast(ui.Column(c).Padding(Space(4), cardPadX).Gap(Space(3)).Radius(RadiusCard).Background(p.Card))
}

func RowsCard(c *ui.Context) ui.Element {
	return Card(c).Padding(Space(1), cardPadX).Gap(0)
}

func EmptyCard(c *ui.Context) ui.Element {
	p := Colors(c)
	return ui.Column(c).Padding(Space(4), cardPadX).Gap(Space(3)).Radius(RadiusCard).Border(cardBorder, p.EmptyLine).BorderStyle(ui.BorderDashed)
}

func NoticeCard(c *ui.Context, text string, action func()) ui.Element {
	return notice(c, text, cardPadX, RadiusCard, TextControl, 3, action)
}

func CompactNoticeCard(c *ui.Context, text string, action func()) ui.Element {
	return notice(c, text, Space(3), RadiusField, TextCaption, 5, action)
}

var noticeTextMin = Space(34)

func notice(c *ui.Context, text string, padX, radius, size float32, lines int, action func()) ui.Element {
	p := Colors(c)
	return ui.Row(c).Radius(radius).Background(p.DangerTint).Border(cardBorder, p.DangerLine).
		Padding(Space(3), padX).GapX(Space(3)).GapY(Space(2)).AlignItems(ui.Center).Wrap().Children(func() {
		ui.Text(c, text).FontSize(size).TextColor(p.Danger).Grow(1).Basis(noticeTextMin).MinWidth(noticeTextMin).MaxLines(lines)
		if action != nil {
			ui.Row(c).Shrink(0).Children(action)
		}
	})
}

func Group(c *ui.Context, title string, trailing func(), card func(*ui.Context) ui.Element, body func()) ui.Element {
	return GroupHead(c, func() {
		ui.Text(c, title).FontSize(TextGroup).FontWeight(WeightHeavy).TextColor(Colors(c).Ink).Grow(1).MaxLines(1)
	}, trailing, card, body)
}

func GroupHead(c *ui.Context, head, trailing func(), card func(*ui.Context) ui.Element, body func()) ui.Element {
	return ui.Column(c).Gap(GroupGap).MinWidth(0).Children(func() {
		ui.Row(c).AlignItems(ui.Center).Height(groupTitle).Padding(0, Space(1)).Children(func() {
			ui.Row(c).Grow(1).MinWidth(0).Gap(Space(3)).AlignItems(ui.Baseline).Children(func() {
				head()
				if trailing != nil {
					ui.Row(c).Gap(Space(3)).AlignItems(ui.Center).Children(trailing)
				}
			})
		})
		card(c).Grow(1).Children(body)
	})
}

type Placed struct {
	Column int
	Build  func() ui.Element
}

func Columns(c *ui.Context, basis float32, items ...Placed) ui.Element {
	grid := ui.Grid(c)
	room := PageWidth(c)
	if room <= 0 {
		room = grid.LayoutBounds().W
	}
	two := room <= 0 || room >= 2*basis+CardGap
	var rows [2]int
	for _, it := range items {
		rows[it.Column]++
	}
	depth := max(rows[0], rows[1])
	if two {
		grid = grid.ColumnTracks(ui.Fr(1), ui.Fr(1))
	} else {
		grid = grid.Columns(1)
	}
	return grid.GapX(CardGap).GapY(SectionGap).AlignItems(ui.Start).Children(func() {
		var at [2]int
		for i, it := range items {
			e := it.Build()
			if !two {
				e.ColumnStart(1).RowStart(i + 1)
				continue
			}
			at[it.Column]++
			span := 1
			if at[it.Column] == rows[it.Column] {
				span = depth - rows[it.Column] + 1
			}
			e.ColumnStart(it.Column + 1).RowStart(at[it.Column]).RowSpan(span)
		}
	})
}

const groupTitle = trackHeight
