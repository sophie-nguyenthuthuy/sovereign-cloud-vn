-- Append-only audit log with monthly partitioning by `at`.
-- Triggers reject UPDATE and DELETE; only INSERT is permitted.
BEGIN;

CREATE TABLE audit_events (
    id          TEXT NOT NULL,                       -- ULID
    at          TIMESTAMPTZ NOT NULL,
    actor       TEXT NOT NULL,
    action      TEXT NOT NULL,
    resource    TEXT NOT NULL,
    region      TEXT NOT NULL,
    outcome     TEXT NOT NULL CHECK (outcome IN ('ALLOW','DENY','ERROR')),
    attributes  JSONB,
    prev_hash   TEXT NOT NULL,
    hash        TEXT NOT NULL,
    signature   TEXT NOT NULL,
    PRIMARY KEY (id, at)
) PARTITION BY RANGE (at);

-- Create one partition per month; pg_partman can take over later.
CREATE TABLE audit_events_2026_05 PARTITION OF audit_events
    FOR VALUES FROM ('2026-05-01') TO ('2026-06-01');
CREATE TABLE audit_events_2026_06 PARTITION OF audit_events
    FOR VALUES FROM ('2026-06-01') TO ('2026-07-01');

CREATE INDEX audit_events_actor_at_idx ON audit_events(actor, at DESC);
CREATE INDEX audit_events_region_at_idx ON audit_events(region, at DESC);

CREATE OR REPLACE FUNCTION audit_no_mutation() RETURNS trigger AS $$
BEGIN
    RAISE EXCEPTION 'audit_events is append-only';
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER audit_events_no_update BEFORE UPDATE ON audit_events
    FOR EACH ROW EXECUTE FUNCTION audit_no_mutation();
CREATE TRIGGER audit_events_no_delete BEFORE DELETE ON audit_events
    FOR EACH ROW EXECUTE FUNCTION audit_no_mutation();

-- Daily attestations published.
CREATE TABLE attestations (
    region      TEXT NOT NULL,
    as_of_date  DATE NOT NULL,
    chain_head  TEXT NOT NULL,
    pv_count    BIGINT NOT NULL,
    pv_outside  BIGINT NOT NULL CHECK (pv_outside = 0),
    egress_deny_24h BIGINT NOT NULL,
    signature   TEXT NOT NULL,
    PRIMARY KEY (region, as_of_date)
);

COMMIT;
