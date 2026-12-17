package batchcut

import (
	"path/filepath"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"snp_ports_modify_go/internal/components"
	"snp_ports_modify_go/internal/jobs"
	ts "snp_ports_modify_go/internal/touchstone"
	"snp_ports_modify_go/internal/workspace"
)

func (p *page) View() { p.Frame(title, p.toolbar, nil, p.content) }
func (p *page) toolbar() {
	ui.Row().Style(s.Justify(s.Start), s.Gap(8), s.Align(s.Center)).Children(func() {
		components.Action(workspace.LoadSParams, p.Busy(), func() { p.Choose(p.currentPath(), true, p.load) })
		components.Action("加载 CSV", p.Busy(), func() { p.openCSV() })
		components.Action("保存检索关键词", p.Busy(), func() { p.saveCSV() })
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
			ui.Text("1、同一行命中的端口裁切到同一份 S 参数文件，不同行分别生成独立文件。").Style(s.FontSize(components.ScaledFont(12)), s.TextColor(components.Theme.TextMuted))
			ui.Text("2、关键词默认匹配全名；包含匹配请在前后加通配符 *，如 *TX*。").Style(s.FontSize(components.ScaledFont(12)), s.TextColor(components.Theme.TextMuted))
		})
	})
	ui.Row().Style(s.Justify(s.Start), s.Gap(8), s.Align(s.Center)).Children(func() {
		components.PrimaryButton("开始运行").Disabled(p.Busy() || len(p.docs) == 0).OnClick(p.run)
		hit, miss := "命中端口", "未命中端口"
		ui.Text(hit)
		hitValue := ui.NewSignal(p.hit)
		ui.Select(hitValue, jobs.States()).OnChange(func() { p.hit = hitValue.Get() }).Style(s.Width(components.ScaledFont(108))).Label(hit + "属性").Disabled(p.Busy())
		ui.Text(miss)
		missValue := ui.NewSignal(p.miss)
		ui.Select(missValue, jobs.States()).OnChange(func() { p.miss = missValue.Get() }).Style(s.Width(components.ScaledFont(108))).Label(miss + "属性").Disabled(p.Busy())
	})
}
func (p *page) content() {
	components.Split(&p.left, func() {
		components.Pane("检索关键词", func() {
			matchCase := ui.NewSignal(p.matchCase)
			ui.Checkbox(matchCase, "区分大小写").OnChange(func() { p.matchCase = matchCase.Get() }).Disabled(p.Busy())
		}, func() {
			keywords := ui.NewSignal(p.keywords)
			components.ScrollPane(func() ui.Element {
				return ui.TextAreaBase(keywords).Placeholder("每行一组，例如 *TX*,*RX*").Label("检索关键词").ReadOnly(p.Busy()).OnChange(func() { p.keywords = keywords.Get() }).Style(s.NoWrap(true))
			})
			if p.csv != "" {
				ui.Text(p.csv).Style(s.MaxLines(1), s.FontSize(components.ScaledFont(12)), s.TextColor(components.Theme.TextMuted)).Tooltip(p.csv)
			}
		})
	}, func() {
		components.Pane("已选 S 参数文件", func() {
			ui.Textf("%d 个", len(p.docs)).Style(s.FontSize(components.ScaledFont(12)), s.TextColor(components.Theme.TextMuted))
		}, func() {
			var w float32
			for _, v := range p.docs {
				w = max(w, components.LineWidth(filepath.Base(v.Path)))
			}
			components.ListPane(len(p.docs) == 0, func() ui.Element {
				return ui.List(p.docs, func(d *ts.Scan) string { return d.Path }, func(d *ts.Scan, row ui.ListRow) {
					components.ListText(row, filepath.Base(d.Path)).Tooltip(d.Path)
				}).RowWidth(components.ScaledFont(w)).Element
			})
		})
	})
}
