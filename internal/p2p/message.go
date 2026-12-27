package p2p

import (
    "encoding/json"
    "errors"
    "fmt"

    "github.com/ucn/ucn/internal/crypto"
)

type MsgType string

const (
    MsgTx      MsgType = "tx"
    MsgBlock   MsgType = "block"
    MsgGetBlk  MsgType = "getblk"
    MsgBlkResp MsgType = "blkresp"
)

var ErrBadSignature = errors.New("p2p: bad signature")

type Envelope struct {
    Type      MsgType         `json:"type"`
    Payload   json.RawMessage `json:"payload"`
    SenderPub []byte          `json:"sender_pub"`
    Signature []byte          `json:"signature"`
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
    sig, err := crypto.MLDSA65Sign(kp, h[:], "ucn/p2p/v1")
    if err != nil { return err }
    e.Signature = sig
    return nil
}

func (e *Envelope) Verify() error {
    if len(e.SenderPub) == 0 || len(e.Signature) == 0 { return ErrBadSignature }
    pub, err := crypto.MLDSA65PublicKeyFromBytes(e.SenderPub)
    if err != nil { return ErrBadSignature }
    h := e.payloadHash()
    if err := crypto.MLDSA65Verify(pub, h[:], e.Signature, "ucn/p2p/v1"); err != nil {
        return fmt.Errorf("%w: %v", ErrBadSignature, err)
    }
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
