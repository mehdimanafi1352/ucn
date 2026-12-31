package crypto

import "testing"

func TestValidateCommitmentNonceBounds(t *testing.T) {
	for _, size := range []int{16, 32, MaxCommitmentNonceBytes} {
		if err := ValidateCommitmentNonce(make([]byte, size)); err != nil {
			t.Fatalf("nonce size %d rejected: %v", size, err)
		}
	}
	for _, size := range []int{0, 15, MaxCommitmentNonceBytes + 1} {
		if err := ValidateCommitmentNonce(make([]byte, size)); err == nil {
			t.Fatalf("nonce size %d unexpectedly accepted", size)
		}
	}
}
