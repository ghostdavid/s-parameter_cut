package workspace

import (
	"context"
	"os"
	"path/filepath"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"snp_ports_modify_go/internal/files"
	"snp_ports_modify_go/internal/workers"
)

const LoadSParams = "加载 S 参数"

type Page interface {
	Title() string
	View()
	Busy() bool
	External() bool
	StopWaiting()
}

type Services struct {
	Window func() *mygo.Window
	Pool   *workers.Pool
	claims files.Claims
	next   int
}

type Session struct {
	services              *Services
	owner                 int
	busy                  bool
	stop                  context.CancelFunc
	revision, logRevision *ui.Signal[int]
	logs                  []logLine
	logSeq                int
	logWidth, logHeight   float32
	logAuto               bool
}

func (svc *Services) NewSession() *Session {
	svc.next++
	p := &Session{services: svc, owner: svc.next, revision: ui.NewSignal(0), logRevision: ui.NewSignal(0), logAuto: true}
	p.Log("就绪")
	return p
}

func (p *Session) Busy() bool     { return p.busy }
func (p *Session) External() bool { return p.stop != nil }
func (p *Session) WatchExternal() context.Context {
	ctx, cancel := context.WithCancel(context.Background())
	p.stop = cancel
	return ctx
}
func (p *Session) StopWaiting() {
	if p.stop != nil {
		p.stop()
	}
}
func (p *Session) Window() *mygo.Window     { return p.services.Window() }
func (p *Session) Update(fn func())         { p.Window().Update(fn) }
func (p *Session) Do(fn func() error) error { return p.services.Pool.Do(fn) }
func (p *Session) Each(n int, fn func(int)) { p.services.Pool.Each(n, fn) }
func (p *Session) Reserve(reads, writes []string) error {
	return p.services.claims.Reserve(p.owner, reads, writes)
}
func (p *Session) Refresh() {
	p.revision.Update(func(n int) int { return n + 1 })
}
func (p *Session) Begin() bool {
	if p.busy {
		return false
	}
	p.busy = true
	p.Refresh()
	return true
}
func (p *Session) Release() {
	p.StopWaiting()
	p.busy = false
	p.stop = nil
	p.services.claims.Release(p.owner)
	p.Refresh()
}
func (p *Session) Pick(title, extension, name, dir string, multi bool) []string {
	paths, e := mygo.Dialog.Open(mygo.OpenDialogOptions{Parent: p.Window(), Title: title, DefaultPath: dir, Multiple: multi, Filters: []mygo.FileFilter{{Name: name, Extensions: []string{extension}}}})
	if e != nil {
		p.Log(e.Error())
	}
	return paths
}

func (p *Session) Choose(current string, multi bool, load func([]string)) {
	if p.busy {
		return
	}
	paths := p.Pick(LoadSParams, "s*p", "S 参数文件", Directory(current), multi)
	if len(paths) > 0 {
		load(paths)
	}
}

func Directory(current string) string {
	if current != "" {
		return filepath.Dir(current)
	}
	dir, _ := os.Getwd()
	return dir
}
