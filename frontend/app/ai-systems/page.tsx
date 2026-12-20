"use client";
import DataPage from "../../components/DataPage";

import { useEffect, useMemo, useState } from "react";

type AISystem = {
  id: number | string;
  name: string;
  purpose?: string;
  description?: string;
  risk_level?: string;
  risk?: string;
  owner?: string;
  status?: string;
  created_at?: string;
  ai_system_id?: number;
};

const ORG_ID = "1";

function riskClass(risk?: string) {
  const r = (risk || "").toLowerCase();
  if (["high", "critical", "høy", "kritisk"].includes(r)) return "badge bad";
  if (["medium", "moderate", "middels"].includes(r)) return "badge warn";
  if (["low", "lav"].includes(r)) return "badge ok";
  return "badge";
}

export default function AISystemsPage() {
  const [rows, setRows] = useState<AISystem[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [filter, setFilter] = useState("");

  async function load() {
    setLoading(true);
    setError(null);
    try {
      const res = await fetch("/api/ai-systems", {
        headers: { "X-Organisation-Id": ORG_ID },
      });
      if (!res.ok) {
        const text = await res.text();
        throw new Error(`HTTP ${res.status} — ${text.slice(0, 200)}`);
      }
      const data = await res.json();
      const arr: AISystem[] = Array.isArray(data)
        ? data
        : data.systems || data.items || data.data || [];
      setRows(arr);
    } catch (err: unknown) {
      const msg = err instanceof Error ? err.message : "Failed to load";
      setError(msg);
    } finally {
      setLoading(false);
    }
  }

  useEffect(() => {
    load();
  }, []);

  const filtered = useMemo(() => {
    const q = filter.trim().toLowerCase();
    if (!q) return rows;
    return rows.filter((r) =>
      `${r.name} ${r.purpose ?? ""} ${r.description ?? ""} ${r.owner ?? ""}`
        .toLowerCase()
        .includes(q)
    );
  }, [rows, filter]);

  return (
    <div className="page">
      <h1>AI Systems</h1>
      <p className="sub">
        Registered AI systems for organisation <strong>{ORG_ID}</strong>.
      </p>

      <div className="toolbar">
        <input
          type="search"
          placeholder="Filter by name or purpose…"
          value={filter}
          onChange={(e) => setFilter(e.target.value)}
        />
        <button onClick={load} disabled={loading}>
          {loading ? "Loading…" : "Refresh"}
        </button>
      </div>

      {error && <div className="error">Failed to load: {error}</div>}

      {!error && !loading && filtered.length === 0 && (
        <div className="empty">
          {rows.length === 0
            ? "No AI systems registered yet."
            : "No systems match your filter."}
        </div>
      )}

      {!error && filtered.length > 0 && (
        <table>
          <thead>
            <tr>
              <th>ID</th>
              <th>Name</th>
              <th>Purpose</th>
              <th>Risk</th>
              <th>Owner</th>
              <th>Status</th>
              <th>Created</th>
            </tr>
          </thead>
          <tbody>
            {filtered.map((r) => {
              const risk = r.risk_level ?? r.risk ?? "";
              return (
                <tr key={r.id}>
                  <td>{r.id}</td>
                  <td>
                    <strong>{r.name}</strong>
                  </td>
                  <td>{r.purpose ?? r.description ?? "—"}</td>
                  <td>{risk ? <span className={riskClass(risk)}>{risk}</span> : "—"}</td>
                  <td>{r.owner ?? "—"}</td>
                  <td>{r.status ?? "—"}</td>
                  <td>
                    {r.created_at
                      ? new Date(r.created_at).toLocaleString()
                      : "—"}
                  </td>
                </tr>
              );
            })}
          </tbody>
        </table>
      )}
    </div>
  );
}