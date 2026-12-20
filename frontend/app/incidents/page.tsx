"use client";
import DataPage from "../../components/DataPage";
import { useEffect, useMemo, useState } from "react";
import { api, type IncidentAll } from "../../lib/norguard-api";

export default function IncidentsPage() {
  const [orgId, setOrgId] = useState("1");
  const [kindFilter, setKindFilter] = useState<"all" | "reliability" | "security">("all");
  const [items, setItems] = useState<IncidentAll[]>([]);
  const [error, setError] = useState<string | null>(null);
  const [loading, setLoading] = useState(true);

  async function load() {
    setLoading(true);
    setError(null);
    try {
      const data = await api.listIncidentsAll(orgId);
      setItems(data);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Failed to load incidents");
    } finally {
      setLoading(false);
    }
  }

  useEffect(() => {
    load();
  }, [orgId]);

  const visible = useMemo(
    () => items.filter((i) => kindFilter === "all" || i.kind === kindFilter),
    [items, kindFilter]
  );

  async function handleResolve(item: IncidentAll) {
    if (item.kind !== "security") return;
    await api.resolveSecurityIncident(item.id, orgId);
    await load();
  }

  return (
    <main className="p-6 space-y-4">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <h1 className="text-2xl font-semibold">Unified Incidents</h1>
        <div className="flex items-center gap-2">
          <label className="text-sm">
            Org ID:{" "}
            <input
              className="border px-2 py-1 w-20"
              value={orgId}
              onChange={(e) => setOrgId(e.target.value)}
            />
          </label>
          <select
            className="border px-2 py-1"
            value={kindFilter}
            onChange={(e) => setKindFilter(e.target.value as typeof kindFilter)}
          >
            <option value="all">All ({items.length})</option>
            <option value="security">Security</option>
            <option value="reliability">Reliability</option>
          </select>
        </div>
      </div>

      {loading && <p>Loading incidents...</p>}
      {error && <p className="text-red-600">{error}</p>}

      {!loading && !error && (
        <table className="w-full border-collapse text-sm">
          <thead>
            <tr className="border-b text-left">
              <th className="py-2">Kind</th>
              <th>Rule</th>
              <th>Description</th>
              <th>Occurrences</th>
              <th>Status</th>
              <th>Action</th>
            </tr>
          </thead>
          <tbody>
            {visible.map((item) => (
              <tr key={`${item.kind}-${item.id}`} className="border-b">
                <td className="py-2">{item.kind}</td>
                <td>{item.rule}</td>
                <td>{item.description}</td>
                <td>{item.occurrences}</td>
                <td>{item.status}</td>
                <td>
                  {item.kind === "security" && item.status !== "resolved" ? (
                    <button
                      className="border px-2 py-1"
                      onClick={() => handleResolve(item)}
                    >
                      Resolve
                    </button>
                  ) : (
                    "—"
                  )}
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      )}
    </main>
  );
}
