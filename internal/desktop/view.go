package desktop

import (
	"fmt"
	"path/filepath"
	"slices"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"snp_ports_modify_go/internal/jobs"
	ts "snp_ports_modify_go/internal/touchstone"
)

const windowBackground = "#f2f5f6"

var theme = func() *ui.Theme {
	t := *ui.LightTheme()
	t.Font = "Microsoft YaHei UI"
	t.FontSize = 14
	t.Background = s.Hex(windowBackground)
	t.Surface = s.Hex("#ffffff")
	t.SurfaceHover = s.Hex("#e8eff1")
	t.SurfacePressed = s.Hex("#d6e4e8")
	t.Text = s.Hex("#192f37")
	t.TextMuted = s.Hex("#546b73")
	t.Accent = s.Hex("#14647a")
	t.AccentHover = s.Hex("#10596c")
	t.AccentPressed = s.Hex("#0e4858")
	t.Selection = s.RGBA(20, 100, 122, 0.22)
	t.Focus = t.Accent
	t.Border = s.Hex("#c4d1d5")
	t.ScrollbarStyle = ui.ScrollbarStyle{TrackWidth: 10, ThumbWidth: 7, Track: s.Hex("#dce4e6"), Thumb: s.Hex("#82989e"), Square: true}
	return &t
}()

func (a *App) applyTheme() {
	c := ui.Current()
	t := *theme
	t.FontSize *= float32(a.settings.fontPercent / 100)
	c.SetTheme(&t)
}

func scaledFont(size float32) float32 {
	c := ui.Current()
	return size * c.Theme().FontSize / theme.FontSize
}

func defaultLogHeight() float32 {
	title := ui.ShapeText("状态日志 Ag", s.Of(s.FontSize(scaledFont(16)), s.FontWeight(600)), 0)
	line := ui.ShapeText("命令 Ag", s.FontSize(scaledFont(13)), 0)
	return 8 + 2 + 16 + 6 + title.Height + 3*(line.Height+4) + theme.ScrollbarStyle.TrackWidth
}

func (a *App) View() {
	a.applyTheme()
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(theme.Background)).Children(func() {
		a.titleBar()
		a.workspace()
	})
}

func (a *App) titleBar() {
	controls := ui.Current().TitleBar()
	ui.Row().DragWindow().Style(
		s.Width(s.Fill), s.Align(s.Center), s.Gap(6), s.NoShrink(true),
		s.Dynamic(func() s.Attr {
			bar := controls.Get()
			return s.Of(s.MinHeight(max(bar.Height, titleBarHeight)), s.Padding(0, bar.Right+14, 0, bar.Left+15))
		}),
	).Children(func() {
		ui.Image(a.titleIcon).Style(s.Width(24), s.Height(24), s.NoShrink(true))
		ui.Text(Title).Style(s.FontWeight(600), s.SingleLine(true), s.MinWidth(0))
	})
}

func (a *App) workspace() {
	ui.Column().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0), s.Padding(0, 18, 14), s.Gap(8)).Children(func() {
		tabs := ui.TabsBase(a.tab)
		tabs.List.Style(s.Width(s.Fill), s.Gap(4), s.BorderWidth(0, 0, 1, 0), s.BorderColor(theme.Border)).Children(func() {
			for i, label := range workTabs {
				a.tabLabel(tabs, i, label)
			}
			ui.Box().Style(s.Grow(1))
			a.tabLabel(tabs, len(workTabs), "设置")
		})
		ui.Dynamic(func() {
			tab := a.tab.Get()
			if tab == len(workTabs) {
				a.settingsView()
				return
			}
			p := a.pages[tab]
			p.revision.Get()
			pageSurface(ui.Column().Key(tab), workTabs[tab]).Style(s.Gap(6)).Children(func() {
				surfaceCard(ui.Column()).Style(s.Width(s.Fill), s.Padding(10, 12), s.Gap(6)).Children(func() { a.toolbar(p) })
				if d := p.current(); d != nil && p.id == 0 {
					ui.Text(d.preview.Note).Style(s.Width(s.Fill), s.Padding(4, 10), s.Radius(6), s.Background(theme.SurfaceHover), s.FontSize(scaledFont(12)), s.TextColor(s.Hex("#744916")), s.MaxLines(2)).Tooltip(d.preview.Note)
				}
				reset := defaultLogHeight()
				logHeight := p.logHeight
				if p.logAuto {
					logHeight = reset
				}
				height := ui.NewSignal(logHeight)
				split := ui.SplitVertical(height, func() { a.content(p) }, func() { a.journal(p) }).Second().Limits(ui.SplitLimits{FirstMin: 90, SecondMin: scaledFont(78)}).Reset(reset)
				split.OnChange(func() {
					p.logHeight = height.Get()
					p.logAuto = false
				})
				split.Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0))
			})
		})
		ui.Row().Style(s.Width(s.Fill), s.Gap(12), s.Align(s.Center)).Children(func() {
			ui.Box().Style(s.Grow(1))
			secondaryButton(a.aboutLabel).Tooltip(aboutTitle).OnClick(a.showAbout)
		})
	})
}

