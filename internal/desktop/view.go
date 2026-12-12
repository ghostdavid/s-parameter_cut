package desktop

import (
	"fmt"
	"path/filepath"
	"slices"
	"time"

	"github.com/egoist/mygo/ui"
	"snp_ports_modify_go/internal/jobs"
	ts "snp_ports_modify_go/internal/touchstone"
)

var theme = func() *ui.Theme {
	t := *ui.LightTheme()
	t.Font = "Microsoft YaHei UI"
	t.FontSize = 14
	t.Background = ui.Hex("#f2f5f6")
	t.Surface = ui.Hex("#ffffff")
	t.SurfaceHover = ui.Hex("#e8eff1")
	t.SurfacePressed = ui.Hex("#d6e4e8")
	t.Text = ui.Hex("#192f37")
	t.TextMuted = ui.Hex("#546b73")
	t.Accent = ui.Hex("#14647a")
	t.AccentHover = ui.Hex("#10596c")
	t.AccentPressed = ui.Hex("#0e4858")
	t.Selection = ui.RGBA(20, 100, 122, 0.22)
	t.Focus = t.Accent
	t.Border = ui.Hex("#c4d1d5")
	t.ScrollbarStyle = ui.ScrollbarStyle{TrackWidth: 10, ThumbWidth: 7, Track: ui.Hex("#dce4e6"), Thumb: ui.Hex("#82989e"), Square: true}
	return &t
}()

func (a *App) applyTheme(c *ui.Context) {
	t := *theme
	t.FontSize *= float32(a.settings.fontPercent / 100)
	c.SetTheme(&t)
}

func scaledFont(c *ui.Context, size float32) float32 {
	return size * c.Theme().FontSize / theme.FontSize
}

func defaultLogHeight(c *ui.Context) float32 {
	_, titleHeight := c.MeasureText(0, ui.Span{Text: "状态日志 Ag", Size: scaledFont(c, 16), Weight: 600})
	_, lineHeight := c.MeasureText(0, ui.Span{Text: "命令 Ag", Size: scaledFont(c, 13)})
	return 8 + 2 + 16 + 6 + titleHeight + 3*(lineHeight+4) + theme.ScrollbarStyle.TrackWidth
}

func (a *App) View(c *ui.Context) {
	a.applyTheme(c)
	ui.Column(c).Fill().Padding(14, 18).Gap(8).Children(func() {
		tabs := ui.TabsBase(c, &a.tab, len(workTabs)+1)
		tabs.List.FillWidth().Gap(4).Children(func() {
			for i, label := range workTabs {
				a.tabLabel(c, tabs, i, label)
			}
			ui.Box(c).Grow(1)
			a.tabLabel(c, tabs, len(workTabs), "设置")
		})
		if a.tab == len(workTabs) {
			a.settingsView(c.Key("settings"))
		} else {
			p := a.pages[a.tab]
			pageSurface(ui.Column(c.Key(a.tab)), workTabs[a.tab]).Gap(6).Children(func() {
				surfaceCard(ui.Column(c)).FillWidth().Padding(10, 12).Gap(6).Children(func() { a.toolbar(c, p) })
				if d := p.current(); d != nil && p.id == 0 {
					ui.Text(c, d.preview.Note).FillWidth().Padding(4, 10).Radius(6).Background(theme.SurfaceHover).
						FontSize(scaledFont(c, 12)).TextColor(ui.Hex("#744916")).MaxLines(2).Tooltip(d.preview.Note)
				}
				logHeight := defaultLogHeight(c)
				if p.logAuto {
					p.logHeight = logHeight
				}
				split := ui.SplitVertical(c, &p.logHeight, func() { a.content(c, p) }, func() { a.journal(c, p) }).SplitSecond().
					Grow(1).FillWidth().MinHeight(0).SplitLimits(ui.SplitLimits{FirstMin: 90, SecondMin: scaledFont(c, 78)}).SplitReset(logHeight)
				if split.Changed() {
					p.logAuto = false
				}
			})
		}
		ui.Row(c).FillWidth().Gap(12).AlignItems(ui.Center).Children(func() {
			ui.Box(c).Grow(1)
			secondaryButton(c, a.aboutLabel).Tooltip(aboutTitle).OnClick(a.showAbout)
		})
	})
}

