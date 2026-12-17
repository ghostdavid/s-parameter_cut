package batchcut

import (
	"fmt"
	"regexp"
	"strings"

	"snp_ports_modify_go/internal/jobs"
	ts "snp_ports_modify_go/internal/touchstone"
)

var badName = regexp.MustCompile(`[\\/:*?"<>|]`)

func keywords(s *ts.Scan, groups [][]string, hit, miss string, exactCase bool) (jobs.Job, []string, error) {
	j := jobs.New(s)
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
		stem := jobs.Base(j.Source) + jobs.Suffix(len(j.Outputs)+1) + "_saveas_" + badName.ReplaceAllString(strings.Trim(strings.TrimSpace(key), "_"), "")
		if e = j.AddCut(stem, m, hit, miss); e != nil {
			notes = append(notes, "跳过："+e.Error())
		}
	}
	return j, notes, nil
}
