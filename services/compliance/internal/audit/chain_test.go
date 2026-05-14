package audit

import (
	"crypto/ed25519"
	"crypto/rand"
	"testing"
)

func TestSealAndVerify(t *testing.T) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	e := NewEvent("user:alice", "k8s.cluster.create", "urn:scvn:vn-hn-1:tenant:abc:cluster:c1", "vn-hn-1", OutcomeAllow, map[string]string{"size": "small"})
	e.PrevHash = "0000000000000000000000000000000000000000000000000000000000000000"
	if err := e.Seal(priv); err != nil {
		t.Fatal(err)
	}
	if err := e.Verify(pub); err != nil {
		t.Fatalf("verify: %v", err)
	}

	// Tamper attempt:
	e.Actor = "user:mallory"
	if err := e.Verify(pub); err == nil {
		t.Fatal("expected verification to fail after tampering")
	}
}
