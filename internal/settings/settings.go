package settings

import (
	"path/filepath"
	"runtime"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"snp_ports_modify_go/internal/cadence"
	"snp_ports_modify_go/internal/components"
	"snp_ports_modify_go/internal/workers"
)

type State struct {
	options                          cadence.Options
	threads, maxThreads, autoThreads int
	fontPercent                      float64
}

func New() *State {
	maximum := runtime.NumCPU()
	auto := min(maximum, runtime.GOMAXPROCS(0))
	return &State{options: cadence.Options{Exe: cadence.DefaultExe(), AutoClose: true}, threads: auto, maxThreads: maximum, autoThreads: auto, fontPercent: 100}
}

func (s *State) Cadence() cadence.Options { return s.options }
func (s *State) Threads() int             { return s.threads }
func (s *State) ApplyTheme() {
	c := ui.Current()
	t := *components.Theme
	t.FontSize *= float32(s.fontPercent / 100)
	c.SetTheme(&t)
}

func (s *State) chooseExe(win *mygo.Window) {
	dir := ""
	if filepath.IsAbs(s.options.Exe) {
		dir = filepath.Dir(s.options.Exe)
	}
	paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{Parent: win, Title: "选择 Cadence 执行程序", DefaultPath: dir, Filters: []mygo.FileFilter{{Name: "应用程序", Extensions: []string{"exe"}}}})
	if err != nil {
		components.Notify(win, "无法选择执行程序", err.Error())
	} else if len(paths) == 1 {
		s.options.Exe = paths[0]
	}
}

func (s *State) chooseEntryDir(win *mygo.Window, current string) {
	paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{Parent: win, Title: "选择 Python 入口文件释放目录", Directory: true, DefaultPath: current})
	if err == nil && len(paths) == 1 {
		dir := filepath.Clean(paths[0])
		if err = cadence.CheckEntryDir(dir); err == nil {
			s.options.EntryDir = dir
		}
	}
	if err != nil {
		components.Notify(win, "无法选择入口目录", err.Error())
	}
}

func (s *State) setThreads(pool *workers.Pool, n int) {
	s.threads = max(1, min(n, s.maxThreads))
	pool.Resize(s.threads)
}

func (s *State) View(win *mygo.Window, pool *workers.Pool) {
	components.ScrollPane(func() ui.Element {
		return components.PageSurface(ui.ScrollView(), "设置").Style(style.Padding(12), style.Gap(12)).Children(func() {
			components.SurfaceCard(ui.Column()).Style(style.Width(style.Fill), style.Padding(16), style.Gap(10)).Children(func() {
				ui.Text("Cadence 执行环境").Style(style.FontSize(components.ScaledFont(16)), style.FontWeight(600))
				exe := ui.NewSignal(s.options.Exe)
				ui.Row().Style(style.Gap(8), style.Align(style.Center)).Children(func() {
					components.Action("选择 Cadence 执行程序", false, func() {
						s.chooseExe(win)
						exe.Set(s.options.Exe)
					})
					ui.TextInput(exe).Placeholder("选择或输入 Cadence EXE 路径").OnChange(func() { s.options.Exe = exe.Get() }).Style(style.Grow(1), style.MinWidth(0)).Label("Cadence 程序路径")
				})
				ui.Text(`软件自动识别本机Cadence执行程序路径，如果识别有误请手动指定。通常在安装盘符的 \Cadence\Sigrity+版本号\tools\bin 目录下`).Style(style.FontSize(components.ScaledFont(12)), style.TextColor(components.Theme.TextMuted))
				entryDir := ui.NewSignal(s.options.EntryDir)
				ui.Dynamic(func() {
					dir := entryDir.Get()
					if dir == "" {
						dir, _ = cadence.DefaultEntryDir()
					}
					ui.Row().Style(style.Gap(8), style.Align(style.Center)).Children(func() {
						ui.Text("Python 入口目录").Style(style.SingleLine(true), style.TextColor(components.Theme.TextMuted))
						label, tip := dir, "选择目录"
						if dir == "" {
							label = "默认目录不可用，点击选择目录"
						} else {
							tip = cadence.EntryPath(dir)
						}
						components.SecondaryButton(label).Style(style.Grow(1), style.MinWidth(0), style.Justify(style.Start)).Tooltip(tip).OnClick(func() {
							s.chooseEntryDir(win, dir)
							entryDir.Set(s.options.EntryDir)
						})
						components.SecondaryButton("恢复默认目录").Disabled(func() bool { return entryDir.Get() == "" }).OnClick(func() {
							s.options.EntryDir = ""
							entryDir.Set("")
						})
					})
				})
			})
			components.SurfaceCard(ui.Column()).Style(style.Width(style.Fill), style.Padding(16), style.Gap(10)).Children(func() {
				ui.Text("界面").Style(style.FontSize(components.ScaledFont(16)), style.FontWeight(600))
				fontPercent := ui.NewSignal(s.fontPercent)
				ui.Row().Style(style.Gap(10), style.Align(style.Center)).Children(func() {
					ui.Text("全局字体缩放")
					ui.NumberInput(fontPercent, 50, 200, 10).Label("全局字体缩放百分比").OnChange(func() {
						s.fontPercent = fontPercent.Get()
						s.ApplyTheme()
					})
					ui.Text("%")
					components.SecondaryButton("恢复 100%").Disabled(func() bool { return fontPercent.Get() == 100 }).OnClick(func() {
						s.fontPercent = 100
						fontPercent.Set(100)
						s.ApplyTheme()
					})
				})
				ui.Text("缩放应用于所有工作页、设置和关于弹窗。").Style(style.FontSize(components.ScaledFont(12)), style.TextColor(components.Theme.TextMuted))
			})
			components.SurfaceCard(ui.Column()).Style(style.Width(style.Fill), style.Padding(16), style.Gap(10)).Children(func() {
				ui.Text("运行与性能").Style(style.FontSize(components.ScaledFont(16)), style.FontWeight(600))
				ui.Text("开发调试").Style(style.FontSize(components.ScaledFont(12)), style.TextColor(components.Theme.TextMuted))
				showGUI := ui.NewSignal(s.options.ShowGUI)
				autoClose := ui.NewSignal(s.options.AutoClose)
				ui.Row().Style(style.Gap(16)).Children(func() {
					ui.Checkbox(showGUI, "显示 GUI").OnChange(func() { s.options.ShowGUI = showGUI.Get() })
					ui.Checkbox(autoClose, "自动关闭 GUI").OnChange(func() { s.options.AutoClose = autoClose.Get() }).Disabled(func() bool { return !showGUI.Get() })
				})
				ui.Text("本地读取与计算").Style(style.FontSize(components.ScaledFont(12)), style.TextColor(components.Theme.TextMuted))
				threads := ui.NewSignal(float64(s.threads))
				ui.Row().Style(style.Gap(10), style.Align(style.Center)).Children(func() {
					ui.Text("线程数")
					ui.NumberInput(threads, 1, float64(s.maxThreads), 1).Label("读取与计算线程数").OnChange(func() { s.setThreads(pool, int(threads.Get())) })
					ui.Textf("自动：%d　最大：%d", s.autoThreads, s.maxThreads).Style(style.TextColor(components.Theme.TextMuted))
					components.SecondaryButton("恢复自动").Disabled(func() bool { return threads.Get() == float64(s.autoThreads) }).OnClick(func() {
						s.setThreads(pool, s.autoThreads)
						threads.Set(float64(s.threads))
					})
				})
			})
		})
	})
}
