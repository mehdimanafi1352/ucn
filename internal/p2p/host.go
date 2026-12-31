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
    ChainID string
}

type Host struct {
	H            host.Host
	Identity     *crypto.MLDSAKeyPair
	IdentityPath string // path to Ed25519 identity file (optional)
	transportIdentity libp2pcrypto.PrivKey
	chainID string
	rl           *rateLimiter
	inboundSem   chan struct{}
	handlers     map[MsgType]Handler
	mu           sync.RWMutex
}

func NewHost(ctx context.Context, cfg HostConfig) (*Host, error) {
	if cfg.Identity == nil || cfg.ChainID == "" {
        return nil, fmt.Errorf("p2p: ML-DSA identity and chain ID are required")
    }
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
        IdentityPath: cfg.IdentityPath,
        transportIdentity: idPriv,
        chainID: cfg.ChainID,
		rl:       newRateLimiter(64, 16),
		inboundSem: make(chan struct{}, MaxConcurrentInboundStreams),
		handlers: make(map[MsgType]Handler),
	}
	h.SetStreamHandler("/ucn/2.0.0", host.onStream)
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
	h.BroadcastExcept(ctx, "", env)
}

// BroadcastExcept relays an authenticated envelope to every connected peer
// except the peer it was received from. The original signature is preserved.
func (h *Host) BroadcastExcept(ctx context.Context, except peer.ID, env *Envelope) {
	if env == nil {
		return
	}
	out, err := h.prepareEnvelope(env)
    if err != nil { return }
    data, err := out.Encode()
    if err != nil { return }
	for _, p := range h.H.Network().Peers() {
		if except != "" && p == except {
			continue
		}
		peerID := p
		go func() {
			_ = h.sendTo(ctx, peerID, data)
		}()
	}
}

// Peers returns a snapshot of currently connected peer IDs.
func (h *Host) Peers() []peer.ID {
	return append([]peer.ID(nil), h.H.Network().Peers()...)
}

func (h *Host) SendTo(ctx context.Context, p peer.ID, env *Envelope) error {
	out, err := h.prepareEnvelope(env)
    if err != nil { return err }
    data, err := out.Encode()
    if err != nil { return err }
    return h.sendTo(ctx, p, data)
}


func (h *Host) prepareEnvelope(env *Envelope) (*Envelope, error) {
    if env == nil { return nil, fmt.Errorf("p2p: nil envelope") }
    if h.Identity == nil || h.transportIdentity == nil || h.chainID == "" {
        return nil, fmt.Errorf("p2p: host identity binding is not configured")
    }
    // Every hop signs its own relay copy. The payload remains unchanged, while
    // the immediate transport peer and ML-DSA sender identity are bound.
    out := &Envelope{Type: env.Type, Payload: append([]byte(nil), env.Payload...)}
    if err := out.Sign(h.Identity); err != nil { return nil, err }
    if err := out.SignTransport(h.transportIdentity, h.chainID); err != nil { return nil, err }
    return out, nil
}

func (h *Host) sendTo(ctx context.Context, p peer.ID, data []byte) error {
	if len(data) == 0 || len(data) > MaxP2PMessageBytes {
		return fmt.Errorf("p2p message size %d exceeds limit %d", len(data), MaxP2PMessageBytes)
	}
	s, err := h.H.NewStream(ctx, p, "/ucn/2.0.0")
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
	if err != nil { return }
    if err := env.VerifyTransport(h.chainID, remote); err != nil { return }
	h.mu.RLock()
	fn := h.handlers[env.Type]
	h.mu.RUnlock()
	if fn != nil {
		fn(context.Background(), remote, env)
	}
}

func readFull(s network.Stream, buf []byte) (int, error) {
	total := 0
	for total < len(buf) {
		n, err := s.Read(buf[total:])
		total += n
		if err != nil {
			return total, err
		}
		if n == 0 {
			return total, io.ErrNoProgress
		}
	}
	return total, nil
}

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
