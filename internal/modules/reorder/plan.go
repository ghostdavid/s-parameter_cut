package reorder

import (
	"errors"
	"path/filepath"

	"snp_ports_modify_go/internal/jobs"
	ts "snp_ports_modify_go/internal/touchstone"
)

func reorder(s *ts.Scan, order []int) (jobs.Job, error) {
	j := jobs.New(s)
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
	j.Outputs = []jobs.Output{{File: jobs.Base(j.Source) + "_reorderport" + filepath.Ext(j.Source), Order: names}}
	return j, nil
}
