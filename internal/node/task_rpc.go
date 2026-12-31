package node

import (
	"errors"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"strings"
	"time"

	"github.com/ucn/ucn/internal/crypto"
	"github.com/ucn/ucn/internal/p2p"
	"github.com/ucn/ucn/internal/task"
	"github.com/ucn/ucn/internal/taskpool"
	"github.com/ucn/ucn/internal/state"
)

func (n *Node) serveTask(mux *http.ServeMux) {
	mux.HandleFunc("/task/submit", n.handleTaskSubmit)
	mux.HandleFunc("/task/list", n.handleTaskList)
	mux.HandleFunc("/task/get", n.handleTaskGet)
}

func stripHexPrefix(s string) string {
	s = strings.TrimPrefix(s, "0x")
	s = strings.TrimPrefix(s, "0X")
	return s
}


func (n *Node) validatePendingTask(tk *task.Task) error {
	if err := tk.ValidatePending(); err != nil { return err }
	var payload struct {
		A []uint32 `json:"a"`
		B []uint32 `json:"b"`
	}
	if err := json.Unmarshal([]byte(tk.PayloadRef), &payload); err != nil {
		return fmt.Errorf("invalid matrix payload: %w", err)
	}
	if len(payload.A) == 0 || len(payload.A) != len(payload.B) {
		return fmt.Errorf("matrix inputs must have equal non-zero lengths")
	}
	dim := int(math.Sqrt(float64(len(payload.A))))
	if dim*dim != len(payload.A) {
		return fmt.Errorf("matrix payload must be square")
	}
	if dim < n.cfg.Params.MinDim || dim > n.cfg.Params.MaxDim {
		return fmt.Errorf("matrix dimension %d outside [%d,%d]", dim, n.cfg.Params.MinDim, n.cfg.Params.MaxDim)
	}
	return nil
}

func (n *Node) handleTaskSubmit(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		Type        uint8  `json:"type"`
		CreatorHex  string `json:"creator_hex"`
		NonceHex    string `json:"nonce_hex"`
		PayloadHex  string `json:"payload_hex"`
		MetaHex     string `json:"meta_hex"`
		DeadlineSec int64  `json:"deadline_sec"`
	}
	if err := decodeJSONBody(w, r, &req, 4<<20); err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			http.Error(w, "task request exceeds the 4 MiB limit", http.StatusRequestEntityTooLarge)
			return
		}
		http.Error(w, "bad json", http.StatusBadRequest)
		return
	}
	if task.TaskType(req.Type) != task.TaskTypeMatMul {
		http.Error(w, "only type=1 (MatMul) is supported", http.StatusNotImplemented)
		return
	}
	creator, err := hex.DecodeString(stripHexPrefix(req.CreatorHex))
	if err != nil || len(creator) == 0 {
		http.Error(w, "bad creator_hex", http.StatusBadRequest)
		return
	}
	if _, err := crypto.MLDSA65PublicKeyFromBytes(creator); err != nil {
		http.Error(w, "invalid creator pubkey: "+err.Error(), http.StatusBadRequest)
		return
	}
	var nonce []byte
	if req.NonceHex == "" {
		nonce = make([]byte, 32)
		if _, err := rand.Read(nonce); err != nil {
			http.Error(w, "rand: "+err.Error(), http.StatusInternalServerError)
			return
		}
	} else {
		nonce, err = hex.DecodeString(stripHexPrefix(req.NonceHex))
		if err != nil {
			http.Error(w, "bad nonce_hex", http.StatusBadRequest)
			return
		}
		if err := crypto.ValidateCommitmentNonce(nonce); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
	}
	if len(req.PayloadHex) > 4<<20 {
		http.Error(w, "payload exceeds the 2 MiB limit", http.StatusRequestEntityTooLarge)
		return
	}
	payload, err := hex.DecodeString(stripHexPrefix(req.PayloadHex))
	if err != nil || len(payload) == 0 {
		http.Error(w, "bad payload_hex", http.StatusBadRequest)
		return
	}
	var chk struct {
		A []uint32 `json:"a"`
		B []uint32 `json:"b"`
	}
	if err := json.Unmarshal(payload, &chk); err != nil {
		http.Error(w, "payload must be JSON {a:[...], b:[...]}", http.StatusBadRequest)
		return
	}
	if len(chk.A) == 0 || len(chk.A) != len(chk.B) {
		http.Error(w, "matrix a and b must have same non-zero length", http.StatusBadRequest)
		return
	}
	dim := int(math.Sqrt(float64(len(chk.A))))
	if dim*dim != len(chk.A) {
		http.Error(w, "matrix must be square (n*n)", http.StatusBadRequest)
		return
	}
	if dim < n.cfg.Params.MinDim || dim > n.cfg.Params.MaxDim {
		http.Error(w, fmt.Sprintf("dim %d outside [%d,%d]", dim, n.cfg.Params.MinDim, n.cfg.Params.MaxDim), http.StatusBadRequest)
		return
	}
	if len(req.MetaHex) > 128<<10 {
		http.Error(w, "metadata exceeds the 64 KiB limit", http.StatusRequestEntityTooLarge)
		return
	}
	meta := []byte{}
	if req.MetaHex != "" {
		meta, err = hex.DecodeString(stripHexPrefix(req.MetaHex))
		if err != nil {
			http.Error(w, "bad meta_hex", http.StatusBadRequest)
			return
		}
	}
	deadline := time.Duration(req.DeadlineSec) * time.Second
	if deadline <= 0 {
		deadline = time.Hour
	}
	if deadline > 24*time.Hour {
		deadline = 24 * time.Hour
	}
	tk, err := task.NewTask(task.TaskTypeMatMul, creator, nonce, payload, meta, string(payload), "", "", deadline)
	if err != nil {
		http.Error(w, "create task: "+err.Error(), http.StatusBadRequest)
		return
	}
	if err := n.validatePendingTask(tk); err != nil {
		http.Error(w, "invalid task: "+err.Error(), http.StatusBadRequest)
		return
	}
	env, err := p2p.NewEnvelope(n.cfg.Identity, p2p.MsgTask, tk)
	if err != nil {
		http.Error(w, "task announcement: "+err.Error(), http.StatusInternalServerError)
		return
	}
	if err := n.pool.Add(tk); err != nil {
		switch {
		case errors.Is(err, taskpool.ErrDuplicate):
			http.Error(w, "task already exists", http.StatusConflict)
		case errors.Is(err, taskpool.ErrFull):
			http.Error(w, "task queue is at capacity", http.StatusServiceUnavailable)
		default:
			http.Error(w, "invalid task", http.StatusBadRequest)
		}
		return
	}
	if err := n.store.PutTaskIfAbsent(tk); err != nil {
		n.pool.Remove(tk.ID)
		if errors.Is(err, state.ErrConflict) {
			http.Error(w, "task already exists", http.StatusConflict)
			return
		}
		http.Error(w, "persist task: "+err.Error(), http.StatusInternalServerError)
		return
	}
	n.mu.Lock()
	fresh := n.markTaskSeenLocked(tk.ID)
	n.mu.Unlock()
	if !fresh {
		n.pool.Remove(tk.ID)
		http.Error(w, "duplicate task", http.StatusConflict)
		return
	}
	n.host.Broadcast(r.Context(), env)
	writeJSON(w, 200, map[string]any{
		"id":           hex.EncodeToString(tk.ID[:]),
		"type":         tk.Type,
		"dim":          dim,
		"created_at":   tk.CreatedAt,
		"deadline":     tk.Deadline,
		"payload_size": len(payload),
	})
}