func pageSurface(root ui.Element, title string) ui.Element {
	return root.Role(ui.RoleTabPanel).Label(title).Style(s.Grow(1), s.MinHeight(0), s.Width(s.Fill))
}

func surfaceCard(e ui.Element) ui.Element {
	return e.Style(s.Background(theme.Surface), s.BorderWidth(1), s.BorderColor(theme.Border), s.Radius(9), s.Shadow(s.BoxShadow{Y: 2, Blur: 6, Color: s.RGBA(24, 48, 56, 0.10)}))
}

func secondaryButton(label string) ui.Element {
	return ui.Button(label).Style(s.Padding(5, 11))
}

func primaryButton(label string) ui.Element {
	return ui.PrimaryButton(label).Style(s.Padding(6, 12), s.FontWeight(600))
}

func action(title string, disabled bool, fn func()) {
	secondaryButton(title).Disabled(disabled).OnClick(fn)
}

func (a *App) tabLabel(tabs *ui.TabsParts, i int, label string) {
	tabs.Tab().Label(label).Style(
		s.Padding(6, 10, 8), s.Radius(5), s.TextColor(theme.TextMuted),
		s.Pressed(s.Background(theme.SurfacePressed)),
		s.Hover(s.Background(theme.SurfaceHover), s.TextColor(theme.Text)),
		s.Dynamic(func() s.Attr {
			if a.tab.Get() == i {
				return s.Of(s.FontWeight(600), s.TextColor(theme.Text))
			}
			return s.Attr{}
		}),
	).Children(func() {
		ui.Text(label).Style(s.SingleLine(true))
		ui.Show(func() bool { return a.tab.Get() == i }, func() {
			ui.Box().Style(s.Position(s.Absolute), s.Left(10), s.Right(10), s.Bottom(1), s.Height(2), s.Radius(1), s.Background(theme.Accent)).IgnoreInput(true)
		})
	})
}

func (a *App) toolbar(p *page) {
	ui.Row().Style(s.Justify(s.Start), s.Gap(8), s.Align(s.Center)).Children(func() {
		action(loadSParams, p.busy, func() { a.chooseFiles(p) })
		switch p.id {
		case 0, 3:
			choice := ui.NewSignal(p.choice)
			ui.Select(choice, p.choices).OnChange(func() {
				p.choice = choice.Get()
				p.selected = slices.Index(p.choices, p.choice)
				p.resetLists()
			}).Style(s.Grow(1), s.MinWidth(60)).Label("当前文件").Disabled(len(p.choices) == 0 || p.busy)
		case 1:
			action("加载 CSV", p.busy, func() { a.openCSV(p) })
			action("保存检索关键词", p.busy, func() { a.saveCSV(p) })
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
				ui.Text("1、同一行命中的端口裁切到同一份 S 参数文件，不同行分别生成独立文件。").Style(s.FontSize(scaledFont(12)), s.TextColor(theme.TextMuted))
				ui.Text("2、关键词默认匹配全名；包含匹配请在前后加通配符 *，如 *TX*。").Style(s.FontSize(scaledFont(12)), s.TextColor(theme.TextMuted))
			})
		case 2:
			if d := p.current(); d != nil {
				ui.Text(filepath.Base(d.path)).Style(s.MaxLines(1), s.MinWidth(0)).Tooltip(d.path)
			}
		}
	})
	if p.id == 0 {
		ui.Row().Style(s.Justify(s.Start), s.Gap(16), s.Align(s.Center)).Children(func() {
			primaryButton("开始转换").Disabled(p.busy || !p.hasWork()).OnClick(func() { a.convert(p) })
			verify := ui.NewSignal(p.verify)
			ui.Checkbox(verify, "核验首频点（只读）").OnChange(func() {
				p.verify = verify.Get()
				a.load(p, p.paths(), true)
			}).Disabled(p.busy || len(p.docs) != 1)
			clean := ui.NewSignal(p.clean)
			ui.Checkbox(clean, "清理数据段无用注释").OnChange(func() {
				p.clean = clean.Get()
				if len(p.docs) > 0 {
					a.load(p, p.paths(), true)
				}
			}).Disabled(p.busy)
		})
		return
	}
	ui.Row().Style(s.Justify(s.Start), s.Gap(8), s.Align(s.Center)).Children(func() {
		run := [...]string{"开始运行", "裁切", "开始调整"}[p.id-1]
		primaryButton(run).Disabled(p.busy || !p.hasWork()).OnClick(func() { a.run(p) })
		if p.id == 1 || p.id == 2 {
			hit, miss := "命中端口", "未命中端口"
			if p.id == 2 {
				hit, miss = "选中端口", "未选中端口"
			}
			ui.Text(hit)
			hitValue := ui.NewSignal(p.hit)
			ui.Select(hitValue, jobs.States).OnChange(func() { p.hit = hitValue.Get() }).Style(s.Width(scaledFont(108))).Label(hit + "属性").Disabled(p.busy)
			ui.Text(miss)
			missValue := ui.NewSignal(p.miss)
			ui.Select(missValue, jobs.States).OnChange(func() { p.miss = missValue.Get() }).Style(s.Width(scaledFont(108))).Label(miss + "属性").Disabled(p.busy)
		} else {
			ui.Text("排序优先")
			priority := ui.NewSignal(p.priority)
			ui.Select(priority, []string{"器件名", "网络名"}).OnChange(func() {
				p.priority = priority.Get()
				a.sort(p)
			}).Style(s.Width(scaledFont(96))).Disabled(p.busy)
			ui.Text("器件字段")
			fields := ui.NewSignal(p.fields)
			ui.TextInput(fields).OnSubmit(func() {
				a.sort(p)
			}).OnChange(func() { p.fields = fields.Get() }).
				Style(s.Width(scaledFont(144))).Label("器件字段").Disabled(p.busy)
			action("应用", p.busy, func() { a.sort(p) })
		}
	})
}

