// One place for all HTTP calls to the NORGUARD API.
// The base URL comes from NEXT_PUBLIC_API_URL, so switching between
// localhost and a deployed backend is a config change, not a code change.

export const API_BASE = (
  process.env.NEXT_PUBLIC_API_URL || "http://localhost:8081"
).replace(/\/$/, "");

export type Action = "allow" | "warn" | "block";

export interface Finding {
  type: string;
  start: number;
  end: number;
}

export interface CheckResponse {
  id: number;
  decision: Action;
  reasons: string[];
  findings: Finding[];
  redacted_prompt: string;
}

export interface Event {
  id: number;
  created_at: string;
  decision: Action;
  findings: Finding[];
  reasons: string[];
  redacted_prompt: string;
}

export interface Stats {
  total: number;
  allowed: number;
  warned: number;
  blocked: number;
}

export type Rules = Record<string, Action>;

async function request<T>(path: string, init?: RequestInit): Promise<T> {
  const res = await fetch(`${API_BASE}${path}`, {
    cache: "no-store",
    ...init,
    headers: {
      "Content-Type": "application/json",
      ...(init?.headers || {}),
    },
  });
  if (!res.ok) {
    const body = await res.text().catch(() => "");
    throw new Error(`API ${res.status}: ${body || res.statusText}`);
  }
  return res.json() as Promise<T>;
}

export const api = {
  check(prompt: string): Promise<CheckResponse> {
    return request<CheckResponse>("/api/check", {
      method: "POST",
      body: JSON.stringify({ prompt }),
    });
  },

  events(filter = "", limit = 50): Promise<Event[]> {
    const qs = new URLSearchParams();
    if (filter) qs.set("filter", filter);
    qs.set("limit", String(limit));
    return request<Event[]>(`/api/events?${qs.toString()}`);
  },

  stats(): Promise<Stats> {
    return request<Stats>("/api/stats");
  },

  policies(): Promise<Rules> {
    return request<Rules>("/api/policies");
  },

  setPolicy(finding_type: string, action: Action): Promise<Rules> {
    return request<Rules>("/api/policies", {
      method: "PUT",
      body: JSON.stringify({ finding_type, action }),
    });
  },
};
