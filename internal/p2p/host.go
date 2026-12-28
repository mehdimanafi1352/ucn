package p2p

import (
	"context"
	"crypto/rand"
	"fmt"
	"io"
	"os"
	"sync"
	"time"

	"github.com/libp2p/go-libp2p"
	libp2pcrypto "github.com/libp2p/go-libp2p/core/crypto"
	"github.com/libp2p/go-libp2p/core/host"
	"github.com/libp2p/go-libp2p/core/network"
	"github.com/libp2p/go-libp2p/core/peer"
	"github.com/multiformats/go-multiaddr"
	"github.com/shurlinet/shurli/pkg/sdk/pqnoise"
	"github.com/ucn/ucn/internal/crypto"
)

const (
	MaxP2PMessageBytes = 8 << 20
	MaxConcurrentInboundStreams = 8
)

type Handler func(ctx context.Context, from peer.ID, env *Envelope)

type HostConfig struct {
	ListenAddrs  []string
	Identity     *crypto.MLDSAKeyPair
	IdentityPath string // path to Ed25519 identity file (optional)
}

type Host struct {
	H            host.Host
	Identity     *crypto.MLDSAKeyPair
	IdentityPath string // path to Ed25519 identity file (optional)
	rl           *rateLimiter
	inboundSem   chan struct{}
	handlers     map[MsgType]Handler
	mu           sync.RWMutex
}

func NewHost(ctx context.Context, cfg HostConfig) (*Host, error) {
	idPriv, err := loadOrCreateEd25519Identity(cfg.IdentityPath)
	if err != nil {
		return nil, fmt.Errorf("derive libp2p identity: %w", err)
	}
	opts := []libp2p.Option{
		libp2p.ListenAddrStrings(cfg.ListenAddrs...),
		libp2p.Identity(idPriv),
		libp2p.DefaultTransports,
		libp2p.Security(pqnoise.ID, pqnoise.New),
		libp2p.DefaultMuxers,
		libp2p.NATPortMap(),
		libp2p.EnableHolePunching(),
		libp2p.EnableRelay(),
	}
	h, err := libp2p.New(opts...)
	if err != nil {
		return nil, fmt.Errorf("libp2p new: %w", err)
	}
	host := &Host{
		H:        h,
		Identity: cfg.Identity,
		rl:         newRateLimiter(64, 16),
		inboundSem: make(chan struct{}, MaxConcurrentInboundStreams),
		handlers:   make(map[MsgType]Handler),
	}
	h.SetStreamHandler("/ucn/1.0.0", host.onStream)
	return host, nil
}

func (h *Host) Close() error                 { return h.H.Close() }
func (h *Host) Addrs() []multiaddr.Multiaddr { return h.H.Addrs() }
func (h *Host) PeerID() peer.ID              { return h.H.ID() }

func (h *Host) Register(t MsgType, fn Handler) {
	h.mu.Lock()
	h.handlers[t] = fn
	h.mu.Unlock()
}

func (h *Host) Connect(ctx context.Context, addr string) error {
	ma, err := multiaddr.NewMultiaddr(addr)
	if err != nil {
		return err
	}
	info, err := peer.AddrInfoFromP2pAddr(ma)
	if err != nil {
		return err
	}
	return h.H.Connect(ctx, *info)
}

func (h *Host) Broadcast(ctx context.Context, env *Envelope) {
	data, err := env.Encode()
	if err != nil {
		return
	}
	for _, p := range h.H.Network().Peers() {
		go h.sendTo(ctx, p, data)
	}
}

func (h *Host) SendTo(ctx context.Context, p peer.ID, env *Envelope) error {
	data, err := env.Encode()
	if err != nil {
		return err
	}
	return h.sendTo(ctx, p, data)
}

func (h *Host) sendTo(ctx context.Context, p peer.ID, data []byte) error {
	if len(data) == 0 || len(data) > MaxP2PMessageBytes {
		return fmt.Errorf("p2p message size %d exceeds limit %d", len(data), MaxP2PMessageBytes)
	}
	s, err := h.H.NewStream(ctx, p, "/ucn/1.0.0")
	if err != nil {
		return err
	}
	defer s.Close()
	_ = s.SetDeadline(time.Now().Add(15 * time.Second))
	buf := make([]byte, 4+len(data))
	buf[0] = byte(len(data) >> 24)
	buf[1] = byte(len(data) >> 16)
	buf[2] = byte(len(data) >> 8)
	buf[3] = byte(len(data))
	copy(buf[4:], data)
	return writeFull(s, buf)
}

func (h *Host) onStream(s network.Stream) {
	defer s.Close()
	select {
	case h.inboundSem <- struct{}{}:
		defer func() { <-h.inboundSem }()
	default:
		return
	}
	_ = s.SetDeadline(time.Now().Add(15 * time.Second))
	remote := s.Conn().RemotePeer()
	if !h.rl.allow(remote.String()) {
		return
	}
	hdr := make([]byte, 4)
	if _, err := readFull(s, hdr); err != nil {
		return
	}
	n := int(hdr[0])<<24 | int(hdr[1])<<16 | int(hdr[2])<<8 | int(hdr[3])
	if n <= 0 || n > MaxP2PMessageBytes {
		return
	}
	body := make([]byte, n)
	if _, err := readFull(s, body); err != nil {
		return
	}
	env, err := DecodeEnvelope(body)
	if err != nil {
		return
	}
	h.mu.RLock()
	fn := h.handlers[env.Type]
	h.mu.RUnlock()
	if fn != nil {
		fn(context.Background(), remote, env)
	}
}

func readFull(s network.Stream, buf []byte) (int, error) {
	return io.ReadFull(s, buf)
}

// writeFull handles legal short writes and rejects writers that make no progress.
func writeFull(w io.Writer, buf []byte) error {
	for len(buf) > 0 {
		n, err := w.Write(buf)
		if n > 0 {
			buf = buf[n:]
		}
		if err != nil {
			return err
		}
		if n == 0 {
			return io.ErrShortWrite
		}
	}
	return nil
}

func loadOrCreateEd25519Identity(path string) (libp2pcrypto.PrivKey, error) {
	if path == "" {
		// fallback: generate ephemeral key (lost on restart)
		priv, _, err := libp2pcrypto.GenerateEd25519Key(rand.Reader)
		if err != nil {
			return nil, err
		}
		return priv, nil
	}
	data, err := os.ReadFile(path)
	if err == nil {
		return libp2pcrypto.UnmarshalPrivateKey(data)
	}
	if !os.IsNotExist(err) {
		return nil, err
	}
	priv, _, err := libp2pcrypto.GenerateEd25519Key(rand.Reader)
	if err != nil {
		return nil, err
	}
	data, err = libp2pcrypto.MarshalPrivateKey(priv)
	if err != nil {
		return nil, err
	}
	if err := os.WriteFile(path, data, 0o600); err != nil {
		return nil, err
	}
	return priv, nil
}
