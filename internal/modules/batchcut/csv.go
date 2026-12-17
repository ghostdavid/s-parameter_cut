package batchcut

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"unicode/utf8"

	"snp_ports_modify_go/internal/files"
)

func group(text string) [][]string {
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
func csvText(text string) string {
	var rows []string
	for _, g := range group(text) {
		rows = append(rows, strings.Join(g, ","))
	}
	return strings.Join(rows, "\n")
}
func readCSV(path string) (string, *files.Stamp, error) {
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
	return csvText(strings.TrimPrefix(string(b), "\ufeff")), &stamp, nil
}
func saveCSV(path, text string, dirs []string, expected *files.Stamp) (*files.Stamp, error) {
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
	content := csvText(text)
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
