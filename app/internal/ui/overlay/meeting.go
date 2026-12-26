package overlay

import (
	"strconv"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"tomoru/internal/core"
	"tomoru/internal/prefs"
	"tomoru/internal/ui/assets"
	"tomoru/internal/ui/kit"
	"tomoru/internal/ui/subtitle"
	"tomoru/locales"
)

const (
	meetingW, meetingMinW, meetingMinH = 360, 320, 220
	meetingMargin                      = 24
	meetingPadX                        = 16
	gripH                              = 18
	dividerEvery                       = 5 * time.Minute
)

type meeting struct {
	o        *Overlay
	win      *mygo.Window
	list     ui.ListState
	rows     []meetingRow
	seen     int
	resizing *meetingResize
	sizing   bool
	onTop    bool
	movedAt  time.Time
	lastP    [2]float32
	idle     *time.Timer
}

type meetingRow struct {
	at    time.Time
	line  int
	heard bool
}

type meetingResize struct {
	grip       int
	from, area mygo.Rectangle
	cursor     mygo.Point
}

type side struct{ x, y int }

type resizeGrip struct {
	side side
	w, h float32
}

type heardKey struct{}

type dividerKey struct{ run, id int }

func (o *Overlay) syncMeeting() {
	p := o.core.Preferences()
	wanted := o.meetingWanted(p)
	m := o.meeting
	repinned := m != nil && m.onTop != o.pinned(p)
	if m != nil && (!wanted || repinned && panelFloats) {
		o.meeting = nil
		m.win.Close()
		m = nil
	}
	switch {
	case wanted && m == nil:
		o.openMeeting()
	case m != nil && repinned:
		m.onTop = !m.onTop
		m.win.SetAlwaysOnTop(m.onTop)
	}
}

func (o *Overlay) meetingWanted(p prefs.Prefs) bool {
	if !p.Meeting || o.core.Running {
		o.meetingShut = false
	}
	return p.Meeting && !o.meetingShut
}

func (o *Overlay) shutMeeting() {
	o.core.Stop()
	o.meetingShut = true
	o.Redraw()
}

func (o *Overlay) pinned(p prefs.Prefs) bool { return !p.MeetingUnpinned || o.waylandWindow }

func meetingFrame(area mygo.Rectangle) mygo.Rectangle {
	h := max(meetingMinH, area.Height*3/5)
	return mygo.Rectangle{X: area.X + area.Width - meetingW - meetingMargin, Y: area.Y + area.Height - h - meetingMargin, Width: meetingW, Height: h}
}

func (o *Overlay) openMeeting() {
	m := &meeting{o: o, onTop: o.pinned(o.core.Preferences())}
	m.list.FollowEnd = true
	m.list.Key = m.key
	r := meetingFrame(o.display.WorkArea)
	m.win = mygo.NewWindow(mygo.WindowOptions{
		Title: locales.MeetingMode(), Position: &mygo.Point{X: r.X, Y: r.Y}, Width: r.Width, Height: r.Height, UseContentSize: true,
		MinWidth: meetingMinW, MinHeight: meetingMinH, StateKey: "meeting", Hidden: true,
		Frameless: true, Transparent: true, Panel: m.onTop || !panelFloats, SkipTaskbar: true, DisableResize: !nativeEdges,
		DisableFullScreen: true, DisableMaximize: true, DisableMinimize: true, DisableShadow: true,
		Content: ui.View(m.View),
	})
	m.win.SetAlwaysOnTop(m.onTop)
	toolWindow(m.win)
	looksActive(m.win)
	m.win.SetVisibleOnAllWorkspaces(true)
	m.win.SetContentProtection(o.core.Preferences().HideFromCapture)
	o.meeting = m
	quitting := false
	off := mygo.App.OnBeforeQuit(func(*mygo.QuitEvent) { quitting = true })
	m.win.OnClosed(func() {
		off()
		if o.meeting == m {
			o.meeting = nil
			if !quitting {
				o.core.UpdatePrefs(func(p *prefs.Prefs) { p.Meeting = false })
			}
		}
	})
	m.win.ShowInactive()
}