func pageSurface(root ui.Element, title string) ui.Element {
	return root.Role(ui.RoleTabPanel).Label(title).Grow(1).MinHeight(0).FillWidth()
}

func surfaceCard(e ui.Element) ui.Element {
	return e.Background(theme.Surface).Border(1, theme.Border).Radius(9).Shadow(0, 2, 6, 0, ui.RGBA(24, 48, 56, 0.10))
}

func secondaryButton(c *ui.Context, label string) ui.Element {
	return ui.Button(c, label).Padding(5, 11)
}

func primaryButton(c *ui.Context, label string) ui.Element {
	return ui.PrimaryButton(c, label).Padding(6, 12).FontWeight(600)
}

func action(c *ui.Context, title string, disabled bool, fn func()) {
	secondaryButton(c, title).Disabled(disabled).OnClick(fn)
}

func (a *App) tabLabel(c *ui.Context, tabs ui.TabsParts, i int, label string) {
	tab := tabs.Tab(i).Label(label).Padding(6, 10, 8).Radius(5).TextColor(theme.TextMuted)
	if tab.Pressed() {
		tab.Background(theme.SurfacePressed)
	} else if tab.Hovered() {
		tab.Background(theme.SurfaceHover).TextColor(theme.Text)
	}
	selected := a.tab == i
	if selected {
		tab.FontWeight(600).TextColor(theme.Text)
	}
	tab.Children(func() {
		ui.Text(c, label).SingleLine()
		if selected {
			ui.Box(c).Absolute().Left(10).Right(10).Bottom(1).Height(2).Radius(1).Background(theme.Accent).IgnoreInput(true)
		}
	})
}

func (a *App) toolbar(c *ui.Context, p *page) {
	ui.Row(c).Justify(ui.Start).Gap(8).AlignItems(ui.Center).Children(func() {
		action(c, loadSParams, p.busy, func() { a.chooseFiles(p) })
		switch p.id {
		case 0, 3:
			sel := ui.Select(c, &p.choice, p.choices).Grow(1).MinWidth(60).Label("当前文件").Disabled(len(p.choices) == 0 || p.busy)
			if sel.Changed() {
				p.selected = slices.Index(p.choices, p.choice)
				p.resetLists()
			}
		case 1:
			action(c, "加载 CSV", p.busy, func() { a.openCSV(p) })
			action(c, "保存检索关键词", p.busy, func() { a.saveCSV(p) })
			ui.Column(c).Grow(1).MinWidth(0).Gap(2).Children(func() {
				ui.Text(c, "1、同一行命中的端口裁切到同一份 S 参数文件，不同行分别生成独立文件。").FontSize(scaledFont(c, 12)).TextColor(theme.TextMuted)
				ui.Text(c, "2、关键词默认匹配全名；包含匹配请在前后加通配符 *，如 *TX*。").FontSize(scaledFont(c, 12)).TextColor(theme.TextMuted)
			})
		case 2:
			if d := p.current(); d != nil {
				ui.Text(c, filepath.Base(d.path)).MaxLines(1).MinWidth(0).Tooltip(d.path)
			}
		}
	})
	if p.id == 0 {
		ui.Row(c).Justify(ui.Start).Gap(16).AlignItems(ui.Center).Children(func() {
			primaryButton(c, "开始转换").Disabled(p.busy || !p.hasWork()).OnClick(func() { a.convert(p) })
			if ui.Checkbox(c, &p.verify, "核验首频点（只读）").Disabled(p.busy || len(p.docs) != 1).Changed() {
				a.load(p, p.paths(), true)
			}
			if ui.Checkbox(c, &p.clean, "清理数据段无用注释").Disabled(p.busy).Changed() && len(p.docs) > 0 {
				a.load(p, p.paths(), true)
			}
		})
		return
	}
	ui.Row(c).Justify(ui.Start).Gap(8).AlignItems(ui.Center).Children(func() {
		run := [...]string{"开始运行", "裁切", "开始调整"}[p.id-1]
		primaryButton(c, run).Disabled(p.busy || !p.hasWork()).OnClick(func() { a.run(p) })
		if p.id == 1 || p.id == 2 {
			hit, miss := "命中端口", "未命中端口"
			if p.id == 2 {
				hit, miss = "选中端口", "未选中端口"
			}
			ui.Text(c, hit)
			ui.Select(c, &p.hit, jobs.States).Width(scaledFont(c, 108)).Label(hit + "属性").Disabled(p.busy)
			ui.Text(c, miss)
			ui.Select(c, &p.miss, jobs.States).Width(scaledFont(c, 108)).Label(miss + "属性").Disabled(p.busy)
		} else {
			ui.Text(c, "排序优先")
			if ui.Select(c, &p.priority, []string{"器件名", "网络名"}).Width(scaledFont(c, 96)).Disabled(p.busy).Changed() {
				a.sort(p)
			}
			ui.Text(c, "器件字段")
			if ui.TextInput(c, &p.fields).Width(scaledFont(c, 144)).Label("器件字段").Disabled(p.busy).Submitted() {
				a.sort(p)
			}
			action(c, "应用", p.busy, func() { a.sort(p) })
		}
	})
}

