export type IncidentKind = "reliability" | "security";

export interface IncidentAll {
  kind: IncidentKind;
  id: number;
  organisation_id?: number;
  rule: string;
  source: string;
  description: string;
  status: string;
  evidence?: unknown;
  occurrences: number;
  first_seen_at: string;
  last_seen_at: string;
  resolved_at?: string | null;
  policy_action?: string;
}

export interface AISystem {
  id: number;
  name: string;
  provider: string;
  model: string;
  environment: string;
  owner?: string;
}

export interface AgentAction {
  id: number;
  ai_system_id?: number;
  ai_system_name?: string;
  status: string;
  policy_action?: string;
  policy_reason?: string;
  created_at: string;
}

export const API_BASE = (
  process.env.NEXT_PUBLIC_API_BASE_URL ||
  process.env.NEXT_PUBLIC_API_URL ||
  "http://localhost:8080"
).replace(/\/$/, "");

export async function norguardFetch<T>(
  path: string,
  orgId = "1",
  init?: RequestInit
): Promise<T> {
  const res = await fetch(`${API_BASE}${path}`, {
    ...init,
    cache: "no-store",
    headers: {
      "Content-Type": "application/json",
      "X-Organisation-Id": orgId,
      ...(init?.headers || {}),
    },
  });

  if (!res.ok) {
    const body = await res.text().catch(() => "");
    throw new Error(`API ${res.status} on ${path}: ${body || res.statusText}`);
  }
  return res.json() as Promise<T>;
}

export const api = {
  listIncidentsAll: (orgId = "1") =>
    norguardFetch<IncidentAll[]>("/api/incidents-all", orgId),
  listAISystems: (orgId = "1") =>
    norguardFetch<AISystem[]>("/api/ai-systems", orgId),
  resolveSecurityIncident: (id: number, orgId = "1") =>
    norguardFetch<{ status: string }>(
      `/api/security-incidents/${id}/resolve`,
      orgId,
      { method: "POST" }
    ),
  listAgentActions: (orgId = "1") =>
    norguardFetch<AgentAction[]>("/api/agent-actions", orgId),
};