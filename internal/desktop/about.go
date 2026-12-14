package desktop

import (
	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const aboutTitle = "关于"

func (a *App) showAbout() {
	body := "软件版本：v" + mygo.App.Version() + "\n以下是许可证和第三方调用声明\n\n" +
		"端口批量裁切、端口自由切和端口顺序调整会调用本机安装的 Cadence Sigrity 及其 curvedb 接口。" +
		"Cadence Sigrity 不随本工具分发，使用这些功能需要相应的有效许可证。端口注释转换不调用 Cadence。\n\n" + a.licenses
	var win *mygo.Window
	closeWindow := func() { win.Close() }
	win = mygo.NewWindow(mygo.WindowOptions{
		Title: aboutTitle, Parent: a.win, Modal: true, SkipTaskbar: true,
		Width: 560, Height: 520, MinWidth: 420, MinHeight: 280,
		Content: ui.View(func() {
			a.applyTheme()
			ui.Shortcut(0, ui.KeyEscape, closeWindow)
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(18), s.Gap(12)).Children(func() {
				scrollPane(func() ui.Element {
					text := ui.TextAreaBase(ui.NewSignal(body))
					text.SetTextSelection(0, 0)
					return text.Label("许可证和第三方调用声明").ReadOnly(true).Style(s.FontSize(scaledFont(13)))
				})
				primaryButton("关闭").Style(s.Width(s.Fill)).AutoFocus().OnClick(closeWindow)
			})
		}),
	})
}
