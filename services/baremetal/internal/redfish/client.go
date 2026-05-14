// Package redfish wraps a Redfish-API client for BMC operations.
//
// Hosts are addressed by management IP + creds stored in a sealed Vault path
// (vault://baremetal/<region>/<rack>/<host>/bmc). This package intentionally
// keeps the surface narrow: power control, boot order, virtual-media mount.
package redfish

import (
	"context"
	"errors"
)

type Power string

const (
	PowerOn       Power = "On"
	PowerOff      Power = "Off"
	PowerCycle    Power = "ForceRestart"
	PowerGraceful Power = "GracefulShutdown"
)

type Client interface {
	PowerState(ctx context.Context, host string) (Power, error)
	SetPower(ctx context.Context, host string, p Power) error
	MountVirtualMedia(ctx context.Context, host, isoURL string) error
	UnmountVirtualMedia(ctx context.Context, host string) error
	SetBootOnce(ctx context.Context, host, target string) error
}

// ErrNotImplemented is the placeholder returned by StubClient.
var ErrNotImplemented = errors.New("redfish: not implemented in stub")

type StubClient struct{}

func (StubClient) PowerState(context.Context, string) (Power, error) { return PowerOff, ErrNotImplemented }
func (StubClient) SetPower(context.Context, string, Power) error      { return ErrNotImplemented }
func (StubClient) MountVirtualMedia(context.Context, string, string) error {
	return ErrNotImplemented
}
func (StubClient) UnmountVirtualMedia(context.Context, string) error { return ErrNotImplemented }
func (StubClient) SetBootOnce(context.Context, string, string) error { return ErrNotImplemented }