func sectionTitle(c *ui.Context, title string) ui.Element {
	return ui.Text(c, title).FontSize(scaledFont(c, 16)).FontWeight(600).MaxLines(1)
}

func pane(c *ui.Context, title string, header, body func()) {
	ui.Column(c).Fill().Padding(4).Children(func() {
		surfaceCard(ui.Column(c)).Fill().Padding(8, 12).Gap(6).Children(func() {
			ui.Row(c).AlignItems(ui.Center).Gap(8).Children(func() {
				sectionTitle(c, title).MinWidth(0).Grow(1)
				if header != nil {
					header()
				}
			})
			body()
		})
	})
}

func listPane(c *ui.Context, empty bool, content func() ui.Element) {
	frame := scrollPane(c, content)
	if empty {
		frame.Children(func() {
			ui.Column(c).Absolute().Left(0).Top(0).Right(theme.ScrollbarStyle.TrackWidth).Bottom(theme.ScrollbarStyle.TrackWidth).
				Center().Padding(6).IgnoreInput(true).Children(func() {
				ui.Text(c, "点击「加载 S 参数」选择文件").TextColor(theme.TextMuted).FontSize(scaledFont(c, 12))
			})
		})
	}
}

func listText(row ui.ListRow, value string) ui.Element {
	text := ui.Text(row.Context, value).FillWidth().NoWrap().Padding(5, 8).Radius(4)
	if !row.Selected() && row.Hovered() {
		text.Background(theme.SurfaceHover)
	}
	return text
}

const scrollbarHideDelay = 1200 * time.Millisecond

type scrollbarHoverState struct {
	hovered bool
	hideAt  time.Time
}

func scrollPane(c *ui.Context, content func() ui.Element) ui.Element {
	frame := ui.Column(c).Grow(1).MinHeight(0).MinWidth(0).FillWidth().Clip()
	hover := ui.Local(frame, "scrollbar-hover", func() scrollbarHoverState { return scrollbarHoverState{} })
	now := c.Now()
	hovered := frame.Hovered()
	if hovered != hover.hovered {
		hover.hovered = hovered
		if !hovered {
			hover.hideAt = now.Add(scrollbarHideDelay)
		}
	}
	keep := hovered || now.Before(hover.hideAt)
	if !hovered && keep {
		c.After(hover.hideAt.Sub(now))
	}
	return frame.Children(func() {
		content().Grow(1).MinHeight(0).FillWidth().KeepScrollbars(keep)
	})
}

func area(c *ui.Context, key any, text *string, label string, read bool) {
	scrollPane(c.Key(key), func() ui.Element {
		return ui.TextAreaBase(c, text).Label(label).ReadOnly(read).NoWrap().Placeholder("加载文件后查看" + label)
	})
}

