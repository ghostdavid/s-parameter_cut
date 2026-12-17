package freecut

import (
	"github.com/egoist/mygo/ui"
	"snp_ports_modify_go/internal/cadence"
	ts "snp_ports_modify_go/internal/touchstone"
	"snp_ports_modify_go/internal/workspace"
)

const title = "端口自由切"

type page struct {
	*workspace.Session
	doc       *document
	hit, miss string
	chosen    *ui.Set[int]
	anchor    int
	cursor    *ui.Signal[int]
	options   func() cadence.Options
}

func New(session *workspace.Session, options func() cadence.Options) workspace.Page {
	return &page{Session: session, hit: "Port", miss: "Open", chosen: ui.NewSet[int](), anchor: -1, cursor: ui.NewSignal(-1), options: options}
}
func (p *page) Title() string { return title }
func (p *page) currentPath() string {
	if p.doc != nil {
		return p.doc.scan.Path
	}
	return ""
}

type document struct {
	scan       *ts.Scan
	portLabels []string
	portWidths []float32
	portFont   float32
}
