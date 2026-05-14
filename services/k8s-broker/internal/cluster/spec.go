// Package cluster contains the desired-state model for managed K8s clusters.
//
// The broker turns Spec -> CAPI (Cluster API) manifests, applies them to the
// management cluster, and reports back Status.
package cluster

import (
	"errors"
	"fmt"
)

// Spec is what the customer asks for.
type Spec struct {
	TenantID         string
	Name             string
	Region           string
	KubernetesVer    string // e.g. "v1.30.2"
	ControlPlaneSize string // small/medium/large
	NodePools        []NodePool
	HighAvailability bool
}

type NodePool struct {
	Name        string
	NodeSKU     string // e.g. k8s.worker.4vcpu-16gb
	Replicas    int
	AutoScaling *AutoScaling
}

type AutoScaling struct {
	MinReplicas int
	MaxReplicas int
}

func (s Spec) Validate() error {
	if s.Name == "" {
		return errors.New("name required")
	}
	if s.Region == "" {
		return errors.New("region required")
	}
	if s.KubernetesVer == "" {
		return errors.New("kubernetes_version required")
	}
	if len(s.NodePools) == 0 {
		return errors.New("at least one node pool is required")
	}
	for i, np := range s.NodePools {
		if np.Name == "" {
			return fmt.Errorf("node pool %d: name required", i)
		}
		if np.Replicas <= 0 && np.AutoScaling == nil {
			return fmt.Errorf("node pool %s: replicas or auto-scaling required", np.Name)
		}
	}
	return nil
}
