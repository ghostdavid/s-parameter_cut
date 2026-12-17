package batchcut

import (
	"fmt"
	"path/filepath"
	"slices"

	"github.com/egoist/mygo"
	"snp_ports_modify_go/internal/components"
	"snp_ports_modify_go/internal/files"
	"snp_ports_modify_go/internal/jobs"
	"snp_ports_modify_go/internal/runner"
	ts "snp_ports_modify_go/internal/touchstone"
	"snp_ports_modify_go/internal/workspace"
)

func (p *page) load(paths []string) {
	workspace.Load(p.Session, paths, workspace.SkipInvalid, func(path string) (*ts.Scan, error) {
		s, err := ts.Validated(path)
		if err != nil {
			return nil, err
		}
		return s, ts.NamesOK(s.Names, true)
	}, func(scans []*ts.Scan) {
		for _, s := range scans {
			workspace.LogScan(p.Session, s)
		}
		p.docs, p.inputs = scans, slices.Clone(paths)
	}, nil)
}

func (p *page) run() {
	text, hit, miss, matchCase := p.keywords, p.hit, p.miss, p.matchCase
	runner.Run(p.Session, p.options(), p.inputs, p.docs, func() (runner.Build, error) {
		groups := group(text)
		if len(groups) == 0 {
			return nil, fmt.Errorf("请先输入检索关键词")
		}
		return func(_ int, s *ts.Scan) (jobs.Job, []string, error) { return keywords(s, groups, hit, miss, matchCase) }, nil
	})
}
func (p *page) openCSV() {
	paths := p.Pick("加载关键词 CSV", "csv", "CSV 文件", p.directory(), false)
	if len(paths) == 0 || !p.Begin() {
		return
	}
	path := paths[0]
	go func() {
		var text string
		var stamp *files.Stamp
		e := p.Do(func() error {
			if e := p.Reserve(paths, nil); e != nil {
				return e
			}
			var err error
			text, stamp, err = readCSV(path)
			return err
		})
		p.Update(func() {
			defer p.Release()
			if e != nil {
				p.Log(e.Error())
				return
			}
			if p.keywords != p.baseline && !components.Confirm(p.Window(), "替换未保存的关键词？", filepath.Base(path), "替换") {
				return
			}
			p.keywords = text
			p.baseline = text
			p.csv, p.csvStamp = path, stamp
			p.Log("已加载 CSV：" + path)
		})
	}()
}
func (p *page) saveCSV() {
	var dirs []string
	path := p.csv
	if path != "" {
		dirs = []string{filepath.Dir(path)}
	} else {
		for _, d := range p.docs {
			dirs = append(dirs, filepath.Dir(d.Path))
		}
		if len(dirs) == 0 {
			p.Log("请先点「" + workspace.LoadSParams + "」选择文件，以确定新 CSV 的保存目录")
			return
		}
		var e error
		path, e = mygo.Dialog.Save(mygo.SaveDialogOptions{Parent: p.Window(), Title: "保存检索关键词", DefaultPath: filepath.Join(dirs[0], "keywords.csv"), Filters: []mygo.FileFilter{{Name: "CSV 文件", Extensions: []string{"csv"}}}})
		if e != nil {
			p.Log(e.Error())
			return
		}
		if path == "" {
			return
		}
		if filepath.Ext(path) == "" {
			path += ".csv"
		}
	}
	if !p.Begin() {
		return
	}
	text, expected, fresh := p.keywords, p.csvStamp, p.csv == ""
	go func() {
		e := p.Do(func() error {
			if e := p.Reserve(nil, []string{path}); e != nil {
				return e
			}
			if fresh {
				var err error
				expected, err = files.Target(path)
				return err
			}
			return nil
		})
		write := func() {
			var saved *files.Stamp
			err := p.Do(func() error {
				var err error
				saved, err = saveCSV(path, text, dirs, expected)
				return err
			})
			p.Update(func() {
				defer p.Release()
				if err != nil {
					p.Log(err.Error())
					return
				}
				p.csv, p.baseline, p.csvStamp = path, text, saved
				p.Log("已保存：" + path)
			})
		}
		if e != nil {
			p.Update(func() { p.Log(e.Error()); p.Release() })
		} else if fresh && expected != nil {
			p.Update(func() {
				if !components.Confirm(p.Window(), "覆盖已有 CSV？", path, "覆盖") {
					p.Release()
					return
				}
				go write()
			})
		} else {
			write()
		}
	}()
}
