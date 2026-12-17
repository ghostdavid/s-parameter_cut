package freecut

import (
	"errors"
	"fmt"
	"strings"

	"snp_ports_modify_go/internal/jobs"
	ts "snp_ports_modify_go/internal/touchstone"
)

func free(s *ts.Scan, selected []int, hit, miss string) (jobs.Job, error) {
	j := jobs.New(s)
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
	b.WriteString(jobs.Base(j.Source))
	for i, v := range m {
		if v {
			fmt.Fprintf(&b, "_port%d", i+1)
		}
	}
	e := j.AddCut(b.String(), m, hit, miss)
	return j, e
}
