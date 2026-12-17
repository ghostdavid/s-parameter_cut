package batchcut

import (
	"snp_ports_modify_go/internal/cadence"
	"snp_ports_modify_go/internal/files"
	ts "snp_ports_modify_go/internal/touchstone"
	"snp_ports_modify_go/internal/workspace"
)

const title = "端口批量裁切"

type page struct {
	*workspace.Session
	docs                               []*ts.Scan
	inputs                             []string
	left                               float32
	keywords, baseline, csv, hit, miss string
	matchCase                          bool
	csvStamp                           *files.Stamp
	options                            func() cadence.Options
}

func New(session *workspace.Session, options func() cadence.Options) workspace.Page {
	return &page{Session: session, left: 50, hit: "Port", miss: "Open", options: options}
}
func (p *page) Title() string { return title }
func (p *page) currentPath() string {
	if len(p.docs) > 0 {
		return p.docs[0].Path
	}
	return ""
}

func (p *page) directory() string { return workspace.Directory(p.currentPath()) }
