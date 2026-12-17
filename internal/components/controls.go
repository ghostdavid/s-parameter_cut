package components

import (
	"fmt"
	"path/filepath"
	"slices"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const WindowBackground = "#f2f5f6"

var Theme = func() *ui.Theme {
	t := *ui.LightTheme()
	t.Font = "Microsoft YaHei UI"
	t.FontSize = 14
	t.Background = s.Hex(WindowBackground)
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

func ScaledFont(size float32) float32 {
	c := ui.Current()
	return ui.Untrack(func() float32 { return size * c.Theme().FontSize / Theme.FontSize })
}

func PageSurface(root ui.Element, title string) ui.Element {
	return root.Role(ui.RoleTabPanel).Label(title).Style(s.Grow(1), s.MinHeight(0), s.Width(s.Fill))
}

func SurfaceCard(e ui.Element) ui.Element {
	return e.Style(s.Background(Theme.Surface), s.BorderWidth(1), s.BorderColor(Theme.Border), s.Radius(9), s.Shadow(s.BoxShadow{Y: 2, Blur: 6, Color: s.RGBA(24, 48, 56, 0.10)}))
}

func SecondaryButton(label string) ui.Element {
	return ui.Button(label).Style(s.Padding(5, 11))
}

func PrimaryButton(label string) ui.Element {
	return ui.PrimaryButton(label).Style(s.Padding(6, 12), s.FontWeight(600))
}

func Action(title string, disabled bool, fn func()) {
	SecondaryButton(title).Disabled(disabled).OnClick(fn)
}

func SectionTitle(title string) ui.Element {
	return ui.Text(title).Style(s.FontSize(ScaledFont(16)), s.FontWeight(600), s.MaxLines(1))
}

func Pane(title string, header, body func()) {
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(4)).Children(func() {
		SurfaceCard(ui.Column()).Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(8, 12), s.Gap(6)).Children(func() {
			ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
				SectionTitle(title).Style(s.MinWidth(0), s.Grow(1))
				if header != nil {
					header()
				}
			})
			body()
		})
	})
}

func ListPane(empty bool, content func() ui.Element) {
	frame := ScrollPane(content)
	if empty {
		frame.Children(func() {
			ui.Column().Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Right(Theme.ScrollbarStyle.TrackWidth), s.Bottom(Theme.ScrollbarStyle.TrackWidth), s.Align(s.Center), s.Justify(s.Center), s.Padding(6)).IgnoreInput(true).Children(func() {
				ui.Text("点击「加载 S 参数」选择文件").Style(s.TextColor(Theme.TextMuted), s.FontSize(ScaledFont(12)))
			})
		})
	}
}

func ListText(row ui.ListRow, value string) ui.Element {
	return ui.Text(value).Style(s.Width(s.Fill), s.NoWrap(true), s.Padding(5, 8), s.Radius(4), s.Dynamic(func() s.Attr {
		if row.Selected() {
			return s.Attr{}
		}
		return s.Hover(s.Background(Theme.SurfaceHover))
	}))
}

const scrollbarHideDelay = 1200 * time.Millisecond

func ScrollPane(content func() ui.Element) ui.Element {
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

func LineWidth(s string) float32 {
	var w float32 = 24
	for _, r := range s {
		if r < 128 {
			w += 9
		} else {
			w += 16
		}
	}
	return w
}

func FileChoice(paths []string, selected *int, busy bool, refresh func()) {
	labels := make([]string, len(paths))
	for i, path := range paths {
		labels[i] = fmt.Sprintf("%d. %s", i+1, filepath.Base(path))
	}
	value := ""
	if *selected >= 0 && *selected < len(labels) {
		value = labels[*selected]
	}
	choice := ui.NewSignal(value)
	ui.Select(choice, labels).OnChange(func() {
		*selected = slices.Index(labels, choice.Get())
		refresh()
	}).Style(s.Grow(1), s.MinWidth(60)).Label("当前文件").Disabled(len(labels) == 0 || busy)
}

func Split(width *float32, first, second func()) {
	left := ui.NewSignal(*width)
	split := ui.SplitPercent(left, first, second).Limits(ui.SplitLimits{FirstMin: 110, SecondMin: 110}).Reset(50)
	split.OnChange(func() { *width = left.Get() })
	split.Style(s.Width(s.Fill), s.Height(s.Fill))
}
