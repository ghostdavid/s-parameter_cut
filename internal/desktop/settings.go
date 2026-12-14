package desktop

import (
	"path/filepath"
	"runtime"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"snp_ports_modify_go/internal/cadence"
)

type settings struct {
	cadence.Options
	threads, maxThreads, autoThreads int
	fontPercent                      float64
}

func defaultSettings() settings {
	maximum := runtime.NumCPU()
	auto := min(maximum, runtime.GOMAXPROCS(0))
	return settings{Options: cadence.Options{Exe: cadence.DefaultExe(), AutoClose: true}, threads: auto, maxThreads: maximum, autoThreads: auto, fontPercent: 100}
}

func (a *App) chooseExe() {
	s := &a.settings
	dir := ""
	if filepath.IsAbs(s.Exe) {
		dir = filepath.Dir(s.Exe)
	}
	paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{Parent: a.win, Title: "选择 Cadence 执行程序", DefaultPath: dir, Filters: []mygo.FileFilter{{Name: "应用程序", Extensions: []string{"exe"}}}})
	if err != nil {
		a.notify("无法选择执行程序", err.Error())
	} else if len(paths) == 1 {
		s.Exe = paths[0]
	}
}

func (a *App) chooseEntryDir(current string) {
	paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{Parent: a.win, Title: "选择 Python 入口文件释放目录", Directory: true, DefaultPath: current})
	if err == nil && len(paths) == 1 {
		dir := filepath.Clean(paths[0])
		if err = cadence.CheckEntryDir(dir); err == nil {
			a.settings.EntryDir = dir
		}
	}
	if err != nil {
		a.notify("无法选择入口目录", err.Error())
	}
}

func (a *App) setThreads(n int) {
	s := &a.settings
	s.threads = max(1, min(n, s.maxThreads))
	a.pool.resize(s.threads)
}

func (a *App) settingsView() {
	s := &a.settings
	scrollPane(func() ui.Element {
		return pageSurface(ui.ScrollView(), "设置").Style(style.Padding(12), style.Gap(12)).Children(func() {
			surfaceCard(ui.Column()).Style(style.Width(style.Fill), style.Padding(16), style.Gap(10)).Children(func() {
				ui.Text("Cadence 执行环境").Style(style.FontSize(scaledFont(16)), style.FontWeight(600))
				exe := ui.NewSignal(s.Exe)
				ui.Row().Style(style.Gap(8), style.Align(style.Center)).Children(func() {
					action("选择 Cadence 执行程序", false, func() {
						a.chooseExe()
						exe.Set(s.Exe)
					})
					ui.TextInput(exe).Placeholder("选择或输入 Cadence EXE 路径").OnChange(func() { s.Exe = exe.Get() }).Style(style.Grow(1), style.MinWidth(0)).Label("Cadence 程序路径")
				})
				ui.Text(`软件自动识别本机Cadence执行程序路径，如果识别有误请手动指定。通常在安装盘符的 \Cadence\Sigrity+版本号\tools\bin 目录下`).Style(style.FontSize(scaledFont(12)), style.TextColor(theme.TextMuted))
				entryDir := ui.NewSignal(s.EntryDir)
				ui.Dynamic(func() {
					dir := entryDir.Get()
					if dir == "" {
						dir, _ = cadence.DefaultEntryDir()
					}
					ui.Row().Style(style.Gap(8), style.Align(style.Center)).Children(func() {
						ui.Text("Python 入口目录").Style(style.SingleLine(true), style.TextColor(theme.TextMuted))
						label, tip := dir, "选择目录"
						if dir == "" {
							label = "默认目录不可用，点击选择目录"
						} else {
							tip = cadence.EntryPath(dir)
						}
						secondaryButton(label).Style(style.Grow(1), style.MinWidth(0), style.Justify(style.Start)).Tooltip(tip).OnClick(func() {
							a.chooseEntryDir(dir)
							entryDir.Set(s.EntryDir)
						})
						secondaryButton("恢复默认目录").Disabled(func() bool { return entryDir.Get() == "" }).OnClick(func() {
							s.EntryDir = ""
							entryDir.Set("")
						})
					})
				})
			})
			surfaceCard(ui.Column()).Style(style.Width(style.Fill), style.Padding(16), style.Gap(10)).Children(func() {
				ui.Text("界面").Style(style.FontSize(scaledFont(16)), style.FontWeight(600))
				fontPercent := ui.NewSignal(s.fontPercent)
				ui.Row().Style(style.Gap(10), style.Align(style.Center)).Children(func() {
					ui.Text("全局字体缩放")
					ui.NumberInput(fontPercent, 50, 200, 10).Label("全局字体缩放百分比").OnChange(func() {
						s.fontPercent = fontPercent.Get()
						a.applyTheme()
					})
					ui.Text("%")
					secondaryButton("恢复 100%").Disabled(func() bool { return fontPercent.Get() == 100 }).OnClick(func() {
						s.fontPercent = 100
						fontPercent.Set(100)
						a.applyTheme()
					})
				})
				ui.Text("缩放应用于所有工作页、设置和关于弹窗。").Style(style.FontSize(scaledFont(12)), style.TextColor(theme.TextMuted))
			})
			surfaceCard(ui.Column()).Style(style.Width(style.Fill), style.Padding(16), style.Gap(10)).Children(func() {
				ui.Text("运行与性能").Style(style.FontSize(scaledFont(16)), style.FontWeight(600))
				ui.Text("开发调试").Style(style.FontSize(scaledFont(12)), style.TextColor(theme.TextMuted))
				showGUI := ui.NewSignal(s.ShowGUI)
				autoClose := ui.NewSignal(s.AutoClose)
				ui.Row().Style(style.Gap(16)).Children(func() {
					ui.Checkbox(showGUI, "显示 GUI").OnChange(func() { s.ShowGUI = showGUI.Get() })
					ui.Checkbox(autoClose, "自动关闭 GUI").OnChange(func() { s.AutoClose = autoClose.Get() }).Disabled(func() bool { return !showGUI.Get() })
				})
				ui.Text("本地读取与计算").Style(style.FontSize(scaledFont(12)), style.TextColor(theme.TextMuted))
				threads := ui.NewSignal(float64(s.threads))
				ui.Row().Style(style.Gap(10), style.Align(style.Center)).Children(func() {
					ui.Text("线程数")
					ui.NumberInput(threads, 1, float64(s.maxThreads), 1).Label("读取与计算线程数").OnChange(func() { a.setThreads(int(threads.Get())) })
					ui.Textf("自动：%d　最大：%d", s.autoThreads, s.maxThreads).Style(style.TextColor(theme.TextMuted))
					secondaryButton("恢复自动").Disabled(func() bool { return threads.Get() == float64(s.autoThreads) }).OnClick(func() {
						a.setThreads(s.autoThreads)
						threads.Set(float64(s.threads))
					})
				})
			})
		})
	})
}
