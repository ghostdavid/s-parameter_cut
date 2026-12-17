package jobs

import (
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"snp_ports_modify_go/internal/files"
	ts "snp_ports_modify_go/internal/touchstone"
)

func States() []string { return []string{"Port", "Open", "Short", "Port Ref Z"} }

type Output struct {
	File    string   `json:"file"`
	Network string   `json:"network,omitempty"`
	States  []string `json:"states,omitempty"`
	Order   []string `json:"order,omitempty"`
}
type Job struct {
	Source  string      `json:"source"`
	Names   []string    `json:"names"`
	Outputs []Output    `json:"outputs"`
	Stamp   files.Stamp `json:"stamp"`
}
type Plan struct {
	Jobs    []Job                   `json:"jobs"`
	Close   bool                    `json:"close"`
	Targets map[string]*files.Stamp `json:"targets"`
}

func (p Plan) ASCII() ([]byte, error) {
	b, e := json.Marshal(p)
	if e != nil {
		return nil, e
	}
	var out strings.Builder
	for _, r := range string(b) {
		switch {
		case r < 128:
			out.WriteByte(byte(r))
		case r < 65536:
			fmt.Fprintf(&out, `\u%04x`, r)
		default:
			v := r - 65536
			fmt.Fprintf(&out, `\u%04x\u%04x`, 0xd800+v/1024, 0xdc00+v%1024)
		}
	}
	return []byte(out.String()), nil
}
func Base(s string) string { return strings.TrimSuffix(s, filepath.Ext(s)) }
func Suffix(n int) string {
	if n == 1 {
		return "_reduction"
	}
	return "_reduction" + strconv.Itoa(n)
}
func Sidecar(out string) string { return Base(out) + ".ckt" }
func New(s *ts.Scan) Job        { return Job{Source: s.Path, Names: s.Names, Stamp: s.Stamp} }
func (j *Job) AddCut(stem string, matches []bool, hit, miss string) error {
	states := States()
	if !slices.Contains(states, hit) || !slices.Contains(states, miss) {
		return errors.New("端口属性无效")
	}
	a := make([]string, len(matches))
	ret := 0
	for i, ok := range matches {
		a[i] = miss
		if ok {
			a[i] = hit
		}
		if a[i] == "Port" {
			ret++
		}
	}
	if ret == 0 {
		return errors.New("没有保留 Port")
	}
	ext := fmt.Sprintf(".S%dP", ret)
	j.Outputs = append(j.Outputs, Output{File: stem + ext, Network: Base(j.Source) + Suffix(len(j.Outputs)+1) + ext, States: a})
	return nil
}

func (p *Plan) Check(inputs []string) ([]string, error) {
	var targets []string
	first := p.Targets == nil
	snapshots := make(map[string]*files.Stamp)
	for _, j := range p.Jobs {
		if e := files.CheckPath(j.Source, false); e != nil {
			return nil, e
		}
		if e := j.Stamp.Writable(j.Source); e != nil {
			return nil, e
		}
		if e := j.Stamp.Check(j.Source); e != nil {
			return nil, e
		}
		for _, o := range j.Outputs {
			for _, v := range []string{o.File, o.Network, Sidecar(o.File)} {
				if v == "" {
					continue
				}
				if files.PathKey(filepath.Dir(v)) != files.PathKey(filepath.Dir(j.Source)) {
					return nil, fmt.Errorf("目标不在源文件目录：%s", v)
				}
				if first {
					stamp, err := files.Target(v)
					if err != nil {
						return nil, err
					}
					if v == Sidecar(o.File) && stamp != nil {
						return nil, fmt.Errorf("请先移走已有的同名 .ckt 文件，整批未启动：%s", v)
					}
					snapshots[v] = stamp
				} else if err := files.CheckExpected(v, p.Targets[v]); err != nil {
					return nil, err
				}
				targets = append(targets, v)
			}
		}
	}
	if len(targets) == 0 {
		return nil, errors.New("没有可执行的任务")
	}
	if e := files.Distinct(append(slices.Clone(inputs), targets...)); e != nil {
		return nil, e
	}
	if first {
		p.Targets = snapshots
	}
	return targets, nil
}
