package conversion

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"snp_ports_modify_go/internal/components"
	ts "snp_ports_modify_go/internal/touchstone"
	"snp_ports_modify_go/internal/workspace"
)

func area(key any, value, label string, read bool, set func(string)) {
	text := ui.NewSignal(value)
	components.ScrollPane(func() ui.Element {
		area := ui.TextAreaBase(text).Placeholder("加载文件后查看" + label).Label(label).ReadOnly(read)
		if set != nil {
			area.OnChange(func() { set(text.Get()) })
		}
		return area.Style(s.NoWrap(true))
	}).Key(key)
}

func (p *page) notice() {
	if d := p.current(); d != nil {
		ui.Text(d.preview.Note).Style(s.Width(s.Fill), s.Padding(4, 10), s.Radius(6), s.Background(components.Theme.SurfaceHover), s.FontSize(components.ScaledFont(12)), s.TextColor(s.Hex("#744916")), s.MaxLines(2)).Tooltip(d.preview.Note)
	}
}
func (p *page) View() { p.Frame(title, p.toolbar, p.notice, p.content) }
func (p *page) toolbar() {
	ui.Row().Style(s.Justify(s.Start), s.Gap(8), s.Align(s.Center)).Children(func() {
		components.Action(workspace.LoadSParams, p.Busy(), func() { p.Choose(p.currentPath(), true, func(paths []string) { p.load(paths, false) }) })
		components.FileChoice(p.paths(), &p.selected, p.Busy(), p.Refresh)
	})
	ui.Row().Style(s.Justify(s.Start), s.Gap(16), s.Align(s.Center)).Children(func() {
		components.PrimaryButton("开始转换").Disabled(p.Busy() || !p.hasWork()).OnClick(func() { p.convert() })
		verify := ui.NewSignal(p.verify)
		ui.Checkbox(verify, "核验首频点（只读）").OnChange(func() {
			p.verify = verify.Get()
			p.load(p.paths(), true)
		}).Disabled(p.Busy() || len(p.docs) != 1)
		clean := ui.NewSignal(p.clean)
		ui.Checkbox(clean, "清理数据段无用注释").OnChange(func() {
			p.clean = clean.Get()
			if len(p.docs) > 0 {
				p.load(p.paths(), true)
			}
		}).Disabled(p.Busy())
	})
}
func (p *page) content() {
	d := p.current()
	components.Split(&p.left, func() {
		components.Pane("原始注释（只读）", nil, func() {
			v := ""
			if d != nil {
				v = d.preview.Original
			}
			area(d, v, "原始注释", true, nil)
		})
	}, func() {
		editable := d != nil && d.preview.Mode == ts.Convert
		caption := "处理结果（只读）"
		if editable {
			caption = "Cadence 主表（可编辑）"
		}
		components.Pane(caption, nil, func() {
			v := ""
			var set func(string)
			if d != nil {
				v = d.draft
				set = func(text string) { d.draft = text }
			}
			area(d, v, "处理结果", p.Busy() || !editable, set)
		})
	})
}