const raisedFor = 500 * time.Millisecond

func (m *meeting) raise() {
	if m.onTop {
		return
	}
	m.win.SetAlwaysOnTop(true)
	time.AfterFunc(raisedFor, func() {
		mygo.RunOnMain(func() {
			if m.o.meeting == m && !m.onTop {
				m.win.SetAlwaysOnTop(false)
				orderFront(m.win)
			}
		})
	})
}

func (m *meeting) key(i int) any {
	if i >= len(m.rows) {
		return i
	}
	r := m.rows[i]
	if r.heard {
		return heardKey{}
	}
	l := m.o.core.Transcript.Lines[r.line]
	if !r.at.IsZero() {
		return dividerKey{l.Run, l.ID}
	}
	return subtitle.RunLineKey(l.Run, l.ID)
}

func meetingRows(lines []core.TranscriptLine, heard bool) []meetingRow {
	var rows []meetingRow
	var last time.Time
	for i, l := range lines {
		if at := l.Start; !at.IsZero() && (last.IsZero() || at.Sub(last) >= dividerEvery) {
			rows = append(rows, meetingRow{at: at, line: i})
			last = at
		}
		rows = append(rows, meetingRow{line: i})
	}
	if heard {
		rows = append(rows, meetingRow{heard: true})
	}
	return rows
}

func manyVoices(lines []core.TranscriptLine) bool {
	first := 0
	for _, l := range lines {
		switch {
		case l.Speaker == 0:
		case first == 0:
			first = l.Speaker
		case l.Speaker != first:
			return true
		}
	}
	return false
}

func (m *meeting) View(c *ui.Context) {
	k, p := m.o.core, m.o.core.Preferences()
	c.Root().Background(ui.Transparent)
	holdGlass(c)
	lines := k.Transcript.Lines
	heard, hears := subtitle.Entry{}, false
	if k.Running {
		heard, hears = subtitle.Heard(k.State, p)
	}
	m.rows = meetingRows(lines, hears)
	ww, _ := c.Size()
	width := ww - 2*meetingPadX - kit.ScrollbarLane
	scale := float32(p.MeetingText) / 100
	root := ui.Box(c).Fill()
	hovered := m.hovering(root) || m.resizing != nil || m.sizing
	root.Children(func() {
		block := ui.Column(c.Key("block")).Absolute().Left(0).Right(0).Top(0).Bottom(toolbarH+10).Radius(14).
			Background(meetingShade(p)).Border(1, ui.RGBA(255, 255, 255, .12)).Clip()
		if meetingGlass(p) {
			block = block.Material(onGlass{shade: meetingShade(p), blurred: true})
		}
		block.Children(func() {
			m.grip(c)
			if len(m.rows) == 0 {
				m.empty(c)
				return
			}
			many := manyVoices(lines)
			newest := len(m.rows) - 1
			for newest > 0 && !m.rows[newest].at.IsZero() {
				newest--
			}
			list := ui.List(c, &m.list, len(m.rows), func(i int) {
				r := m.rows[i]
				switch {
				case r.heard:
					heard.Key = subtitle.RunLineKey(-1, 0)
					ui.Box(c).Padding(5, meetingPadX).Children(func() { subtitle.Record(c, heard, p, scale, width, false) })
				case !r.at.IsZero():
					divider(c, r.at)
				default:
					l := lines[r.line]
					e, ok := subtitle.FromLine(l.Line, many, p)
					if !ok {
						return
					}
					e.Key = subtitle.RunLineKey(l.Run, l.ID)
					ui.Box(c).Padding(5, meetingPadX).Children(func() { subtitle.Record(c, e, p, scale, width, i != newest) })
				}
			})
			list.Grow(1).Basis(0).MinHeight(0).Margin(0, 0, resizeCorner-2, 0)
			if m.list.AtEnd() {
				m.seen = len(lines)
			}
			if n := len(lines) - m.seen; n > 0 {
				m.newPill(c, n)
			}
			if n := m.o.notice(c); n.title != "" {
				ui.Row(c.Key("notice")).Absolute().Left(meetingPadX).Right(meetingPadX).Top(gripH).Justify(ui.Center).Children(func() {
					m.o.notePill(c, n).MinWidth(0).Shrink(1)
				})
			}
		})
		m.resizeEdges(c)
		m.toolbar(c, hovered)
	})
}

