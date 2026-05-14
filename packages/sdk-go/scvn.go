// Package scvn is the public Go SDK for Sovereign Cloud VN.
//
// Usage:
//
//	c, err := scvn.New(scvn.Config{
//	    Endpoint: "https://api.vn-hn-1.scvn.example",
//	    Token:    os.Getenv("SCVN_TOKEN"),
//	})
//	if err != nil { ... }
//	clusters, err := c.Clusters.List(ctx, "tenant-id")
package scvn

import (
	"context"
	"errors"
	"net/http"
	"time"
)

type Config struct {
	Endpoint string
	Token    string
	HTTP     *http.Client
}

type Client struct {
	cfg      Config
	http     *http.Client
	Clusters ClustersAPI
	Invoices InvoicesAPI
}

func New(cfg Config) (*Client, error) {
	if cfg.Endpoint == "" || cfg.Token == "" {
		return nil, errors.New("scvn: endpoint and token required")
	}
	httpc := cfg.HTTP
	if httpc == nil {
		httpc = &http.Client{Timeout: 30 * time.Second}
	}
	c := &Client{cfg: cfg, http: httpc}
	c.Clusters = clustersAPI{c: c}
	c.Invoices = invoicesAPI{c: c}
	return c, nil
}

type ClustersAPI interface {
	List(ctx context.Context, tenantID string) ([]Cluster, error)
}

type InvoicesAPI interface {
	List(ctx context.Context, tenantID string) ([]Invoice, error)
}

type Cluster struct {
	ID, Name, Region, Status string
}

type Invoice struct {
	ID, Series string
	No         int64
	TotalVND   int64
}

type clustersAPI struct{ c *Client }

func (clustersAPI) List(context.Context, string) ([]Cluster, error) { return nil, nil }

type invoicesAPI struct{ c *Client }

func (invoicesAPI) List(context.Context, string) ([]Invoice, error) { return nil, nil }
