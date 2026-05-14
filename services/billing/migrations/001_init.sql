BEGIN;

CREATE TABLE invoices (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id       UUID NOT NULL,
    series          TEXT NOT NULL,                -- ký hiệu
    invoice_no      BIGINT NOT NULL,              -- số hoá đơn
    issued_at       TIMESTAMPTZ NOT NULL,
    seller_tax_no   TEXT NOT NULL,
    buyer_tax_no    TEXT NOT NULL,
    buyer_name      TEXT NOT NULL,
    buyer_address   TEXT NOT NULL,
    net_vnd         BIGINT NOT NULL CHECK (net_vnd >= 0),
    vat_vnd         BIGINT NOT NULL CHECK (vat_vnd >= 0),
    total_vnd       BIGINT NOT NULL CHECK (total_vnd >= 0),
    mode            TEXT NOT NULL CHECK (mode IN ('co-ma','khong-ma')),
    gdt_code        TEXT,                          -- mã của cơ quan thuế
    gdt_ref         TEXT,                          -- partner ref
    signed_xml      BYTEA,
    UNIQUE (series, invoice_no)
);

CREATE INDEX invoices_tenant_idx ON invoices(tenant_id, issued_at DESC);

CREATE TABLE invoice_lines (
    invoice_id  UUID NOT NULL REFERENCES invoices(id) ON DELETE CASCADE,
    line_no     INT NOT NULL,
    sku         TEXT NOT NULL,
    name_vi     TEXT NOT NULL,
    quantity    BIGINT NOT NULL,
    unit        TEXT NOT NULL,
    unit_price_vnd BIGINT NOT NULL,
    subtotal_vnd   BIGINT NOT NULL,
    vat_rate    INT NOT NULL,
    PRIMARY KEY (invoice_id, line_no)
);

-- Idempotent invoice numbering: monotonic per (series, fiscal year).
CREATE TABLE invoice_sequences (
    series      TEXT PRIMARY KEY,
    next_no     BIGINT NOT NULL DEFAULT 1
);

COMMIT;
