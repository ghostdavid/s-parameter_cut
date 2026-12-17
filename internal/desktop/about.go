package desktop

import (
	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"snp_ports_modify_go/internal/components"
)

const aboutTitle = "关于"

func (a *App) showAbout() {
	body := "软件版本：v" + mygo.App.Version() + "\n以下是许可证和第三方调用声明\n\n" + a.licenses
	var win *mygo.Window
	closeWindow := func() { win.Close() }
	win = mygo.NewWindow(mygo.WindowOptions{
		Title: aboutTitle, Parent: a.win, Modal: true, SkipTaskbar: true,
		Width: 560, Height: 520, MinWidth: 420, MinHeight: 280,
		Content: ui.View(func() {
			a.settings.ApplyTheme()
			ui.Shortcut(0, ui.KeyEscape, closeWindow)
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(18), s.Gap(12)).Children(func() {
				components.ScrollPane(func() ui.Element {
					text := ui.TextAreaBase(ui.NewSignal(body))
					text.SetTextSelection(0, 0)
					return text.Label("许可证和第三方调用声明").ReadOnly(true).Style(s.FontSize(components.ScaledFont(13)))
				})
				components.PrimaryButton("关闭").Style(s.Width(s.Fill)).AutoFocus().OnClick(closeWindow)
			})
		}),
	})
}