func sectionTitle(title string) ui.Element {
	return ui.Text(title).Style(s.FontSize(scaledFont(16)), s.FontWeight(600), s.MaxLines(1))
}

func pane(title string, header, body func()) {
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(4)).Children(func() {
		surfaceCard(ui.Column()).Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(8, 12), s.Gap(6)).Children(func() {
			ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
				sectionTitle(title).Style(s.MinWidth(0), s.Grow(1))
				if header != nil {
					header()
				}
			})
			body()
		})
	})
}

func listPane(empty bool, content func() ui.Element) {
	frame := scrollPane(content)
	if empty {
		frame.Children(func() {
			ui.Column().Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Right(theme.ScrollbarStyle.TrackWidth), s.Bottom(theme.ScrollbarStyle.TrackWidth), s.Align(s.Center), s.Justify(s.Center), s.Padding(6)).IgnoreInput(true).Children(func() {
				ui.Text("点击「加载 S 参数」选择文件").Style(s.TextColor(theme.TextMuted), s.FontSize(scaledFont(12)))
			})
		})
	}
}

func listText(row ui.ListRow, value string) ui.Element {
	return ui.Text(value).Style(s.Width(s.Fill), s.NoWrap(true), s.Padding(5, 8), s.Radius(4), s.Dynamic(func() s.Attr {
		if row.Selected() {
			return s.Attr{}
		}
		return s.Hover(s.Background(theme.SurfaceHover))
	}))
}

const scrollbarHideDelay = 1200 * time.Millisecond

func scrollPane(content func() ui.Element) ui.Element {
	c := ui.Current()
	keep := ui.NewSignal(false)
	var cancel func()
	frame := ui.Column().Style(s.Grow(1), s.MinHeight(0), s.MinWidth(0), s.Width(s.Fill), s.Overflow(s.Clip))
	frame.OnHover(func(hovered bool) {
		if cancel != nil {
			cancel()
			cancel = nil
		}
		if hovered {
			keep.Set(true)
			return
		}
		cancel = c.After(scrollbarHideDelay, func() { keep.Set(false) })
	})
	ui.OnCleanup(func() {
		if cancel != nil {
			cancel()
		}
	})
	return frame.Children(func() {
		el := content().Style(s.Grow(1), s.MinHeight(0), s.Width(s.Fill))
		ui.Effect(func() { el.KeepScrollbars(keep.Get()) })
	})
}

func area(key any, value, label string, read bool, set func(string)) {
	text := ui.NewSignal(value)
	scrollPane(func() ui.Element {
		area := ui.TextAreaBase(text).Placeholder("加载文件后查看" + label).Label(label).ReadOnly(read)
		if set != nil {
			area.OnChange(func() { set(text.Get()) })
		}
		return area.Style(s.NoWrap(true))
	}).Key(key)
}

