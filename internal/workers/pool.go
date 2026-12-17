package workers

import (
	"sync"
)

type Pool struct {
	ready         *sync.Cond
	limit, active int
}

func New(n int) *Pool {
	return &Pool{ready: sync.NewCond(&sync.Mutex{}), limit: n}
}

func (w *Pool) Resize(n int) {
	w.ready.L.Lock()
	w.limit = max(1, n)
	w.ready.Broadcast()
	w.ready.L.Unlock()
}

func (w *Pool) acquire() {
	w.ready.L.Lock()
	for w.active >= w.limit {
		w.ready.Wait()
	}
	w.active++
	w.ready.L.Unlock()
}

func (w *Pool) release() {
	w.ready.L.Lock()
	w.active--
	w.ready.Signal()
	w.ready.L.Unlock()
}

func (w *Pool) Do(fn func() error) error {
	w.acquire()
	defer w.release()
	return fn()
}

func (w *Pool) Each(n int, fn func(int)) {
	var group sync.WaitGroup
	for i := range n {
		w.acquire()
		group.Go(func() {
			defer w.release()
			fn(i)
		})
	}
	group.Wait()
}
