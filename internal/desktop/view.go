package desktop

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"snp_ports_modify_go/internal/components"
)

func (a *App) View() {
	a.settings.ApplyTheme()
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(components.Theme.Background)).Children(func() {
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
		tabs.List.Style(s.Width(s.Fill), s.Gap(4)).Children(func() {
			for i, page := range a.pages {
				a.tabLabel(tabs, i, page.Title())
			}
			ui.Box().Style(s.Grow(1))
			a.tabLabel(tabs, len(a.pages), "设置")
		})
		c := ui.Current()
		ui.Dynamic(func() {
			// Rebuild fixed-size controls when the global font scale changes.
			c.Theme()
			tab := a.tab.Get()
			if tab == len(a.pages) {
				a.settings.View(a.win, a.pool)
				return
			}
			a.pages[tab].View()
		})
		ui.Row().Style(s.Width(s.Fill), s.Gap(12), s.Align(s.Center)).Children(func() {
			ui.Box().Style(s.Grow(1))
			components.SecondaryButton(a.aboutLabel).Tooltip(aboutTitle).OnClick(a.showAbout)
		})
	})
}

func (a *App) tabLabel(tabs *ui.TabsParts, i int, label string) {
	tabs.Tab().Label(label).Style(
		s.Padding(6, 10, 8), s.Radius(5), s.TextColor(components.Theme.TextMuted),
		s.Pressed(s.Background(components.Theme.SurfacePressed)),
		s.Hover(s.Background(components.Theme.SurfaceHover), s.TextColor(components.Theme.Text)),
		s.Dynamic(func() s.Attr {
			if a.tab.Get() == i {
				return s.Of(s.FontWeight(600), s.TextColor(components.Theme.Text))
			}
			return s.Attr{}
		}),
	).Children(func() {
		ui.Text(label).Style(s.SingleLine(true))
		ui.Show(func() bool { return a.tab.Get() == i }, func() {
			ui.Box().Style(s.Position(s.Absolute), s.Left(10), s.Right(10), s.Bottom(1), s.Height(2), s.Radius(1), s.Background(components.Theme.Accent)).IgnoreInput(true)
		})
	})
}