func (a *App) content(p *page) {
	d := p.current()
	if p.id == 2 {
		pane("端口注释", func() {
			ui.Text(func() string { return fmt.Sprintf("已选 %d 行 · Ctrl 多选 / Shift 连选", p.chosen.Len()) }).Style(s.TextColor(theme.TextMuted), s.FontSize(scaledFont(12)))
		}, func() { freePorts(p, d) })
		return
	}
	left := ui.NewSignal(p.left)
	split := ui.SplitPercent(left, func() {
		switch p.id {
		case 0:
			pane("原始注释（只读）", nil, func() {
				v := ""
				if d != nil {
					v = d.preview.Original
				}
				area(d, v, "原始注释", true, nil)
			})
		case 1:
			pane("检索关键词", func() {
				matchCase := ui.NewSignal(p.matchCase)
				ui.Checkbox(matchCase, "区分大小写").OnChange(func() { p.matchCase = matchCase.Get() }).Disabled(p.busy)
			}, func() {
				keywords := ui.NewSignal(p.keywords)
				scrollPane(func() ui.Element {
					return ui.TextAreaBase(keywords).Placeholder("每行一组，例如 *TX*,*RX*").Label("检索关键词").ReadOnly(p.busy).OnChange(func() { p.keywords = keywords.Get() }).Style(s.NoWrap(true))
				})
				if p.csv != "" {
					ui.Text(p.csv).Style(s.MaxLines(1), s.FontSize(scaledFont(12)), s.TextColor(theme.TextMuted)).Tooltip(p.csv)
				}
			})
		case 3:
			pane("原始端口顺序", nil, func() { a.portList(p, d, false) })
		}
	}, func() {
		switch p.id {
		case 0:
			editable := d != nil && d.preview.Mode == ts.Convert
			caption := "处理结果（只读）"
			if editable {
				caption = "Cadence 主表（可编辑）"
			}
			pane(caption, nil, func() {
				v := ""
				var set func(string)
				if d != nil {
					v = d.draft
					set = func(text string) { d.draft = text }
				}
				area(d, v, "处理结果", p.busy || !editable, set)
			})
		case 1:
			pane("已选 S 参数文件", func() {
				ui.Textf("%d 个", len(p.docs)).Style(s.FontSize(scaledFont(12)), s.TextColor(theme.TextMuted))
			}, func() {
				var w float32
				for _, v := range p.docs {
					w = max(w, lineWidth(filepath.Base(v.path)))
				}
				listPane(len(p.docs) == 0, func() ui.Element {
					return ui.List(p.docs, func(d *document) string { return d.path }, func(d *document, row ui.ListRow) {
						listText(row, filepath.Base(d.path)).Tooltip(d.path)
					}).RowWidth(scaledFont(w)).Element
				})
			})
		case 3:
			pane("调整后端口顺序（可拖动）", nil, func() { a.portList(p, d, true) })
		}
	}).Limits(ui.SplitLimits{FirstMin: 110, SecondMin: 110}).Reset(50)
	split.OnChange(func() { p.left = left.Get() })
	split.Style(s.Width(s.Fill), s.Height(s.Fill))
}

func (a *App) portList(p *page, d *document, right bool) {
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
	listPane(len(items) == 0, func() ui.Element {
		list := ui.List(items, func(row int) int { return row }, func(row int, r ui.ListRow) {
			listText(r, d.scan.Names[row])
		}).RowLabel(func(row int) string { return d.scan.Names[row] }).RowWidth(scaledFont(w))
		if right && d != nil && !p.busy {
			list.Reorder(func(rows []int, to int) {
				d.order = moveRows(d.order, rows, to)
				p.refresh()
			})
		}
		return list.Disabled(p.busy)
	})
}

func (a *App) journal(p *page) {
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(4)).Children(func() {
		surfaceCard(ui.Column()).Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(8, 12), s.Gap(6), s.Background(s.Hex("#000000"))).Children(func() {
			sectionTitle("状态日志").Style(s.TextColor(s.Hex("#ffffff")))
			scrollPane(func() ui.Element {
				rows := func() []logLine { p.logRevision.Get(); return p.logs }
				width := func() float64 { p.logRevision.Get(); return float64(scaledFont(p.logWidth)) }
				return ui.List(rows, func(line logLine) int { return line.id }, func(line logLine, _ ui.ListRow) {
					ui.Text(line.text).Style(s.NoWrap(true), s.Padding(2, 8), s.FontSize(scaledFont(13)), s.TextColor(s.Hex("#ffffff")))
				}).FollowEnd().RowWidth(width).Style(s.Padding(0, theme.ScrollbarStyle.TrackWidth, theme.ScrollbarStyle.TrackWidth, 0)).Element
			})
		})
	})
}
