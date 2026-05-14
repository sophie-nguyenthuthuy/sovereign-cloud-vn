BEGIN;

CREATE TYPE cluster_status AS ENUM (
    'Pending', 'Provisioning', 'Running', 'Updating', 'Deleting', 'Failed'
);

CREATE TABLE clusters (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id           UUID NOT NULL REFERENCES tenants(id),
    region              TEXT NOT NULL REFERENCES regions(code),
    name                TEXT NOT NULL,
    kubernetes_version  TEXT NOT NULL,
    control_plane_size  TEXT NOT NULL,
    node_pool_count     INT NOT NULL CHECK (node_pool_count > 0),
    status              cluster_status NOT NULL DEFAULT 'Pending',
    created_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at          TIMESTAMPTZ,
    UNIQUE (tenant_id, name)
);

CREATE INDEX clusters_tenant_region_idx ON clusters(tenant_id, region) WHERE deleted_at IS NULL;

CREATE TABLE baremetal_hosts (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id       UUID NOT NULL REFERENCES tenants(id),
    region          TEXT NOT NULL REFERENCES regions(code),
    sku             TEXT NOT NULL,             -- e.g. bm-amd-epyc-7763-256g
    serial_no       TEXT NOT NULL UNIQUE,
    status          TEXT NOT NULL,
    provisioned_at  TIMESTAMPTZ,
    decommissioned_at TIMESTAMPTZ
);

COMMIT;