func (m *meeting) hovering(root ui.Element) bool {
	if !pointerUnseen || m.o.waylandWindow {
		return root.Hovered()
	}
	x, y, over := root.PointerPosition()
	if p := [2]float32{x, y}; over && p != m.lastP {
		m.lastP, m.movedAt = p, time.Now()
		if m.idle == nil {
			m.idle = time.AfterFunc(peekFor, func() { m.win.Update(func() {}) })
		} else {
			m.idle.Reset(peekFor)
		}
	}
	return over && time.Since(m.movedAt) < peekFor
}

func meetingGlass(p prefs.Prefs) bool { return p.Style != prefs.StyleBox && hasGlass() }

func meetingShade(p prefs.Prefs) ui.Color {
	if p.Style == prefs.StyleBox {
		return ui.RGBA(0, 0, 0, float32(p.BoxOpacity)/100)
	}
	if hasGlass() {
		return ui.RGBA(12, 12, 18, .64)
	}
	return ui.RGBA(14, 14, 20, .78)
}

func (m *meeting) grip(c *ui.Context) {
	ui.Box(c.Key("grip")).Height(gripH).Shrink(0).Justify(ui.Center).AlignItems(ui.Center).DragWindow().Cursor(ui.CursorMove).
		Label(locales.MovePanel()).Children(func() {
		ui.Box(c).Width(36).Height(4).Radius(2).Background(ui.RGBA(255, 255, 255, .2))
	})
}

func divider(c *ui.Context, at time.Time) {
	rule := func() { ui.Box(c).Height(1).Grow(1).Background(ui.RGBA(255, 255, 255, .12)) }
	ui.Row(c).Gap(8).AlignItems(ui.Center).Padding(10, meetingPadX, 4).Children(func() {
		rule()
		ui.Text(c, at.Format("15:04")).FontSize(11).Bold().FontFeatures(kit.Tabular).TextColor(ui.RGBA(255, 255, 255, .5))
		rule()
	})
}

func (m *meeting) empty(c *ui.Context) {
	o := m.o
	n := o.notice(c)
	ui.Column(c).Grow(1).Justify(ui.Center).AlignItems(ui.Center).Gap(14).Padding(0, 24, gripH).Children(func() {
		ui.Text(c, locales.MeetingEmpty()).FontSize(14).TextAlign(ui.Center).TextColor(ui.RGBA(255, 255, 255, .62))
		if n.title != "" {
			o.notePill(c, n)
		}
	})
}

func (m *meeting) newPill(c *ui.Context, n int) {
	ui.Row(c.Key("new")).Absolute().Left(0).Right(0).Bottom(12).Justify(ui.Center).Children(func() {
		b := capsule(m.o.core.Preferences(), ui.ButtonBase(c).Label(locales.NewLines(n)).Height(30).Padding(0, 12).Gap(6).Radius(15).
			AlignItems(ui.Center).TextColor(ui.RGBA(255, 255, 255, .9)))
		if b.Clicked() {
			m.list.ScrollToEnd()
		}
		b.Children(func() {
			kit.Icon(c, assets.ArrowDown, 14)
			ui.Text(c, locales.NewLines(n)).FontSize(13).Bold()
		})
	})
}

const resizeEdge, resizeCorner = 4, 16

var resizeGrips = []resizeGrip{
	{side{0, -1}, 0, resizeEdge}, {side{0, 1}, 0, resizeEdge}, {side{-1, 0}, resizeEdge, 0}, {side{1, 0}, resizeEdge, 0},
	{side{-1, -1}, resizeCorner, resizeCorner}, {side{1, -1}, resizeCorner, resizeCorner},
	{side{-1, 1}, resizeCorner, resizeCorner}, {side{1, 1}, resizeCorner, resizeCorner},
}

