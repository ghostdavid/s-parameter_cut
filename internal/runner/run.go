package runner

import (
	"fmt"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"snp_ports_modify_go/internal/cadence"
	"snp_ports_modify_go/internal/components"
	"snp_ports_modify_go/internal/jobs"
	ts "snp_ports_modify_go/internal/touchstone"
	"snp_ports_modify_go/internal/workspace"
)

type Build func(index int, scan *ts.Scan) (jobs.Job, []string, error)

// Prepare captures job-specific preprocessing once, before parallel planning.
type Prepare func() (Build, error)

func Run(p *workspace.Session, opts cadence.Options, inputs []string, scans []*ts.Scan, prepare Prepare) {
	if p.Busy() || len(scans) == 0 {
		return
	}
	opts.Exe = strings.Trim(strings.TrimSpace(opts.Exe), `"`)
	if err := cadence.ValidExe(opts.Exe); err != nil {
		p.Log("请在「设置」中选择有效的 Cadence 执行程序")
		return
	}
	p.Begin()
	p.Log("正在核对输入及整批输出路径")
	go func() {

		var build Build
		err := p.Do(func() error {
			var e error
			build, e = prepare()
			if e != nil {
				return e
			}
			return p.Reserve(inputs, nil)
		})
		var plan jobs.Plan
		var logs []string
		if err == nil {
			type result struct {
				job   jobs.Job
				notes []string
				err   error
			}
			results := make([]result, len(scans))
			p.Each(len(scans), func(i int) {
				d, r := scans[i], &results[i]
				if r.err = d.Stamp.Check(d.Path); r.err != nil {
					return
				}

				r.job, r.notes, r.err = build(i, d)
			})
			for i, r := range results {
				for _, line := range r.notes {
					logs = append(logs, filepath.Base(scans[i].Path)+"："+line)
				}
				if err = r.err; err != nil {
					break
				}
				if len(r.job.Outputs) != 0 {
					plan.Jobs = append(plan.Jobs, r.job)
				}
			}
		}
		var overwrite []string
		if err == nil {
			err = p.Do(func() error {
				targets, e := plan.Check(inputs)
				if e != nil {
					return e
				}
				if e = p.Reserve(nil, targets); e != nil {
					return e
				}
				for _, path := range targets {
					if plan.Targets[path] != nil {
						overwrite = append(overwrite, path)
					}
				}
				return nil
			})
		}
		p.Update(func() {
			for _, s := range logs {
				p.Log(s)
			}
			if err != nil {
				p.Log(err.Error())
				p.Release()
				return
			}
			if len(overwrite) > 0 {
				detail := fmt.Sprintf("本批可能覆盖 %d 个已有结果或裁切缓存：\n%s", len(overwrite), strings.Join(overwrite[:min(8, len(overwrite))], "\n"))
				if len(overwrite) > 8 {
					for _, path := range overwrite {
						p.Log("待覆盖：" + path)
					}
					detail += fmt.Sprintf("\n另有 %d 个。取消可返回查看日志。", len(overwrite)-8)
				}
				if !components.Confirm(p.Window(), "确认覆盖已有文件？", detail, "覆盖并执行") {
					p.Log("已取消整批任务")
					p.Release()
					return
				}
			}
			ctx := p.WatchExternal()
			go func() {
				var task cadence.Task
				e := p.Do(func() error {
					if _, e := plan.Check(inputs); e != nil {
						return e
					}
					var e error
					task, e = opts.Prepare(plan)
					return e
				})
				if e == nil && ctx.Err() == nil {
					e = task.Run(ctx, func(msg string) { p.Update(func() { p.Log(clipLog(msg)) }) })
				}
				p.Update(func() {
					if e != nil {
						p.Log("任务未完成：" + e.Error())
					}
					p.Release()
				})
			}()
		})
	}()
}
func clipLog(text string) string { return strings.ToValidUTF8(text, string(utf8.RuneError)) }
