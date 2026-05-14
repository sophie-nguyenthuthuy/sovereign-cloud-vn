// Package audit builds a tamper-evident append-only audit log.
//
// Each record carries:
//   - id            (ULID, monotonic, includes time)
//   - actor, action, resource, region, outcome, attributes
//   - prev_hash     SHA-256 of the previous record in the same chain
//   - hash          SHA-256 of the canonical form of this record
//   - signature     ed25519 over hash, by the region's audit-signer key
//
// Daily attestation publishes the chain head (hash + index) to evidence storage
// and a tenant-visible API. Any tampering breaks the chain on the next read.
package audit

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sort"
	"time"

	"github.com/oklog/ulid/v2"
)

type Outcome string

const (
	OutcomeAllow Outcome = "ALLOW"
	OutcomeDeny  Outcome = "DENY"
	OutcomeError Outcome = "ERROR"
)

type Event struct {
	ID         ulid.ULID         `json:"id"`
	At         time.Time         `json:"at"`
	Actor      string            `json:"actor"`
	Action     string            `json:"action"`
	Resource   string            `json:"resource"`
	Region     string            `json:"region"`
	Outcome    Outcome           `json:"outcome"`
	Attributes map[string]string `json:"attributes,omitempty"`
	PrevHash   string            `json:"prev_hash"`
	Hash       string            `json:"hash"`
	Signature  string            `json:"signature"`
}

// canonicalBytes returns a deterministic JSON encoding of the audit-relevant
// fields (everything except Hash and Signature).
func (e *Event) canonicalBytes() ([]byte, error) {
	type c struct {
		ID         string            `json:"id"`
		At         string            `json:"at"`
		Actor      string            `json:"actor"`
		Action     string            `json:"action"`
		Resource   string            `json:"resource"`
		Region     string            `json:"region"`
		Outcome    string            `json:"outcome"`
		Attributes map[string]string `json:"attributes,omitempty"`
		PrevHash   string            `json:"prev_hash"`
	}
	attrs := e.Attributes
	if attrs != nil {
		sorted := make(map[string]string, len(attrs))
		keys := make([]string, 0, len(attrs))
		for k := range attrs {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			sorted[k] = attrs[k]
		}
		attrs = sorted
	}
	return json.Marshal(c{
		ID:         e.ID.String(),
		At:         e.At.UTC().Format(time.RFC3339Nano),
		Actor:      e.Actor,
		Action:     e.Action,
		Resource:   e.Resource,
		Region:     e.Region,
		Outcome:    string(e.Outcome),
		Attributes: attrs,
		PrevHash:   e.PrevHash,
	})
}

// Seal computes Hash and Signature.
func (e *Event) Seal(signer ed25519.PrivateKey) error {
	b, err := e.canonicalBytes()
	if err != nil {
		return err
	}
	sum := sha256.Sum256(b)
	e.Hash = hex.EncodeToString(sum[:])
	sig := ed25519.Sign(signer, sum[:])
	e.Signature = hex.EncodeToString(sig)
	return nil
}

// Verify checks the hash and signature against the chain.
func (e *Event) Verify(pub ed25519.PublicKey) error {
	b, err := e.canonicalBytes()
	if err != nil {
		return err
	}
	sum := sha256.Sum256(b)
	if hex.EncodeToString(sum[:]) != e.Hash {
		return fmt.Errorf("audit: hash mismatch")
	}
	sig, err := hex.DecodeString(e.Signature)
	if err != nil {
		return fmt.Errorf("audit: bad signature encoding: %w", err)
	}
	if !ed25519.Verify(pub, sum[:], sig) {
		return fmt.Errorf("audit: signature failed verification")
	}
	return nil
}

// NewEvent builds an event with a freshly minted ULID.
func NewEvent(actor, action, resource, region string, outcome Outcome, attrs map[string]string) Event {
	return Event{
		ID:         ulid.Make(),
		At:         time.Now().UTC(),
		Actor:      actor,
		Action:     action,
		Resource:   resource,
		Region:     region,
		Outcome:    outcome,
		Attributes: attrs,
	}
}
