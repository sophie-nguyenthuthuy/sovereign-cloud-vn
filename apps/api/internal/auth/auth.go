// Package auth verifies bearer JWTs and exposes principal information.
package auth

import (
	"context"
	"crypto/ed25519"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"fmt"

	"github.com/golang-jwt/jwt/v5"
)

type ctxKey struct{}

type Principal struct {
	TenantID string
	Subject  string
	Region   string
	Scopes   []string
}

type Verifier struct {
	pubkey ed25519.PublicKey
}

func NewVerifier(pemKey string) (*Verifier, error) {
	block, _ := pem.Decode([]byte(pemKey))
	if block == nil {
		return nil, errors.New("invalid PEM for jwt public key")
	}
	pub, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err != nil {
		return nil, fmt.Errorf("parse pubkey: %w", err)
	}
	ed, ok := pub.(ed25519.PublicKey)
	if !ok {
		return nil, errors.New("jwt public key must be ed25519")
	}
	return &Verifier{pubkey: ed}, nil
}

type claims struct {
	jwt.RegisteredClaims
	Tenant string   `json:"tenant"`
	Region string   `json:"region"`
	Scopes []string `json:"scopes"`
}

func (v *Verifier) Verify(raw string) (*Principal, error) {
	tok, err := jwt.ParseWithClaims(raw, &claims{}, func(t *jwt.Token) (any, error) {
		if t.Method != jwt.SigningMethodEdDSA {
			return nil, fmt.Errorf("unexpected signing method %s", t.Method.Alg())
		}
		return v.pubkey, nil
	})
	if err != nil {
		return nil, err
	}
	c, ok := tok.Claims.(*claims)
	if !ok || !tok.Valid {
		return nil, errors.New("invalid token")
	}
	return &Principal{
		TenantID: c.Tenant,
		Subject:  c.Subject,
		Region:   c.Region,
		Scopes:   c.Scopes,
	}, nil
}

func With(ctx context.Context, p *Principal) context.Context {
	return context.WithValue(ctx, ctxKey{}, p)
}

func From(ctx context.Context) (*Principal, bool) {
	p, ok := ctx.Value(ctxKey{}).(*Principal)
	return p, ok
}

func (p *Principal) HasScope(s string) bool {
	for _, x := range p.Scopes {
		if x == s {
			return true
		}
	}
	return false
}
