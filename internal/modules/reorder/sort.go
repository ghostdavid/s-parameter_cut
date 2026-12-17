package reorder

import (
	"cmp"
	"regexp"
	"slices"
	"strings"

	ts "snp_ports_modify_go/internal/touchstone"
)

var chunks = regexp.MustCompile(`[0-9]+|[^0-9]+`)

func componentsOf(text string) []string {
	var fs []string
	for _, v := range strings.FieldsFunc(text, func(r rune) bool { return r == ',' || r == '，' }) {
		if t := strings.TrimSpace(v); t != "" {
			fs = append(fs, t)
		}
	}
	slices.SortStableFunc(fs, func(a, b string) int { return len(b) - len(a) })
	return fs
}
func natural(a, b []string) int {
	if len(a) == 0 || len(b) == 0 {
		return cmp.Compare(len(b), len(a))
	}
	for i := 0; i < min(len(a), len(b)); i++ {
		x, y := a[i], b[i]
		dx, dy := x[0] >= '0' && x[0] <= '9', y[0] >= '0' && y[0] <= '9'
		if dx != dy {
			if dx {
				return 1
			}
			return -1
		}
		if dx {
			x = strings.TrimLeft(x, "0")
			y = strings.TrimLeft(y, "0")
			if len(x) != len(y) {
				return cmp.Compare(len(x), len(y))
			}
		}
		if z := strings.Compare(x, y); z != 0 {
			return z
		}
	}
	return cmp.Compare(len(a), len(b))
}
func sortOrder(names []string, netFirst bool, fields []string) ([]int, error) {
	order := make([]int, len(names))
	keys := make([][2][]string, len(names))
	for i, n := range names {
		a, b, e := ts.Fields(n, i+1, fields)
		if e != nil {
			return nil, e
		}
		if netFirst {
			a, b = b, a
		}
		keys[i] = [2][]string{chunks.FindAllString(strings.ToLower(a), -1), chunks.FindAllString(strings.ToLower(b), -1)}
		order[i] = i
	}
	slices.SortStableFunc(order, func(a, b int) int {
		if v := natural(keys[a][0], keys[b][0]); v != 0 {
			return v
		}
		return natural(keys[a][1], keys[b][1])
	})
	return order, nil
}