func (n *Node) handleTaskList(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method", http.StatusMethodNotAllowed)
		return
	}
	tasks := n.pool.List()
	type row struct {
		ID        string `json:"id"`
		Type      uint8  `json:"type"`
		Status    uint8  `json:"status"`
		Creator   string `json:"creator"`
		Worker    string `json:"worker,omitempty"`
		CreatedAt int64  `json:"created_at"`
		Deadline  int64  `json:"deadline"`
	}
	out := make([]row, 0, len(tasks))
	for _, t := range tasks {
		out = append(out, row{
			ID:        hex.EncodeToString(t.ID[:]),
			Type:      uint8(t.Type),
			Status:    uint8(t.Status),
			Creator:   hex.EncodeToString(t.Creator),
			Worker:    hex.EncodeToString(t.Worker),
			CreatedAt: t.CreatedAt,
			Deadline:  t.Deadline,
		})
	}
	writeJSON(w, 200, map[string]any{"tasks": out, "count": len(out)})
}

func (n *Node) handleTaskGet(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method", http.StatusMethodNotAllowed)
		return
	}
	idHex := r.URL.Query().Get("id")
	if idHex == "" {
		http.Error(w, "missing ?id=", http.StatusBadRequest)
		return
	}
	idBytes, err := hex.DecodeString(stripHexPrefix(idHex))
	if err != nil || len(idBytes) != 32 {
		http.Error(w, "bad id", http.StatusBadRequest)
		return
	}
	var id [32]byte
	copy(id[:], idBytes)
	tk, err := n.store.GetTask(id)
	if err != nil {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	writeJSON(w, 200, map[string]any{
		"id":          hex.EncodeToString(tk.ID[:]),
		"type":        uint8(tk.Type),
		"status":      uint8(tk.Status),
		"creator":     hex.EncodeToString(tk.Creator),
		"worker":      hex.EncodeToString(tk.Worker),
		"created_at":  tk.CreatedAt,
		"deadline":    tk.Deadline,
		"result_hash": hex.EncodeToString(tk.ResultHash[:]),
	})
}
