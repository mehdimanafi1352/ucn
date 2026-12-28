package taskpool

import (
	"errors"
	"sync"

	"github.com/ucn/ucn/internal/task"
)

var ErrEmpty = errors.New("taskpool: empty")

type Pool struct {
	mu    sync.Mutex
	items map[[32]byte]*task.Task
}

func New() *Pool { return &Pool{items: make(map[[32]byte]*task.Task)} }

func (p *Pool) Add(t *task.Task) {
	p.mu.Lock()
	p.items[t.ID] = t
	p.mu.Unlock()
}

func (p *Pool) Claim(tp task.TaskType, worker []byte) (*task.Task, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	var best *task.Task
	for _, t := range p.items {
		if t.Status != task.StatusPending || t.Type != tp {
			continue
		}
		if best == nil || t.CreatedAt < best.CreatedAt {
			best = t
		}
	}
	if best == nil {
		return nil, ErrEmpty
	}
	if err := best.Assign(worker); err != nil {
		return nil, err
	}
	return best, nil
}

func (p *Pool) Remove(id [32]byte) {
	p.mu.Lock()
	delete(p.items, id)
	p.mu.Unlock()
}

func (p *Pool) Size() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return len(p.items)
}

func (p *Pool) List() []*task.Task {
	p.mu.Lock()
	defer p.mu.Unlock()
	out := make([]*task.Task, 0, len(p.items))
	for _, t := range p.items {
		out = append(out, t)
	}
	return out
}

// Release returns a claimed task to Pending so another miner can claim it.
func (p *Pool) Release(id [32]byte) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if t, ok := p.items[id]; ok {
		t.Status = task.StatusPending
		t.Worker = nil
		t.ResultHash = [32]byte{}
		t.ResultRef = ""
		t.Proof = nil
	}
}
