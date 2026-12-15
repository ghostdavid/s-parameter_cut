package jobs

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"snp_ports_modify_go/internal/files"
	ts "snp_ports_modify_go/internal/touchstone"
	"strconv"
	"strings"
	"unicode/utf8"
)

var States = []string{"Port", "Open", "Short", "Port Ref Z"}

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
func Group(text string) [][]string {
	var result [][]string
	for _, line := range strings.Split(strings.ReplaceAll(text, "\r", "\n"), "\n") {
		var group []string
		for _, kw := range strings.FieldsFunc(line, func(r rune) bool { return r == ',' || r == '，' }) {
			v := strings.TrimSpace(strings.Trim(strings.TrimSpace(kw), `"'`))
			if v != "" {
				group = append(group, v)
			}
		}
		if len(group) > 0 {
			result = append(result, group)
		}
	}
	return result
}
func CSV(text string) string {
	var rows []string
	for _, g := range Group(text) {
		rows = append(rows, strings.Join(g, ","))
	}
	return strings.Join(rows, "\n")
}
func ReadCSV(path string) (string, *files.Stamp, error) {
	if !strings.EqualFold(filepath.Ext(path), ".csv") {
		return "", nil, errors.New("请选择 CSV 文件")
	}
	f, err := os.Open(path)
	if err != nil {
		return "", nil, err
	}
	defer f.Close()
	stamp, err := files.Handle(f)
	if err != nil {
		return "", nil, err
	}
	b, err := io.ReadAll(f)
	if err != nil {
		return "", nil, err
	}
	if err = stamp.Check(path); err != nil {
		return "", nil, err
	}
	if !utf8.Valid(b) {
		return "", nil, errors.New("CSV 不是 UTF-8")
	}
	return CSV(strings.TrimPrefix(string(b), "\ufeff")), &stamp, nil
}
func SaveCSV(path, text string, dirs []string, expected *files.Stamp) (*files.Stamp, error) {
	if !strings.EqualFold(filepath.Ext(path), ".csv") || !slices.ContainsFunc(dirs, func(d string) bool { return files.PathKey(d) == files.PathKey(filepath.Dir(path)) }) {
		return nil, errors.New("新 CSV 必须保存在已选 S 参数目录中，并使用 .csv 后缀")
	}
	if err := files.CheckExpected(path, expected); err != nil {
		return nil, err
	}
	f, err := os.CreateTemp(filepath.Dir(path), ".csv-*")
	if err != nil {
		return nil, err
	}
	defer os.Remove(f.Name())
	defer f.Close()
	content := CSV(text)
	if content != "" {
		content += "\n"
	}
	content = "\ufeff" + content
	if _, err = f.WriteString(content); err != nil {
		return nil, err
	}
	if err = f.Sync(); err != nil {
		return nil, err
	}
	if err = f.Close(); err != nil {
		return nil, err
	}
	if err = files.CheckExpected(path, expected); err != nil {
		return nil, err
	}
	if err = files.Move(f.Name(), path, expected != nil); err != nil {
		return nil, err
	}
	stamp, err := files.Snapshot(path)
	if err != nil {
		return nil, err
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	if string(b) != content {
		return nil, errors.New("CSV 保存后内容已变化，请重新加载")
	}
	return &stamp, stamp.Check(path)
}
func base(s string) string { return strings.TrimSuffix(s, filepath.Ext(s)) }
func suffix(n int) string {
	if n == 1 {
		return "_reduction"
	}
	return "_reduction" + strconv.Itoa(n)
}
func Sidecar(out string) string { return base(out) + ".ckt" }
func newJob(s *ts.Scan) Job     { return Job{Source: s.Path, Names: s.Names, Stamp: s.Stamp} }
func (j *Job) add(stem string, matches []bool, hit, miss string) error {
	if !slices.Contains(States, hit) || !slices.Contains(States, miss) {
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
	j.Outputs = append(j.Outputs, Output{File: stem + ext, Network: base(j.Source) + suffix(len(j.Outputs)+1) + ext, States: a})
	return nil
}

var badName = regexp.MustCompile(`[\\/:*?"<>|]`)

func Keywords(s *ts.Scan, groups [][]string, hit, miss string, exactCase bool) (Job, []string, error) {
	j := newJob(s)
	if e := ts.NamesOK(s.Names, true); e != nil {
		return j, nil, e
	}
	var notes []string
	for _, g := range groups {
		var pats []string
		for _, kw := range g {
			parts := strings.Split(kw, "*")
			for k := range parts {
				parts[k] = regexp.QuoteMeta(parts[k])
			}
			pats = append(pats, strings.Join(parts, ".*"))
		}
		pat := "^(?:" + strings.Join(pats, "|") + ")$"
		if !exactCase {
			pat = "(?i)" + pat
		}
		re, e := regexp.Compile(pat)
		if e != nil {
			return j, notes, e
		}
		m := make([]bool, len(s.Names))
		n := 0
		for i, name := range s.Names {
			m[i] = re.MatchString(name)
			if m[i] {
				n++
			}
		}
		key := strings.Join(g, "_")
		notes = append(notes, fmt.Sprintf("%s：命中 %d/%d", key, n, len(m)))
		if n == 0 {
			continue
		}
		stem := base(j.Source) + suffix(len(j.Outputs)+1) + "_saveas_" + badName.ReplaceAllString(strings.Trim(strings.TrimSpace(key), "_"), "")
		if e = j.add(stem, m, hit, miss); e != nil {
			notes = append(notes, "跳过："+e.Error())
		}
	}
	return j, notes, nil
}
func Free(s *ts.Scan, selected []int, hit, miss string) (Job, error) {
	j := newJob(s)
	if e := ts.NamesOK(s.Names, true); e != nil {
		return j, e
	}
	if len(selected) == 0 {
		return j, errors.New("请至少选择一行")
	}
	m := make([]bool, len(s.Names))
	for _, i := range selected {
		if i < 0 || i >= len(m) || m[i] {
			return j, errors.New("所选行无效")
		}
		m[i] = true
	}
	var b strings.Builder
	b.WriteString(base(j.Source))
	for i, v := range m {
		if v {
			fmt.Fprintf(&b, "_port%d", i+1)
		}
	}
	e := j.add(b.String(), m, hit, miss)
	return j, e
}
func Reorder(s *ts.Scan, order []int) (Job, error) {
	j := newJob(s)
	if e := ts.NamesOK(s.Names, false); e != nil {
		return j, e
	}
	if len(s.Names) != len(order) {
		return j, errors.New("排列不完整")
	}
	seen := map[int]bool{}
	var names []string
	for _, idx := range order {
		if idx < 0 || idx >= len(order) || seen[idx] {
			return j, errors.New("排列中有重复或越界的行")
		}
		seen[idx] = true
		names = append(names, s.Names[idx])
	}
	j.Outputs = []Output{{File: base(j.Source) + "_reorderport" + filepath.Ext(j.Source), Order: names}}
	return j, nil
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
