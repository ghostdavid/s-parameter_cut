package reorder

import (
	"snp_ports_modify_go/internal/cadence"
	ts "snp_ports_modify_go/internal/touchstone"
	"snp_ports_modify_go/internal/workspace"
)

const title = "端口顺序调整"

type page struct {
	*workspace.Session
	docs             []*document
	inputs           []string
	selected         int
	left             float32
	priority, fields string
	options          func() cadence.Options
}

func New(session *workspace.Session, options func() cadence.Options) workspace.Page {
	return &page{Session: session, left: 50, priority: "器件名", fields: "BGA,DIE", options: options}
}
func (p *page) Title() string { return title }
func (p *page) currentPath() string {
	if d := p.current(); d != nil {
		return d.scan.Path
	}
	return ""
}

type document struct {
	scan  *ts.Scan
	order []int
	width float32
}

func (p *page) current() *document {
	if p.selected < 0 || p.selected >= len(p.docs) {
		return nil
	}
	return p.docs[p.selected]
}
func (p *page) paths() []string {
	paths := make([]string, len(p.docs))
	for i, d := range p.docs {
		paths[i] = d.scan.Path
	}
	return paths
}
