package reorder

import (
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"snp_ports_modify_go/internal/components"
	"snp_ports_modify_go/internal/workspace"
)

func (p *page) View() { p.Frame(title, p.toolbar, nil, p.content) }
func (p *page) toolbar() {
	ui.Row().Style(s.Justify(s.Start), s.Gap(8), s.Align(s.Center)).Children(func() {
		components.Action(workspace.LoadSParams, p.Busy(), func() { p.Choose(p.currentPath(), true, p.load) })
		components.FileChoice(p.paths(), &p.selected, p.Busy(), p.Refresh)
	})
	ui.Row().Style(s.Justify(s.Start), s.Gap(8), s.Align(s.Center)).Children(func() {
		components.PrimaryButton("开始调整").Disabled(p.Busy() || len(p.docs) == 0).OnClick(p.run)
		ui.Text("排序优先")
		priority := ui.NewSignal(p.priority)
		ui.Select(priority, []string{"器件名", "网络名"}).OnChange(func() {
			p.priority = priority.Get()
			p.sort()
		}).Style(s.Width(components.ScaledFont(96))).Disabled(p.Busy())
		ui.Text("器件字段")
		fields := ui.NewSignal(p.fields)
		ui.TextInput(fields).OnSubmit(func() {
			p.sort()
		}).OnChange(func() { p.fields = fields.Get() }).
			Style(s.Width(components.ScaledFont(144))).Label("器件字段").Disabled(p.Busy())
		components.Action("应用", p.Busy(), func() { p.sort() })
	})
}
func (p *page) content() {
	d := p.current()
	components.Split(&p.left, func() {
		components.Pane("原始端口顺序", nil, func() { p.portList(d, false) })
	}, func() {
		components.Pane("调整后端口顺序（可拖动）", nil, func() { p.portList(d, true) })
	})
}
func (p *page) portList(d *document, right bool) {
	var items []int
	var w float32
	if d != nil {
		w = d.width
		if right {
			items = slices.Clone(d.order)
		} else {
			items = make([]int, len(d.scan.Names))
			for i := range items {
				items[i] = i
			}
		}
	}
	components.ListPane(len(items) == 0, func() ui.Element {
		list := ui.List(items, func(row int) int { return row }, func(row int, r ui.ListRow) {
			components.ListText(r, d.scan.Names[row])
		}).RowLabel(func(row int) string { return d.scan.Names[row] }).RowWidth(components.ScaledFont(w))
		if right && d != nil && !p.Busy() {
			list.Reorder(func(rows []int, to int) {
				d.order = moveRows(d.order, rows, to)
				p.Refresh()
			})
		}
		return list.Disabled(p.Busy())
	})
}
