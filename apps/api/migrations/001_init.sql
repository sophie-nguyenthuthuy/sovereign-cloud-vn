-- 001_init.sql — bootstrap tenancy, IAM, regions
-- Forward-only. Apply with: scripts/migrate.sh up

BEGIN;

CREATE EXTENSION IF NOT EXISTS pgcrypto;
CREATE EXTENSION IF NOT EXISTS citext;
CREATE EXTENSION IF NOT EXISTS pg_stat_statements;

CREATE TABLE regions (
    code        TEXT PRIMARY KEY,
    metro       TEXT NOT NULL,
    country     TEXT NOT NULL CHECK (country = 'VN'),
    active      BOOLEAN NOT NULL DEFAULT FALSE
);

INSERT INTO regions(code, metro, country, active) VALUES
    ('vn-hn-1',  'HN',  'VN', TRUE),
    ('vn-hcm-1', 'HCM', 'VN', TRUE),
    ('vn-dn-1',  'DN',  'VN', FALSE);

CREATE TABLE tenants (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    legal_name      TEXT NOT NULL,            -- Tên pháp lý
    tax_code        TEXT NOT NULL UNIQUE,     -- Mã số thuế
    address_vi      TEXT NOT NULL,            -- Địa chỉ trụ sở
    rep_full_name   TEXT NOT NULL,            -- Người đại diện
    rep_position    TEXT NOT NULL,
    home_region     TEXT NOT NULL REFERENCES regions(code),
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at      TIMESTAMPTZ
);

CREATE INDEX tenants_active_idx ON tenants(home_region) WHERE deleted_at IS NULL;

CREATE TABLE users (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id   UUID NOT NULL REFERENCES tenants(id),
    email       CITEXT,
    full_name   TEXT NOT NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE role_bindings (
    tenant_id   UUID NOT NULL REFERENCES tenants(id),
    user_id     UUID NOT NULL REFERENCES users(id),
    role        TEXT NOT NULL,
    PRIMARY KEY (tenant_id, user_id, role)
);

COMMIT;
