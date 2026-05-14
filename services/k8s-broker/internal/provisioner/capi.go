// Package provisioner renders CAPI manifests for a desired cluster Spec.
package provisioner

import (
	"bytes"
	"fmt"
	"text/template"

	"github.com/scvn/sovereign-cloud-vn/services/k8s-broker/internal/cluster"
)

// Render emits a YAML manifest for the cluster.
func Render(s cluster.Spec) (string, error) {
	tpl, err := template.New("cluster").Parse(clusterTemplate)
	if err != nil {
		return "", err
	}
	var buf bytes.Buffer
	if err := tpl.Execute(&buf, s); err != nil {
		return "", fmt.Errorf("render: %w", err)
	}
	return buf.String(), nil
}

const clusterTemplate = `
apiVersion: cluster.x-k8s.io/v1beta1
kind: Cluster
metadata:
  name: {{ .Name }}
  namespace: tenant-{{ .TenantID }}
  labels:
    scvn.io/tenant: "{{ .TenantID }}"
    scvn.io/region: "{{ .Region }}"
spec:
  clusterNetwork:
    services:
      cidrBlocks: ["10.96.0.0/12"]
    pods:
      cidrBlocks: ["10.244.0.0/16"]
  topology:
    class: scvn-{{ .Region }}-cp-{{ .ControlPlaneSize }}
    version: {{ .KubernetesVer }}
    controlPlane:
      replicas: {{ if .HighAvailability }}3{{ else }}1{{ end }}
    workers:
      machineDeployments:
{{- range .NodePools }}
        - class: scvn-worker
          name: {{ .Name }}
          replicas: {{ .Replicas }}
{{- end }}
`
