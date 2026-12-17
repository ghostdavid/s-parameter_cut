package freecut

import (
	"fmt"
	"path/filepath"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"snp_ports_modify_go/internal/components"
	"snp_ports_modify_go/internal/jobs"
	"snp_ports_modify_go/internal/workspace"
)

func (p *page) View() { p.Frame(title, p.toolbar, nil, p.content) }
func (p *page) toolbar() {
	ui.Row().Style(s.Justify(s.Start), s.Gap(8), s.Align(s.Center)).Children(func() {
		components.Action(workspace.LoadSParams, p.Busy(), func() { p.Choose(p.currentPath(), false, p.load) })
		if d := p.doc; d != nil {
			ui.Text(filepath.Base(d.scan.Path)).Style(s.MaxLines(1), s.MinWidth(0)).Tooltip(d.scan.Path)
		}
	})
	ui.Row().Style(s.Justify(s.Start), s.Gap(8), s.Align(s.Center)).Children(func() {
		components.PrimaryButton("裁切").Disabled(p.Busy() || p.doc == nil).OnClick(p.run)
		hit, miss := "选中端口", "未选中端口"
		ui.Text(hit)
		hitValue := ui.NewSignal(p.hit)
		ui.Select(hitValue, jobs.States()).OnChange(func() { p.hit = hitValue.Get() }).Style(s.Width(components.ScaledFont(108))).Label(hit + "属性").Disabled(p.Busy())
		ui.Text(miss)
		missValue := ui.NewSignal(p.miss)
		ui.Select(missValue, jobs.States()).OnChange(func() { p.miss = missValue.Get() }).Style(s.Width(components.ScaledFont(108))).Label(miss + "属性").Disabled(p.Busy())
	})
}
func (p *page) content() {
	d := p.doc
	components.Pane("端口注释", func() {
		ui.Text(func() string { return fmt.Sprintf("已选 %d 行 · Ctrl 多选 / Shift 连选", p.chosen.Len()) }).Style(s.TextColor(components.Theme.TextMuted), s.FontSize(components.ScaledFont(12)))
	}, func() { freePorts(p, d) })
}
