package p2p

import (
    "encoding/json"
    "errors"
    "fmt"

    libp2pcrypto "github.com/libp2p/go-libp2p/core/crypto"
    "github.com/libp2p/go-libp2p/core/peer"
    "github.com/ucn/ucn/internal/crypto"
)

type MsgType string

const (
    MsgTx      MsgType = "tx"
    MsgBlock   MsgType = "block"
    MsgGetBlk  MsgType = "getblk"
    MsgBlkResp MsgType = "blkresp"
    MsgTask    MsgType = "task"
)

var ErrBadSignature = errors.New("p2p: bad signature")

type Envelope struct {
    Type      MsgType         `json:"type"`
    Payload   json.RawMessage `json:"payload"`
    SenderPub []byte          `json:"sender_pub"`
    Signature []byte          `json:"signature"`
    TransportPub []byte        `json:"transport_pub"`
    TransportSig []byte        `json:"transport_sig"`
}

func (e *Envelope) payloadHash() [32]byte {
    buf := make([]byte, 0, 32+len(e.Payload))
    buf = append(buf, []byte(e.Type)...)
    buf = append(buf, e.Payload...)
    return crypto.SHA3_256(buf)
}

func (e *Envelope) Sign(kp *crypto.MLDSAKeyPair) error {
    e.SenderPub = kp.Public.Bytes()
    h := e.payloadHash()
    sig, err := crypto.MLDSA65Sign(kp, h[:], "ucn/p2p/v2")
    if err != nil { return err }
    e.Signature = sig
    return nil
}

func (e *Envelope) Verify() error {
    if len(e.SenderPub) == 0 || len(e.Signature) == 0 { return ErrBadSignature }
    pub, err := crypto.MLDSA65PublicKeyFromBytes(e.SenderPub)
    if err != nil { return ErrBadSignature }
    h := e.payloadHash()
    if err := crypto.MLDSA65Verify(pub, h[:], e.Signature, "ucn/p2p/v2"); err != nil {
        return fmt.Errorf("%w: %v", ErrBadSignature, err)
    }
    return nil
}


func (e *Envelope) transportDigest(chainID string) [32]byte {
    buf := make([]byte, 0, 128+len(chainID)+len(e.Type)+len(e.SenderPub)+len(e.Payload))
    buf = append(buf, []byte("ucn/p2p/transport-binding/v1")...)
    buf = append(buf, 0)
    buf = append(buf, []byte(chainID)...)
    buf = append(buf, 0)
    buf = append(buf, []byte(e.Type)...)
    buf = append(buf, 0)
    buf = append(buf, e.SenderPub...)
    h := e.payloadHash()
    buf = append(buf, h[:]...)
    return crypto.SHA3_256(buf)
}

// SignTransport binds the post-quantum envelope identity to the libp2p
// transport identity for this hop.
func (e *Envelope) SignTransport(priv libp2pcrypto.PrivKey, chainID string) error {
    if e == nil || priv == nil || chainID == "" || len(e.SenderPub) == 0 {
        return errors.New("p2p: missing transport binding inputs")
    }
    pub, err := libp2pcrypto.MarshalPublicKey(priv.GetPublic())
    if err != nil { return err }
    e.TransportPub = pub
    digest := e.transportDigest(chainID)
    sig, err := priv.Sign(digest[:])
    if err != nil { return err }
    e.TransportSig = sig
    return nil
}

// VerifyTransport ensures the envelope's ML-DSA sender key is bound to the
// authenticated libp2p peer that opened this stream.
func (e *Envelope) VerifyTransport(chainID string, remote peer.ID) error {
    if e == nil || chainID == "" || len(e.TransportPub) == 0 || len(e.TransportSig) == 0 {
        return errors.New("p2p: missing transport identity proof")
    }
    pub, err := libp2pcrypto.UnmarshalPublicKey(e.TransportPub)
    if err != nil { return fmt.Errorf("p2p: invalid transport public key: %w", err) }
    id, err := peer.IDFromPublicKey(pub)
    if err != nil || id != remote {
        return errors.New("p2p: transport identity does not match remote peer")
    }
    digest := e.transportDigest(chainID)
    ok, err := pub.Verify(digest[:], e.TransportSig)
    if err != nil { return err }
    if !ok { return errors.New("p2p: invalid transport signature") }
    return nil
}

func NewEnvelope(kp *crypto.MLDSAKeyPair, t MsgType, payload any) (*Envelope, error) {
    raw, err := json.Marshal(payload)
    if err != nil { return nil, err }
    e := &Envelope{Type: t, Payload: raw}
    if err := e.Sign(kp); err != nil { return nil, err }
    return e, nil
}

func (e *Envelope) Encode() ([]byte, error) { return json.Marshal(e) }

func DecodeEnvelope(data []byte) (*Envelope, error) {
    var e Envelope
    if err := json.Unmarshal(data, &e); err != nil { return nil, err }
    if err := e.Verify(); err != nil { return nil, err }
    return &e, nil
}
