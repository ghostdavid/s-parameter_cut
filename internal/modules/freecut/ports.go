package freecut

import (
	"slices"
	"sort"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"snp_ports_modify_go/internal/components"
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
	components.ListPane(d == nil || len(d.portLabels) == 0, func() ui.Element {
		track := components.Theme.ScrollbarStyle.TrackWidth
		scroll := ui.NewScrollState()
		list := ui.ScrollView().TrackScroll(scroll).Style(s.Overflow(s.ScrollX), s.Padding(0, track, track, 0)).
			Role(ui.RoleList).Label("端口注释列表").Multiselectable(true).Focusable().Disabled(p.Busy())
		if d == nil || len(d.portLabels) == 0 {
			return list
		}
		line := ui.ShapeText("端口 Ag", s.Of(), 0)
		height := line.Height + 6
		n := len(d.portLabels)
		font := ui.Untrack(func() float32 { return c.Theme().FontSize })
		if d.portFont != font || len(d.portWidths) != n {
			d.portWidths = make([]float32, n)
			for i, label := range d.portLabels {
				d.portWidths[i] = ui.ShapeText(label, s.Of(), 0).Width + 14
			}
			d.portFont = font
		}
		size := list.Size()
		rowCount := ui.NewMemo(func() int { return max(1, int((size.Get().Height-track)/height)) })
		type column struct {
			start, end int
			x, width   float32
		}
		columns := ui.NewMemoFunc(func() []column {
			rows := rowCount.Get()
			cols := make([]column, 0, (n+rows-1)/rows)
			var x float32
			for start := 0; start < n; start += rows {
				end := min(start+rows, n)
				width := slices.Max(d.portWidths[start:end])
				cols = append(cols, column{start, end, x, width})
				x += width + 10
			}
			return cols
		}, slices.Equal[[]column])
		visible := func() []column {
			cols := columns.Get()
			x, right := scroll.X(), scroll.X()+size.Get().Width
			lo := sort.Search(len(cols), func(i int) bool { return cols[i].x+cols[i].width >= x })
			hi := sort.Search(len(cols), func(i int) bool { return cols[i].x > right })
			return cols[max(0, lo-1):min(len(cols), hi+1)]
		}
		for _, mods := range []ui.Modifiers{0, ui.Shift, ui.Ctrl} {
			for _, key := range []ui.Key{ui.KeyUp, ui.KeyDown, ui.KeyLeft, ui.KeyRight, ui.KeyHome, ui.KeyEnd, ui.KeyPageUp, ui.KeyPageDown} {
				list.OnShortcut(mods, key, func() {
					rows := rowCount.Peek()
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
					col := columns.Peek()[show/rows]
					view := max(1, size.Peek().Width-track)
					if col.x < scroll.X() || col.width >= view {
						scroll.ScrollTo(col.x, 0)
					} else if col.x+col.width > scroll.X()+view {
						scroll.ScrollTo(col.x+col.width-view, 0)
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
			ui.Box().Style(s.NoShrink(true), s.Dynamic(func() s.Attr {
				cols := columns.Get()
				last := cols[len(cols)-1]
				return s.Of(s.Width(last.x+last.width), s.Height(float32(min(n, rowCount.Get()))*height))
			})).Children(func() {
				ui.For(visible, func(col column) int { return col.start }, func(col column) {
					ui.Column().Style(s.Position(s.Absolute), s.Left(col.x), s.Top(0), s.Width(col.width), s.Align(s.Stretch)).Children(func() {
						for i := col.start; i < col.end; i++ {
							cell := ui.Text(d.portLabels[i]).Style(s.NoWrap(true), s.Padding(3, 6), s.Height(height), s.NoShrink(true), s.Dynamic(func() s.Attr {
								if p.chosen.Has(i) {
									return s.Attr{}
								}
								if p.cursor.Get() == i && list.FocusVisible() {
									return s.Background(components.Theme.SurfaceHover)
								}
								return s.Hover(s.Background(components.Theme.SurfaceHover))
							})).Role(ui.RoleListItem).Selected(func() bool { return p.chosen.Has(i) }).Key(i)
							cell.OnClick(func() {
								p.choosePort(i, c.Modifiers())
								list.Focus()
							})
						}
					})
				})
			})
		})
		return list
	})
}
