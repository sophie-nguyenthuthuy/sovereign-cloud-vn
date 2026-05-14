// Package templates renders Vietnamese-law contract templates with tenant data.
//
// Templates live under services/contracts/templates as Go text/template files
// with .vi.tmpl extension. They render to Markdown, which is then converted to
// signed PDF by a downstream service.
package templates

import (
	"bytes"
	"embed"
	"errors"
	"fmt"
	"text/template"
)

//go:embed all:*.vi.tmpl
var fs embed.FS

// Tenant carries the variables every contract template expects.
type Tenant struct {
	LegalName    string // Tên pháp lý
	TaxCode      string // Mã số thuế
	AddressVI    string
	RepName      string // Người đại diện
	RepPosition  string
	Region       string
	SignedDateVI string // 14 tháng 5 năm 2026
}

func Render(name string, t Tenant) (string, error) {
	if t.LegalName == "" {
		return "", errors.New("tenant.LegalName required")
	}
	raw, err := fs.ReadFile(name + ".vi.tmpl")
	if err != nil {
		return "", fmt.Errorf("template %s: %w", name, err)
	}
	tpl, err := template.New(name).Parse(string(raw))
	if err != nil {
		return "", err
	}
	var buf bytes.Buffer
	if err := tpl.Execute(&buf, t); err != nil {
		return "", err
	}
	return buf.String(), nil
}
