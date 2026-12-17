package reorder

import (
	"slices"

	"snp_ports_modify_go/internal/components"
	"snp_ports_modify_go/internal/jobs"
	"snp_ports_modify_go/internal/runner"
	ts "snp_ports_modify_go/internal/touchstone"
	"snp_ports_modify_go/internal/workspace"
)

func (p *page) load(paths []string) {
	priority, fields := p.priority, p.fields
	workspace.Load(p.Session, paths, workspace.SkipInvalid, func(path string) (*document, error) {
		s, err := ts.Validated(path)
		if err != nil {
			return nil, err
		}
		if err = ts.NamesOK(s.Names, false); err != nil {
			return nil, err
		}
		order, err := sortOrder(s.Names, priority == "网络名", componentsOf(fields))
		if err != nil {
			return nil, err
		}
		d := &document{scan: s, order: order}
		for _, n := range d.scan.Names {
			d.width = max(d.width, components.LineWidth(n)+64)
		}

		return d, nil
	}, func(docs []*document) {
		for _, d := range docs {
			workspace.LogScan(p.Session, d.scan)
		}
		p.docs, p.inputs, p.selected = docs, slices.Clone(paths), 0
	}, nil)
}

func (p *page) run() {
	scans := make([]*ts.Scan, len(p.docs))
	orders := make([][]int, len(p.docs))
	for i, d := range p.docs {
		scans[i], orders[i] = d.scan, d.order
	}
	runner.Run(p.Session, p.options(), p.inputs, scans, func() (runner.Build, error) {
		return func(i int, s *ts.Scan) (jobs.Job, []string, error) {
			job, err := reorder(s, orders[i])
			return job, nil, err
		}, nil
	})
}
func (p *page) sort() {
	if len(p.docs) == 0 || !p.Begin() {
		return
	}
	docs, priority, fields := slices.Clone(p.docs), p.priority, componentsOf(p.fields)
	go func() {
		orders, errs := make([][]int, len(docs)), make([]error, len(docs))
		p.Each(len(docs), func(i int) {
			orders[i], errs[i] = sortOrder(docs[i].scan.Names, priority == "网络名", fields)
		})
		p.Update(func() {
			defer p.Release()
			for _, err := range errs {
				if err != nil {
					p.Log(err.Error())
					return
				}
			}
			for i, d := range docs {
				d.order = orders[i]
			}
			p.Log("已按" + priority + "重新排列所有文件")
		})
	}()
}
func moveRows(order, rows []int, to int) []int {
	if to < 0 || to > len(order) {
		return order
	}
	take := make([]bool, len(order))
	for _, i := range rows {
		if i < 0 || i >= len(order) {
			return order
		}
		take[i] = true
	}
	out := make([]int, 0, len(order))
	insert := func() {
		for i, v := range order {
			if take[i] {
				out = append(out, v)
			}
		}
	}
	for i, v := range order {
		if i == to {
			insert()
		}
		if !take[i] {
			out = append(out, v)
		}
	}
	if to == len(order) {
		insert()
	}
	return out
}
