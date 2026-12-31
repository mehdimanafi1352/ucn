package taskpool

import (
	"errors"
	"sync"
	"time"

	"github.com/ucn/ucn/internal/task"
)

var (
	ErrEmpty     = errors.New("taskpool: empty")
	ErrDuplicate = errors.New("taskpool: duplicate task")
	ErrFull      = errors.New("taskpool: capacity exceeded")
	ErrInvalid   = errors.New("taskpool: invalid task")
)

const (
	defaultMaxTasks       = 128
	defaultMaxPayloadSize = int64(256 << 20)
)

type Pool struct {
	mu          sync.Mutex
	items       map[[32]byte]*task.Task
	sizes       map[[32]byte]int64
	maxItems    int
	maxBytes    int64
	currentSize int64
}

func New() *Pool {
	return NewWithLimits(defaultMaxTasks, defaultMaxPayloadSize)
}

func NewWithLimits(maxItems int, maxBytes int64) *Pool {
	if maxItems <= 0 {
		maxItems = defaultMaxTasks
	}
	if maxBytes <= 0 {
		maxBytes = defaultMaxPayloadSize
	}
	return &Pool{
		items:    make(map[[32]byte]*task.Task),
		sizes:    make(map[[32]byte]int64),
		maxItems: maxItems,
		maxBytes: maxBytes,
	}
}

func cloneTask(t *task.Task) *task.Task {
	if t == nil {
		return nil
	}
	out := *t
	out.Creator = append([]byte(nil), t.Creator...)
	out.Worker = append([]byte(nil), t.Worker...)
	out.Nonce = append([]byte(nil), t.Nonce...)
	out.Proof = append([]byte(nil), t.Proof...)
	out.Meta = append([]byte(nil), t.Meta...)
	return &out
}

func taskMemorySize(t *task.Task) int64 {
	if t == nil {
		return 0
	}
	return int64(len(t.PayloadRef) + len(t.Proof) + len(t.ResultRef) + len(t.Creator) + len(t.Nonce) + len(t.Worker) + len(t.Meta) + len(t.ModelRef) + len(t.InputRef) + len(t.OutputRef))
}

func (p *Pool) Add(t *task.Task) error {
	if t == nil {
		return ErrInvalid
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if _, exists := p.items[t.ID]; exists {
		return ErrDuplicate
	}
	size := taskMemorySize(t)
	if len(p.items) >= p.maxItems || size > p.maxBytes-p.currentSize {
		return ErrFull
	}
	stored := cloneTask(t)
	p.items[t.ID] = stored
	p.sizes[t.ID] = size
	p.currentSize += size
	return nil
}

func (p *Pool) Claim(tp task.TaskType, worker []byte) (*task.Task, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	var best *task.Task
	now := time.Now().Unix()
	for _, t := range p.items {
		if t.Status != task.StatusPending || t.Type != tp {
			continue
		}
		if t.Deadline > 0 && t.Deadline <= now {
			continue
		}
		if best == nil || t.CreatedAt < best.CreatedAt {
			best = t
		}
	}
	if best == nil {
		return nil, ErrEmpty
	}
	oldSize := p.sizes[best.ID]
	projectedSize := oldSize - int64(len(best.Worker)) + int64(len(worker))
	if projectedSize > p.maxBytes-(p.currentSize-oldSize) {
		return nil, ErrFull
	}
	if err := best.Assign(worker); err != nil {
		return nil, err
	}
	p.refreshSizeLocked(best)
	return cloneTask(best), nil
}

func (p *Pool) refreshSizeLocked(t *task.Task) {
	old := p.sizes[t.ID]
	next := taskMemorySize(t)
	p.currentSize += next - old
	p.sizes[t.ID] = next
}

// Expire removes pending tasks whose deadlines have passed and returns
// them so the node can persist their terminal status.
func (p *Pool) Expire(now int64) []*task.Task {
	p.mu.Lock()
	defer p.mu.Unlock()
	var expired []*task.Task
	for id, t := range p.items {
		if t.Status != task.StatusPending || t.Deadline <= 0 || t.Deadline > now {
			continue
		}
		t.Status = task.StatusExpired
		p.currentSize -= p.sizes[id]
		delete(p.sizes, id)
		delete(p.items, id)
		expired = append(expired, cloneTask(t))
	}
	return expired
}

func (p *Pool) Remove(id [32]byte) {
	p.mu.Lock()
	if _, ok := p.items[id]; ok {
		p.currentSize -= p.sizes[id]
		delete(p.sizes, id)
		delete(p.items, id)
	}
	p.mu.Unlock()
}

func (p *Pool) Size() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return len(p.items)
}

func (p *Pool) MemorySize() int64 {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.currentSize
}

func (p *Pool) List() []*task.Task {
	p.mu.Lock()
	defer p.mu.Unlock()
	out := make([]*task.Task, 0, len(p.items))
	for _, t := range p.items {
		out = append(out, cloneTask(t))
	}
	return out
}

// Release returns a claimed task to Pending so another miner can claim it.
func (p *Pool) Release(id [32]byte) *task.Task {
	p.mu.Lock()
	defer p.mu.Unlock()
	if t, ok := p.items[id]; ok {
		t.Status = task.StatusPending
		t.Worker = nil
		t.ResultHash = [32]byte{}
		t.ResultRef = ""
		t.Proof = nil
		p.refreshSizeLocked(t)
		return cloneTask(t)
	}
	return nil
}
