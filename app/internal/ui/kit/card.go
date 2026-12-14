package kit

import "github.com/egoist/mygo/ui"

var cardPadX = Space(5)

const cardBorder = 1

func Card(c *ui.Context) ui.Element {
	p := Colors(c)
	return p.CardShadow.Cast(ui.Column(c).Padding(Space(4), cardPadX).Gap(Space(3)).Radius(RadiusCard).Background(p.Card).Border(cardBorder, p.Line))
}

func RowsCard(c *ui.Context) ui.Element {
	return Card(c).Padding(Space(1), cardPadX).Gap(0)
}

func EmptyCard(c *ui.Context) ui.Element {
	p := Colors(c)
	return ui.Column(c).Padding(Space(4), cardPadX).Gap(Space(3)).Radius(RadiusCard).Border(cardBorder, p.EmptyLine).BorderStyle(ui.BorderDashed)
}

func NoticeCard(c *ui.Context, text string, action func()) ui.Element {
	return notice(c, text, cardPadX, RadiusCard, TextControl, action)
}

func CompactNoticeCard(c *ui.Context, text string, action func()) ui.Element {
	return notice(c, text, Space(3), RadiusField, TextCaption, action)
}

var noticeTextMin = Space(34)

func notice(c *ui.Context, text string, padX, radius, size float32, action func()) ui.Element {
	p := Colors(c)
	return ui.Row(c).Radius(radius).Background(p.DangerTint).Border(cardBorder, p.DangerLine).
		Padding(Space(3), padX).GapX(Space(3)).GapY(Space(2)).AlignItems(ui.Center).Wrap().Children(func() {
		ui.Text(c, text).FontSize(size).TextColor(p.Danger).Grow(1).Basis(noticeTextMin).MinWidth(noticeTextMin).MaxLines(3)
		if action != nil {
			ui.Row(c).Shrink(0).Children(action)
		}
	})
}

func Group(c *ui.Context, title string, trailing func(), card func(*ui.Context) ui.Element, body func()) ui.Element {
	return ui.Column(c).Gap(GroupGap).MinWidth(0).Children(func() {
		ui.Row(c).Gap(Space(3)).AlignItems(ui.Center).Height(groupTitle).Padding(0, Space(1)).Children(func() {
			ui.Text(c, title).FontSize(TextGroup).FontWeight(WeightHeavy).TextColor(Colors(c).Ink).Grow(1).MaxLines(1)
			if trailing != nil {
				trailing()
			}
		})
		card(c).Grow(1).Children(body)
	})
}

func Groups(c *ui.Context, fn func()) ui.Element {
	return ui.Row(c).Gap(CardGap).AlignItems(ui.Stretch).Wrap().Children(fn)
}

const groupTitle = trackHeight
