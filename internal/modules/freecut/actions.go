package freecut

import (
	"fmt"
	"slices"

	"snp_ports_modify_go/internal/jobs"
	"snp_ports_modify_go/internal/runner"
	ts "snp_ports_modify_go/internal/touchstone"
	"snp_ports_modify_go/internal/workspace"
)

func (p *page) load(paths []string) {
	workspace.Load(p.Session, paths, workspace.RequireAll, func(path string) (*document, error) {
		s, err := ts.Validated(path)
		if err != nil {
			return nil, err
		}
		if err = ts.NamesOK(s.Names, true); err != nil {
			return nil, err
		}
		d := &document{scan: s}
		d.portLabels = make([]string, len(d.scan.Names))
		for i, n := range d.scan.Names {
			d.portLabels[i] = fmt.Sprintf("%d.  %s", i+1, n)
		}

		return d, nil
	}, func(docs []*document) {
		p.doc = docs[0]
		workspace.LogScan(p.Session, p.doc.scan)
		p.chosen.Clear()
		p.anchor = -1
		p.cursor.Set(-1)
	}, nil)
}

func (p *page) run() {
	if p.doc == nil || p.Busy() {
		return
	}
	selected := p.chosen.PeekKeys()
	slices.Sort(selected)
	hit, miss := p.hit, p.miss
	scan := p.doc.scan
	runner.Run(p.Session, p.options(), []string{scan.Path}, []*ts.Scan{scan}, func() (runner.Build, error) {
		if len(selected) == 0 {
			return nil, fmt.Errorf("请至少选择一个端口")
		}
		return func(_ int, s *ts.Scan) (jobs.Job, []string, error) {
			job, err := free(s, selected, hit, miss)
			return job, nil, err
		}, nil
	})
}
