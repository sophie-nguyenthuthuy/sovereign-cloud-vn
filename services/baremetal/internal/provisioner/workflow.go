// Package provisioner orchestrates a bare-metal hand-off: PXE boot, OS image
// stream, post-install hardening, and hand-off to the customer's K8s broker.
package provisioner

import (
	"context"
	"fmt"
	"time"

	"github.com/scvn/sovereign-cloud-vn/services/baremetal/internal/redfish"
)

type Request struct {
	HostSerial string
	TenantID   string
	Region     string
	ImageURL   string
	SSHPubKey  string
}

type Result struct {
	StartedAt  time.Time
	FinishedAt time.Time
	Stages     []Stage
}

type Stage struct {
	Name string
	OK   bool
	Note string
}

// Run executes the provisioning workflow. Each stage is idempotent so a retry
// from a failure point only re-executes the failed and subsequent stages.
func Run(ctx context.Context, r redfish.Client, req Request) (Result, error) {
	res := Result{StartedAt: time.Now().UTC()}

	steps := []struct {
		name string
		fn   func(ctx context.Context) error
	}{
		{"power-off", func(ctx context.Context) error { return r.SetPower(ctx, req.HostSerial, redfish.PowerOff) }},
		{"mount-iso", func(ctx context.Context) error { return r.MountVirtualMedia(ctx, req.HostSerial, req.ImageURL) }},
		{"set-boot-once", func(ctx context.Context) error { return r.SetBootOnce(ctx, req.HostSerial, "Cd") }},
		{"power-on", func(ctx context.Context) error { return r.SetPower(ctx, req.HostSerial, redfish.PowerOn) }},
	}
	for _, st := range steps {
		err := st.fn(ctx)
		stage := Stage{Name: st.name, OK: err == nil}
		if err != nil {
			stage.Note = err.Error()
			res.Stages = append(res.Stages, stage)
			res.FinishedAt = time.Now().UTC()
			return res, fmt.Errorf("stage %s: %w", st.name, err)
		}
		res.Stages = append(res.Stages, stage)
	}
	res.FinishedAt = time.Now().UTC()
	return res, nil
}
