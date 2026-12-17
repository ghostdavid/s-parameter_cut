package desktop

import (
	"cmp"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"snp_ports_modify_go/internal/modules/batchcut"
	"snp_ports_modify_go/internal/modules/conversion"
	"snp_ports_modify_go/internal/modules/freecut"
	"snp_ports_modify_go/internal/modules/reorder"
	"snp_ports_modify_go/internal/settings"
	"snp_ports_modify_go/internal/workers"
	"snp_ports_modify_go/internal/workspace"
)

const Title = "S参数端口裁切"

type App struct {
	win                  *mygo.Window
	titleIcon            *ui.SVG
	tab                  *ui.Signal[int]
	pages                []workspace.Page
	aboutLabel, licenses string
	settings             *settings.State
	pool                 *workers.Pool
	closing              bool
}

func New(author, licenses string) *App {
	s := settings.New()
	a := &App{tab: ui.NewSignal(0), aboutLabel: cmp.Or(author, aboutTitle), licenses: licenses, settings: s, pool: workers.New(s.Threads())}
	svc := &workspace.Services{Window: func() *mygo.Window { return a.win }, Pool: a.pool}
	a.pages = []workspace.Page{
		conversion.New(svc.NewSession()),
		batchcut.New(svc.NewSession(), s.Cadence),
		freecut.New(svc.NewSession(), s.Cadence),
		reorder.New(svc.NewSession(), s.Cadence),
	}
	return a
}