func (a *App) content(c *ui.Context, p *page) {
	d := p.current()
	if p.id == 2 {
		pane(c, "端口注释", func() {
			ui.Text(c, fmt.Sprintf("已选 %d 行 · Ctrl 多选 / Shift 连选", p.chosen.Len())).TextColor(theme.TextMuted).FontSize(scaledFont(c, 12))
		}, func() { freePorts(c, p, d) })
		return
	}
	ui.SplitPercent(c, &p.left, func() {
		switch p.id {
		case 0:
			pane(c, "原始注释（只读）", nil, func() {
				v := ""
				if d != nil {
					v = d.preview.Original
				}
				area(c, d, &v, "原始注释", true)
			})
		case 1:
			pane(c, "检索关键词", func() { ui.Checkbox(c, &p.matchCase, "区分大小写").Disabled(p.busy) }, func() {
				scrollPane(c, func() ui.Element {
					return ui.TextAreaBase(c, &p.keywords).NoWrap().Label("检索关键词").ReadOnly(p.busy).Placeholder("每行一组，例如 *TX*,*RX*")
				})
				if p.csv != "" {
					ui.Text(c, p.csv).MaxLines(1).FontSize(scaledFont(c, 12)).TextColor(theme.TextMuted).Tooltip(p.csv)
				}
			})
		case 3:
			pane(c, "原始端口顺序", nil, func() { a.portList(c, p, d, false) })
		}
	}, func() {
		switch p.id {
		case 0:
			editable := d != nil && d.preview.Mode == ts.Convert
			caption := "处理结果（只读）"
			if editable {
				caption = "Cadence 主表（可编辑）"
			}
			pane(c, caption, nil, func() {
				v := ""
				draft := &v
				if d != nil {
					draft = &d.draft
				}
				area(c, d, draft, "处理结果", p.busy || !editable)
			})
		case 1:
			pane(c, "已选 S 参数文件", func() {
				ui.Text(c, fmt.Sprintf("%d 个", len(p.docs))).FontSize(scaledFont(c, 12)).TextColor(theme.TextMuted)
			}, func() {
				var w float32
				for _, v := range p.docs {
					w = max(w, lineWidth(filepath.Base(v.path)))
				}
				listPane(c, len(p.docs) == 0, func() ui.Element {
					return ui.List(c, &p.right, len(p.docs)).Rows(func(row ui.ListRow) {
						path := p.docs[row.Index].path
						listText(row, filepath.Base(path)).Tooltip(path)
					}).RowWidth(scaledFont(c, w))
				})
			})
		case 3:
			pane(c, "调整后端口顺序（可拖动）", nil, func() { a.portList(c, p, d, true) })
		}
	}).Fill().SplitLimits(ui.SplitLimits{FirstMin: 110, SecondMin: 110}).SplitReset(50)
}

func (a *App) portList(c *ui.Context, p *page, d *document, right bool) {
	state := &p.rows
	if right {
		state = &p.right
	}
	n := 0
	var w float32
	if d != nil {
		n = len(d.scan.Names)
		w = d.width
	}
	name := func(i int) string {
		row := i
		if right {
			row = d.order[i]
		}
		return d.scan.Names[row]
	}
	state.Label = name
	if right && d != nil && !p.busy {
		state.Reorder = func(rows []int, to int) { d.order = moveRows(d.order, rows, to) }
	} else {
		state.Reorder = nil
	}
	listPane(c.Key(d), n == 0, func() ui.Element {
		return ui.List(c, state, n).Rows(func(row ui.ListRow) { listText(row, name(row.Index)) }).RowWidth(scaledFont(c, w)).Disabled(p.busy)
	})
}

func (a *App) journal(c *ui.Context, p *page) {
	ui.Column(c).Fill().Padding(4).Children(func() {
		surfaceCard(ui.Column(c)).Fill().Padding(8, 12).Gap(6).Background(ui.Hex("#000000")).Children(func() {
			sectionTitle(c, "状态日志").TextColor(ui.Hex("#ffffff"))
			scrollPane(c, func() ui.Element {
				return ui.List(c, &p.logList, len(p.logs), func(i int) {
					ui.Text(c, p.logs[i]).NoWrap().Padding(2, 8).FontSize(scaledFont(c, 13)).TextColor(ui.Hex("#ffffff"))
				}).RowWidth(scaledFont(c, p.logWidth)).PaddingBottom(theme.ScrollbarStyle.TrackWidth).PaddingRight(theme.ScrollbarStyle.TrackWidth)
			})
		})
	})
}
