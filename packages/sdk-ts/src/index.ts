/**
 * @scvn/sdk — TypeScript SDK for Sovereign Cloud VN.
 *
 * Example:
 *   import { ScvnClient } from "@scvn/sdk";
 *   const c = new ScvnClient({ endpoint: "https://api.vn-hn-1.scvn.example", token: process.env.SCVN_TOKEN! });
 *   const clusters = await c.clusters.list("tenant-id");
 */

export interface ScvnConfig {
  endpoint: string;
  token: string;
  fetchImpl?: typeof fetch;
}

export interface Cluster {
  id: string;
  name: string;
  region: "vn-hn-1" | "vn-hcm-1" | "vn-dn-1";
  status: "Pending" | "Provisioning" | "Running" | "Updating" | "Deleting" | "Failed";
}

export interface Invoice {
  id: string;
  series: string;
  invoiceNo: number;
  totalVnd: number;
}

export class ScvnClient {
  private readonly endpoint: string;
  private readonly token: string;
  private readonly fetchImpl: typeof fetch;

  constructor(cfg: ScvnConfig) {
    if (!cfg.endpoint || !cfg.token) throw new Error("endpoint and token required");
    this.endpoint = cfg.endpoint.replace(/\/+$/, "");
    this.token = cfg.token;
    this.fetchImpl = cfg.fetchImpl ?? fetch;
  }

  readonly clusters = {
    list: async (tenantId: string): Promise<Cluster[]> => this.get(`/v1/tenants/${tenantId}/clusters`),
  };

  readonly invoices = {
    list: async (tenantId: string): Promise<Invoice[]> => this.get(`/v1/tenants/${tenantId}/invoices`),
  };

  private async get<T>(path: string): Promise<T> {
    const res = await this.fetchImpl(`${this.endpoint}${path}`, {
      headers: { Authorization: `Bearer ${this.token}` },
    });
    if (res.status === 451) {
      throw new ResidencyError(await res.text());
    }
    if (!res.ok) {
      throw new Error(`scvn: ${res.status} ${res.statusText}`);
    }
    return (await res.json()) as T;
  }
}

export class ResidencyError extends Error {
  constructor(message: string) {
    super(message);
    this.name = "ResidencyError";
  }
}
