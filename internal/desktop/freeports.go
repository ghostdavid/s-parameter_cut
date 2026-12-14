package desktop

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (p *page) choosePort(i int, mods ui.Modifiers) {
	if mods&ui.Shift != 0 && p.anchor >= 0 {
		if mods&ui.Ctrl == 0 {
			p.chosen.Clear()
		}
		for j := min(i, p.anchor); j <= max(i, p.anchor); j++ {
			p.chosen.Add(j)
		}
	} else {
		p.anchor = i
		switch {
		case mods&ui.Ctrl == 0:
			p.chosen.Clear()
			p.chosen.Add(i)
		case p.chosen.PeekHas(i):
			p.chosen.Delete(i)
		default:
			p.chosen.Add(i)
		}
	}
	p.cursor.Set(i)
}

func freePorts(p *page, d *document) {
	c := ui.Current()
	listPane(d == nil || len(d.portLabels) == 0, func() ui.Element {
		track := theme.ScrollbarStyle.TrackWidth
		list := ui.ScrollView().Style(s.Direction(s.Vertical), s.Overflow(s.ScrollX), s.Wrap(true), s.AlignContent(s.Start), s.Align(s.Stretch), s.GapX(10), s.Padding(0, track, track, 0)).
			Role(ui.RoleList).Label("端口注释列表").Multiselectable(true).Focusable().Disabled(p.busy)
		if d == nil || len(d.portLabels) == 0 {
			return list
		}
		line := ui.ShapeText("端口 Ag", s.Of(), 0)
		height := line.Height + 6
		n := len(d.portLabels)
		cells := make(map[int]ui.Element, n)
		for _, mods := range []ui.Modifiers{0, ui.Shift, ui.Ctrl} {
			for _, key := range []ui.Key{ui.KeyUp, ui.KeyDown, ui.KeyLeft, ui.KeyRight, ui.KeyHome, ui.KeyEnd, ui.KeyPageUp, ui.KeyPageDown} {
				list.OnShortcut(mods, key, func() {
					rows := max(1, int((list.Bounds().H-track)/height))
					i := p.cursor.Peek()
					switch key {
					case ui.KeyUp:
						i--
					case ui.KeyDown:
						i++
					case ui.KeyLeft, ui.KeyPageUp:
						i -= rows
					case ui.KeyRight, ui.KeyPageDown:
						i += rows
					case ui.KeyHome:
						i = 0
					case ui.KeyEnd:
						i = n - 1
					}
					show := max(0, min(i, n-1))
					if mods == ui.Ctrl {
						p.cursor.Set(show)
					} else {
						p.choosePort(show, mods)
					}
					if cell, ok := cells[show]; ok {
						cell.ScrollIntoView(ui.ScrollIntoViewOptions{})
					}
				})
			}
		}
		list.OnShortcut(ui.Ctrl, ui.KeyA, func() {
			rows := make([]int, n)
			for i := range rows {
				rows[i] = i
			}
			p.chosen.Replace(rows...)
		})
		list.OnShortcut(ui.Ctrl, ui.KeySpace, func() {
			if i := p.cursor.Peek(); i >= 0 {
				p.choosePort(i, ui.Ctrl)
			}
		})
		list.Children(func() {
			for i, label := range d.portLabels {
				cell := ui.Text(label).Style(s.NoWrap(true), s.Padding(3, 6), s.Height(height), s.NoShrink(true), s.Dynamic(func() s.Attr {
					if p.chosen.Has(i) {
						return s.Attr{}
					}
					if p.cursor.Get() == i && list.FocusVisible() {
						return s.Background(theme.SurfaceHover)
					}
					return s.Hover(s.Background(theme.SurfaceHover))
				})).Role(ui.RoleListItem).Selected(func() bool { return p.chosen.Has(i) }).Key(i)
				cell.OnClick(func() {
					p.choosePort(i, c.Modifiers())
					list.Focus()
				})
				cells[i] = cell
			}
		})
		return list
	})
}
