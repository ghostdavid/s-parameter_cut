package workspace

import (
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"snp_ports_modify_go/internal/components"
)

func defaultLogHeight() float32 {
	title := ui.ShapeText("状态日志 Ag", s.Of(s.FontSize(components.ScaledFont(16)), s.FontWeight(600)), 0)
	line := ui.ShapeText("命令 Ag", s.FontSize(components.ScaledFont(13)), 0)
	return 8 + 2 + 16 + 6 + title.Height + 3*(line.Height+4) + components.Theme.ScrollbarStyle.TrackWidth
}

func (p *Session) Frame(title string, toolbar, notice, content func()) {
	ui.Dynamic(func() {
		p.revision.Get()
		components.PageSurface(ui.Column().Key(title), title).Style(s.Gap(6)).Children(func() {
			components.SurfaceCard(ui.Column()).Style(s.Width(s.Fill), s.Padding(10, 12), s.Gap(6)).Children(toolbar)
			if notice != nil {
				notice()
			}
			reset := defaultLogHeight()
			logHeight := p.logHeight
			if p.logAuto {
				logHeight = reset
			}
			height := ui.NewSignal(logHeight)
			split := ui.SplitVertical(height, content, p.journal).Second().Limits(ui.SplitLimits{FirstMin: 90, SecondMin: components.ScaledFont(78)}).Reset(reset)
			split.OnChange(func() {
				p.logHeight = height.Get()
				p.logAuto = false
			})
			split.Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0))
		})
	})
}

type logLine struct {
	id    int
	text  string
	width float32
}

const maxLogLines = 4096

func (p *Session) Log(s string) {
	for line := range strings.SplitSeq(strings.ReplaceAll(s, "\r\n", "\n"), "\n") {
		if len(p.logs) == maxLogLines {
			p.logs = slices.Clone(p.logs[maxLogLines/8:])
			p.logWidth = 0
			for _, row := range p.logs {
				p.logWidth = max(p.logWidth, row.width)
			}
		}
		p.logSeq++
		width := components.LineWidth(line)
		p.logs = append(p.logs, logLine{p.logSeq, strings.Clone(line), width})
		p.logWidth = max(p.logWidth, width)
	}
	p.logRevision.Update(func(n int) int { return n + 1 })
}
func (p *Session) journal() {
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(4)).Children(func() {
		components.SurfaceCard(ui.Column()).Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(8, 12), s.Gap(6), s.Background(s.Hex("#000000"))).Children(func() {
			components.SectionTitle("状态日志").Style(s.TextColor(s.Hex("#ffffff")))
			components.ScrollPane(func() ui.Element {
				rows := func() []logLine { p.logRevision.Get(); return p.logs }
				width := func() float64 { p.logRevision.Get(); return float64(components.ScaledFont(p.logWidth)) }
				return ui.List(rows, func(line logLine) int { return line.id }, func(line logLine, _ ui.ListRow) {
					ui.Text(line.text).Style(s.NoWrap(true), s.Padding(2, 8), s.FontSize(components.ScaledFont(13)), s.TextColor(s.Hex("#ffffff")))
				}).FollowEnd().RowWidth(width).Style(s.Padding(0, components.Theme.ScrollbarStyle.TrackWidth, components.Theme.ScrollbarStyle.TrackWidth, 0)).Element
			})
		})
	})
}