func (m *meeting) resizeEdges(c *ui.Context) {
	for i, g := range resizeGrips {
		if !nativeEdges || g.side.y == 1 && g.side.x >= 0 {
			m.resizeHandle(c, i, g)
		}
	}
}

func (m *meeting) resizeHandle(c *ui.Context, i int, g resizeGrip) {
	s, bottom := g.side, float32(toolbarH+10)
	h := ui.ButtonBase(c.Key(g)).Absolute().Cursor(sideCursor(s))
	if s == (side{1, 1}) {
		h = h.Label(locales.ResizePanel())
	}
	switch s.x {
	case -1:
		h = h.Left(0)
	case 1:
		h = h.Right(0)
	default:
		h = h.Left(resizeCorner).Right(resizeCorner)
	}
	switch s.y {
	case -1:
		h = h.Top(0)
	case 1:
		h = h.Bottom(bottom)
	default:
		h = h.Top(resizeCorner).Bottom(bottom + resizeCorner)
	}
	if g.w > 0 {
		h = h.Width(g.w)
	}
	if g.h > 0 {
		h = h.Height(g.h)
	}
	_, _, held := h.Dragged()
	if m.resizing == nil && held {
		b := m.win.Bounds()
		area := mygo.Screen.DisplayNearestPoint(mygo.Point{X: b.X + b.Width/2, Y: b.Y + b.Height/2}).WorkArea
		m.resizing = &meetingResize{grip: i, from: b, area: area, cursor: mygo.Screen.CursorScreenPoint()}
	}
	switch r := m.resizing; {
	case r == nil || r.grip != i:
	case !held:
		m.resizing = nil
	default:
		at := mygo.Screen.CursorScreenPoint()
		if b := resized(r.from, s, mygo.Point{X: at.X - r.cursor.X, Y: at.Y - r.cursor.Y}, r.area); b != m.win.Bounds() {
			m.win.SetBounds(b)
		}
	}
}

func resized(r mygo.Rectangle, s side, off mygo.Point, area mygo.Rectangle) mygo.Rectangle {
	if area.Width == 0 {
		area = mygo.Rectangle{X: -1 << 20, Y: -1 << 20, Width: 1 << 21, Height: 1 << 21}
	}
	if s.x != 0 {
		r.X, r.Width = stretch(r.X, r.Width, s.x, off.X, area.X, area.X+area.Width, meetingMinW)
	}
	if s.y != 0 {
		r.Y, r.Height = stretch(r.Y, r.Height, s.y, off.Y, area.Y, area.Y+area.Height, meetingMinH)
	}
	return r
}

func stretch(at, size, dir, off, lo, hi, least int) (int, int) {
	if dir < 0 {
		end := at + size
		x := max(lo, min(at+off, end-least))
		return x, end - x
	}
	return at, max(least, min(size+off, hi-at))
}

func sideCursor(s side) ui.Cursor {
	switch {
	case s.x == 0:
		return ui.CursorResizeNS
	case s.y == 0:
		return ui.CursorResizeEW
	case s.x == s.y:
		return ui.CursorResizeNWSE
	}
	return ui.CursorResizeNESW
}

