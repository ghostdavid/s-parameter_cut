package conversion

import (
	"slices"

	ts "snp_ports_modify_go/internal/touchstone"
	"snp_ports_modify_go/internal/workspace"
)

const title = "端口注释转换"

type page struct {
	*workspace.Session
	docs          []*document
	selected      int
	left          float32
	clean, verify bool
}

func New(session *workspace.Session) workspace.Page {
	return &page{Session: session, left: 50, clean: true}
}
func (p *page) Title() string { return title }
func (p *page) currentPath() string {
	if d := p.current(); d != nil {
		return d.path
	}
	return ""
}

type document struct {
	path    string
	preview *ts.Preview
	draft   string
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
		paths[i] = d.path
	}
	return paths
}
func (p *page) hasWork() bool {
	return slices.ContainsFunc(p.docs, func(d *document) bool { return d.preview.Mode != ts.NoChange })
}
