package node

import (
	"context"
	"errors"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/ucn/ucn/internal/consensus"
	"github.com/ucn/ucn/internal/ledger"
)

var allowedOrigins = map[string]bool{
	"http://localhost:3000": true,
	"http://localhost:3100": true,
	"http://127.0.0.1:3100": true,
	"http://127.0.0.1:3000": true,
}

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
		w.Header().Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
		next.ServeHTTP(w, r)
	})
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		scheme := "http"
		if r.TLS != nil {
			scheme = "https"
		}
		sameOrigin := origin == scheme+"://"+r.Host
		allowed := origin == "" || sameOrigin || allowedOrigins[origin]
		if allowed && origin != "" {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Vary", "Origin")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		}
		if r.Method == "OPTIONS" {
			if allowed {
				w.WriteHeader(http.StatusOK)
			} else {
				http.Error(w, "forbidden origin", http.StatusForbidden)
			}
			return
		}
		if !allowed {
			http.Error(w, "forbidden origin", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func decodeJSONBody(w http.ResponseWriter, r *http.Request, dst any, maxBytes int64) error {
	r.Body = http.MaxBytesReader(w, r.Body, maxBytes)
	dec := json.NewDecoder(r.Body)
	if err := dec.Decode(dst); err != nil {
		return err
	}
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		if err == nil {
			return fmt.Errorf("multiple JSON values")
		}
		return err
	}
	return nil
}

func isLoopbackRPCAddr(addr string) bool {
	host, _, err := net.SplitHostPort(addr)
	if err != nil || host == "" {
		return false
	}
	if strings.EqualFold(host, "localhost") {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

func (n *Node) StartRPC(ctx context.Context, addr string, onReady ...func()) error {
	if !isLoopbackRPCAddr(addr) {
		return fmt.Errorf("RPC must bind to loopback; expose it only through an authenticated reverse proxy")
	}
	mux := http.NewServeMux()
	n.serveMine(mux)
	n.serveTask(mux)
	n.serveExplorer(mux)
	n.serveWallet(mux)
	n.serveUI(mux)

	mux.HandleFunc("/tx", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method", http.StatusMethodNotAllowed)
			return
		}
		var tx ledger.Transaction
		if err := decodeJSONBody(w, r, &tx, 1<<20); err != nil {
			var maxErr *http.MaxBytesError
			if errors.As(err, &maxErr) {
				http.Error(w, "transaction request too large", http.StatusRequestEntityTooLarge)
				return
			}
			http.Error(w, "bad json", http.StatusBadRequest)
			return
		}
		if err := n.SubmitTransaction(ctx, &tx); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		w.WriteHeader(200)
		fmt.Fprintln(w, "ok")
	})

	mux.HandleFunc("/block", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method", http.StatusMethodNotAllowed)
			return
		}
		var b consensus.Block
		if err := decodeJSONBody(w, r, &b, 4<<20); err != nil {
			var maxErr *http.MaxBytesError
			if errors.As(err, &maxErr) {
				http.Error(w, "block request too large", http.StatusRequestEntityTooLarge)
				return
			}
			http.Error(w, "bad json", http.StatusBadRequest)
			return
		}
		if err := n.SubmitBlock(ctx, &b); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		w.WriteHeader(200)
		fmt.Fprintln(w, "block accepted")
	})

	healthHandler := func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method", http.StatusMethodNotAllowed)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{
			"height":         n.Height(),
			"mempool":        n.MempoolSize(),
			"dim":            n.Dim(),
			"difficultyBits": n.paramsForHeight(n.Height() + 1).DifficultyBits,
			"peerID":         n.Host().PeerID().String(),
			"chain_id":       n.cfg.ChainID,
			"peers":          len(n.Host().H.Network().Peers()),
		})
	}
	mux.HandleFunc("/health", healthHandler)
	mux.HandleFunc("/health/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/health/" {
			http.NotFound(w, r)
			return
		}
		healthHandler(w, r)
	})

	mux.HandleFunc("/peers", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method", http.StatusMethodNotAllowed)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		var peers []string
		for _, p := range n.Host().H.Network().Peers() {
			peers = append(peers, p.String())
		}
		json.NewEncoder(w).Encode(map[string]any{"peers": peers})
	})

	mux.HandleFunc("/checkpoints/latest", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method", http.StatusMethodNotAllowed)
			return
		}
		cp, err := n.cpStore.Latest()
		if err != nil {
			http.Error(w, "no checkpoint yet", 404)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(cp)
	})
	// The bundled UI uses /api as its same-origin API base.
	// Strip the prefix and dispatch to the existing REST handlers.
	mux.Handle("/api/", http.StripPrefix("/api", mux))

	srv := &http.Server{
		Addr:              addr,
		Handler:           securityHeaders(corsMiddleware(mux)),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       90 * time.Second,
		MaxHeaderBytes:    64 << 10,
	}
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf("listen RPC on %s: %w", addr, err)
	}
	go func() { <-ctx.Done(); _ = srv.Shutdown(context.Background()) }()
	log.Printf("[rpc] listening on %s", addr)
	for _, callback := range onReady {
		if callback != nil {
			callback()
		}
	}
	if err := srv.Serve(listener); err != nil && err != http.ErrServerClosed {
		return err
	}
	return nil
}