func (m *meeting) toolbar(c *ui.Context, shown bool) {
	k := m.o.core
	bar := ui.Row(c.Key("toolbar")).Absolute().Left(0).Right(0).Bottom(nativeInset).Padding(0, 4).Justify(ui.Center)
	fade(bar, shown)
	bar.Children(func() {
		capsule(k.Preferences(), ui.Row(c).Height(toolbarH).Padding(0, 4).Gap(2).MinWidth(0).AlignItems(ui.Center).Radius(toolbarH/2)).Children(func() {
			m.o.barStart(c)
			on := lit(barIcon(c, assets.Meeting, locales.SubtitleMode()), true)
			if on.Clicked() {
				k.UpdatePrefs(func(p *prefs.Prefs) { p.Meeting = false })
			}
			m.textSize(c)
			if !m.o.waylandWindow && lit(barIcon(c, assets.Pin, locales.KeepOnTop()).Checked(m.onTop), m.onTop).Clicked() {
				k.UpdatePrefs(func(p *prefs.Prefs) { p.MeetingUnpinned = !p.MeetingUnpinned })
			}
			if barIcon(c, assets.Settings, locales.Settings()).Clicked() {
				m.o.nav.ShowSettings()
			}
			if barIcon(c, assets.Close, locales.Close()).Clicked() {
				m.o.shutMeeting()
			}
		})
	})
}

func lit(b ui.Element, on bool) ui.Element {
	if !on {
		return b
	}
	return b.Background(ui.RGBA(245, 165, 36, .22)).TextColor(ui.Hex("#f5a524"))
}

const textStep = 10

func (m *meeting) textSize(c *ui.Context) {
	k := m.o.core
	p := k.Preferences()
	set := func(v float64) {
		k.UpdatePrefs(func(p *prefs.Prefs) { p.MeetingText = v })
	}
	b := lit(barIcon(c, assets.TextSize, locales.TextSize()), m.sizing)
	if b.Clicked() {
		m.sizing = !m.sizing
	}
	ui.PopoverBase(c, b, &m.sizing, func(panel ui.Element) {
		panel.AttachTo(b, ui.AnchorTop, ui.AnchorBottom).MarginBottom(8)
		capsule(p, panel.Row().Height(toolbarH).Padding(0, 6).Gap(2).AlignItems(ui.Center).Radius(toolbarH/2)).Children(func() {
			letter := func(size float32, label string) ui.Element {
				return barButton(c, label).Children(func() {
					ui.Text(c, "A").FontSize(size).Bold()
				})
			}
			if letter(11, locales.SmallerText()).Clicked() {
				set(p.MeetingText - textStep)
			}
			v := p.MeetingText
			s := ui.SliderBase(c, &v, prefs.MinMeetingText, prefs.MaxMeetingText).Step(1).Label(locales.TextSize()).
				Size(100, 28).Padding(0, 7)
			s.Draw(func(pt *ui.Painter, r ui.Rect) {
				x := r.X + 7 + (r.W-14)*float32((v-prefs.MinMeetingText)/(prefs.MaxMeetingText-prefs.MinMeetingText))
				track := ui.Rect{X: r.X + 7, Y: r.Y + r.H/2 - 2, W: r.W - 14, H: 4}
				pt.Fill(track, ui.RGBA(255, 255, 255, .2), 2)
				pt.Fill(ui.Rect{X: track.X, Y: track.Y, W: x - track.X, H: 4}, ui.RGBA(255, 255, 255, .78), 2)
				pt.Fill(ui.Rect{X: x - 7, Y: r.Y + r.H/2 - 7, W: 14, H: 14}, ui.RGBA(255, 255, 255, 1), 7)
			})
			if s.Changed() {
				set(v)
			}
			if letter(17, locales.LargerText()).Clicked() {
				set(p.MeetingText + textStep)
			}
			reset := ui.ButtonBase(c).Label(locales.ResetSize()).Tooltip(locales.ResetSize()).Height(28).Padding(0, 8).Radius(14).
				AlignItems(ui.Center).TextColor(ui.RGBA(255, 255, 255, .62))
			if reset.Hovered() {
				reset = reset.Background(ui.RGBA(255, 255, 255, .16)).TextColor(ui.RGBA(255, 255, 255, 1))
			}
			if reset.Clicked() {
				set(prefs.DefaultMeetingText)
			}
			reset.Children(func() {
				ui.Text(c, strconv.Itoa(int(p.MeetingText))+"%").FontSize(13).Bold().FontFeatures(kit.Tabular).MinWidth(36).TextAlign(ui.Center)
			})
		})
	})
}
