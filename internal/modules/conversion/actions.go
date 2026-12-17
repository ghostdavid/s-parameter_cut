package conversion

import (
	"fmt"
	"path/filepath"
	"slices"

	"snp_ports_modify_go/internal/components"
	"snp_ports_modify_go/internal/files"
	ts "snp_ports_modify_go/internal/touchstone"
	"snp_ports_modify_go/internal/workspace"
)

func (p *page) load(paths []string, keep bool) {
	verify, clean := len(paths) == 1 && p.verify, p.clean
	workspace.Load(p.Session, paths, workspace.RequireAll, func(path string) (*document, error) {
		preview, err := ts.Inspect(path, verify, clean)
		if err != nil {
			return nil, err
		}
		return &document{path: preview.Scan.Path, preview: preview, draft: preview.Text}, nil
	}, func(docs []*document) {
		for i, d := range docs {
			if keep && i < len(p.docs) && p.docs[i].preview.Scan.Stamp == d.preview.Scan.Stamp && p.docs[i].preview.Mode == ts.Convert && d.preview.Mode == ts.Convert {
				d.draft = p.docs[i].draft
			}
			p.Log(filepath.Base(d.path) + "：" + d.preview.Note)
		}
		if !keep || p.selected >= len(docs) {
			p.selected = 0
		}
		p.docs, p.verify = docs, verify
	}, p.restoreOptions)
}
func (p *page) restoreOptions() {
	if d := p.current(); d != nil && d.preview != nil {
		p.clean = d.preview.CleanData
		p.verify = d.preview.VerifiedOnLoad
	}
}

type conversion struct {
	doc      *document
	draft    string
	err      error
	badDraft bool
}

func (c *conversion) check() {
	d := c.doc
	if d.preview.Mode == ts.NoChange {
		return
	}
	if c.err = d.preview.CheckDraft(c.draft); c.err != nil {
		c.badDraft = true
		return
	}
	c.err = files.CheckTarget(files.Backup(d.path))
}

func (p *page) convert() {
	if !p.hasWork() || !p.Begin() {
		return
	}
	paths := p.paths()
	checks := make([]conversion, len(p.docs))
	for i, d := range p.docs {
		checks[i] = conversion{doc: d, draft: d.draft}
	}
	go func() {
		p.Each(len(checks), func(i int) { checks[i].check() })
		var work []conversion
		var backups []string
		var err error
		badDraft := -1
		for i, c := range checks {
			if err = c.err; err != nil {
				if c.badDraft {
					badDraft = i
				}
				break
			}
			if c.doc.preview.Mode != ts.NoChange {
				work = append(work, c)
				backups = append(backups, files.Backup(c.doc.path))
			}
		}
		if err == nil {
			err = p.Do(func() error {
				if e := files.Distinct(append(slices.Clone(paths), backups...)); e != nil {
					return e
				}
				writes := backups
				for _, c := range work {
					writes = append(writes, c.doc.path)
				}
				return p.Reserve(paths, writes)
			})
		}
		p.Update(func() {
			if err != nil {
				p.Log(err.Error())
				if badDraft >= 0 {
					p.selected = badDraft
					components.Notify(p.Window(), "请检查草稿", err.Error())
				}
				p.Release()
				return
			}
			if !components.Confirm(p.Window(), "确认转换", "首次转换时，原文件名会在扩展名前追加 _backup；已有备份不会被覆盖。", "确认写回") {
				p.Log("已取消转换")
				p.Release()
				return
			}
			go p.writeConversions(work)
		})
	}()
}

func (p *page) writeConversions(work []conversion) {
	var notes []string
	var err error
	for i, c := range work {
		var backup bool
		err = p.Do(func() error {
			var e error
			backup, e = c.doc.preview.Write(c.draft)
			return e
		})
		if err != nil {
			err = fmt.Errorf("%s：%w", c.doc.path, err)
			break
		}
		state := "保留已有备份"
		if backup {
			state = "已保留原件：" + filepath.Base(files.Backup(c.doc.path))
		}
		notes = append(notes, fmt.Sprintf("已写入 %d/%d：%s；%s", i+1, len(work), filepath.Base(c.doc.path), state))
	}
	p.Update(func() {
		defer p.Release()
		for i, note := range notes {
			c := work[i]
			c.doc.preview.Mode = ts.NoChange
			c.doc.preview.Text = c.draft
			c.doc.preview.Note = "已写入（只读）"
			p.Log(note)
		}
		if err != nil {
			p.selected = slices.Index(p.docs, work[len(notes)].doc)

			p.Log("处理已停止：" + err.Error())
		} else {
			p.Log(fmt.Sprintf("转换完成：%d 个文件", len(notes)))
		}
	})
}
