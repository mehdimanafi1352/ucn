package p2p

import (
	"crypto/rand"
	"testing"

	libp2pcrypto "github.com/libp2p/go-libp2p/core/crypto"
	"github.com/libp2p/go-libp2p/core/peer"
	"github.com/ucn/ucn/internal/crypto"
)

func TestEnvelopeTransportIdentityBinding(t *testing.T) {
	chainID := "ucn-testnet-1"
	mldsa, err := crypto.GenerateMLDSA65KeyPair()
	if err != nil { t.Fatal(err) }
	transport, _, err := libp2pcrypto.GenerateEd25519Key(rand.Reader)
	if err != nil { t.Fatal(err) }
	remote, err := peer.IDFromPrivateKey(transport)
	if err != nil { t.Fatal(err) }

	env, err := NewEnvelope(mldsa, MsgTx, map[string]string{"payload":"value"})
	if err != nil { t.Fatal(err) }
	if err := env.SignTransport(transport, chainID); err != nil { t.Fatal(err) }
	if err := env.Verify(); err != nil { t.Fatalf("ML-DSA verification: %v", err) }
	if err := env.VerifyTransport(chainID, remote); err != nil {
		t.Fatalf("valid transport proof rejected: %v", err)
	}
	if err := env.VerifyTransport("ucn-mainnet-1", remote); err == nil {
		t.Fatal("transport proof accepted for another chain")
	}
	other, _, err := libp2pcrypto.GenerateEd25519Key(rand.Reader)
	if err != nil { t.Fatal(err) }
	otherID, err := peer.IDFromPrivateKey(other)
	if err != nil { t.Fatal(err) }
	if err := env.VerifyTransport(chainID, otherID); err == nil {
		t.Fatal("transport proof accepted for a different peer")
	}
}

func TestEnvelopeTransportBindingRejectsMLDSAKeySubstitution(t *testing.T) {
	chainID := "ucn-testnet-1"
	mldsa, err := crypto.GenerateMLDSA65KeyPair()
	if err != nil { t.Fatal(err) }
	transport, _, err := libp2pcrypto.GenerateEd25519Key(rand.Reader)
	if err != nil { t.Fatal(err) }
	remote, err := peer.IDFromPrivateKey(transport)
	if err != nil { t.Fatal(err) }
	env, err := NewEnvelope(mldsa, MsgBlock, map[string]int{"height":7})
	if err != nil { t.Fatal(err) }
	if err := env.SignTransport(transport, chainID); err != nil { t.Fatal(err) }
	env.SenderPub = append([]byte(nil), env.SenderPub...)
	env.SenderPub[0] ^= 0x01
	if err := env.VerifyTransport(chainID, remote); err == nil {
		t.Fatal("transport proof accepted substituted ML-DSA sender key")
	}
}

func TestRelayCanRebindEnvelopeToNextHop(t *testing.T) {
	chainID := "ucn-testnet-1"
	origin, err := crypto.GenerateMLDSA65KeyPair()
	if err != nil { t.Fatal(err) }
	relay, err := crypto.GenerateMLDSA65KeyPair()
	if err != nil { t.Fatal(err) }
	transport, _, err := libp2pcrypto.GenerateEd25519Key(rand.Reader)
	if err != nil { t.Fatal(err) }
	remote, err := peer.IDFromPrivateKey(transport)
	if err != nil { t.Fatal(err) }
	original, err := NewEnvelope(origin, MsgTx, map[string]int{"nonce":1})
	if err != nil { t.Fatal(err) }
	// Relay preserves the signed payload but replaces the hop's sender proof.
	forwarded := &Envelope{Type: original.Type, Payload: append([]byte(nil), original.Payload...)}
	if err := forwarded.Sign(relay); err != nil { t.Fatal(err) }
	if err := forwarded.SignTransport(transport, chainID); err != nil { t.Fatal(err) }
	if err := forwarded.Verify(); err != nil { t.Fatal(err) }
	if err := forwarded.VerifyTransport(chainID, remote); err != nil { t.Fatal(err) }
	if string(forwarded.Payload) != string(original.Payload) {
		t.Fatal("relay changed message payload")
	}
}
