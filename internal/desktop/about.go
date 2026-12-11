package desktop

import (
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

const aboutTitle = "关于"

func (a *App) showAbout() {
	body := "软件版本：v" + mygo.App.Version() + "\n以下是许可证和第三方调用声明\n\n" +
		"端口批量裁切、端口自由切和端口顺序调整会调用本机安装的 Cadence Sigrity 及其 curvedb 接口。" +
		"Cadence Sigrity 不随本工具分发，使用这些功能需要相应的有效许可证。端口注释转换不调用 Cadence。\n\n" + a.licenses
	var win *mygo.Window
	closeWindow := func() { win.Close() }
	firstView := true
	win = mygo.NewWindow(mygo.WindowOptions{
		Title: aboutTitle, Parent: a.win, Modal: true, SkipTaskbar: true,
		Width: 560, Height: 520, MinWidth: 420, MinHeight: 280,
		Content: ui.View(func(c *ui.Context) {
			c.SetTheme(theme)
			c.OnWindowShortcut(0, ui.KeyEscape, closeWindow)
			ui.Column(c).Fill().Padding(18).Gap(12).Children(func() {
				ui.Row(c).AlignItems(ui.Center).Gap(10).Children(func() {
					a.productMark(c)
					ui.Column(c).MinWidth(0).Gap(3).Children(func() {
						ui.Text(c, shortTitle).FontSize(20).Bold()
						ui.Text(c, "项目许可证：CC BY-NC-SA 4.0").FontSize(12).TextColor(theme.TextMuted)
					})
				})
				text := ui.TextArea(c, &body).Label("许可证和第三方调用声明").ReadOnly(true).
					FillWidth().Grow(1).MinHeight(0).KeepScrollbars(true).Padding(10, 12).FontSize(13)
				if firstView {
					text.SetTextSelection(0, 0)
					firstView = false
				}
				primaryButton(c, "关闭").FillWidth().AutoFocus().OnClick(closeWindow)
			})
		}),
	})
}
