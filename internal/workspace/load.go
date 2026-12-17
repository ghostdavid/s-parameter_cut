package workspace

import (
	"fmt"
	"path/filepath"
	"strings"

	"snp_ports_modify_go/internal/files"
	ts "snp_ports_modify_go/internal/touchstone"
)

func LogScan(p *Session, s *ts.Scan) {
	p.Log(filepath.Base(s.Path) + "：" + strings.Join(s.Notes, "；"))
}

type LoadMode int

const (
	RequireAll LoadMode = iota
	SkipInvalid
)

// Load reads in parallel, then commits in selection order on the UI thread.
func Load[T any](p *Session, paths []string, mode LoadMode, read func(string) (*T, error), accept func([]*T), reject func()) {
	if len(paths) == 0 || !p.Begin() {
		return
	}
	p.Log(fmt.Sprintf("正在读取 %d 个文件", len(paths)))
	go func() {
		docs := make([]*T, len(paths))
		errs := make([]error, len(paths))
		err := p.Do(func() error {
			if e := files.Distinct(paths); e != nil {
				return e
			}
			return p.Reserve(paths, nil)
		})
		if err == nil {
			p.Each(len(paths), func(i int) { docs[i], errs[i] = read(paths[i]) })
		}
		p.Update(func() {
			defer p.Release()
			if err != nil {
				p.Log(err.Error())
				if reject != nil {
					reject()
				}
				return
			}
			var accepted []*T
			for i, e := range errs {
				if e != nil {
					p.Log(filepath.Base(paths[i]) + "：" + e.Error())
					continue
				}
				accepted = append(accepted, docs[i])
			}
			if len(accepted) != len(paths) && mode == RequireAll {
				if reject != nil {
					reject()
				}
				return
			}
			accept(accepted)
			p.Log(fmt.Sprintf("已加载 %d 个文件", len(accepted)))
		})
	}()
}
