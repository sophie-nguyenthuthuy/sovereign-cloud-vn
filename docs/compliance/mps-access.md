# MPS Access Workflow

> Ministry of Public Security (Bộ Công an) — lawful access procedure.

## Triggering conditions

Law on Cybersecurity 2018, Art. 26.4 and Decree 53/2022 Art. 26.5 oblige us to
cooperate with MPS upon a valid written request (Form 02/CA — *Văn bản yêu cầu
cung cấp thông tin*).

## Workflow

1. **Intake** — Legal team receives the request via the designated channel.
   The signed PDF is uploaded to `services/contracts` under document type
   `LEGAL_HOLD_REQUEST`. A two-person rule applies.
2. **Validation** — Legal verifies (a) the issuing authority's signature and
   stamp, (b) the legal basis (specific article cited), (c) scope (specific
   tenant/user/time range — *not* fishing expeditions).
3. **Scoping** — A legal-hold ticket is opened in `services/compliance` via
   `POST /v1/legal-holds`. The body carries the tenant URN, time range, and
   data classes (audit log, snapshots, config). The ticket requires dual
   approval (Legal + Compliance lead).
4. **Extraction** — On approval, the platform produces an evidence bundle:
   - Audit log slice (signed, chain-verifiable).
   - Snapshot/volume manifest (no actual data egress until physical handover).
   - Chain-of-custody (CoC) artefact (hash list, signed by extractor).
5. **Handover** — Physical handover at the registered office; recipient signs
   the CoC. Digital handover only over MPS-supplied media.
6. **Closure** — Legal hold is released after 24 months or upon court order;
   tombstone event recorded.

## Tenant disclosure

Per MSA §11.3, we notify the affected tenant **unless** the request includes a
non-disclosure order (gag) — in which case notification is deferred to the
expiry of the gag.

## Rejected requests

We reject:

- Verbal or unsigned requests.
- Requests citing a non-applicable legal basis.
- Requests for data outside our possession (e.g. plaintext customer-encrypted data).
- Requests targeting tenants/regions outside our jurisdiction (e.g. a foreign
  tenant whose data is hosted in a non-VN region we operate via partners — not
  yet applicable since we operate solely in VN).

All rejections are logged with reason and counter-signed by Legal.
