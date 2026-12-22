"use client";

import Link from "next/link";
import { useEffect, useState } from "react";
import { api, type IncidentAll } from "../../lib/norguard-api";

export default function IncidentsPage() {
  const [items, setItems] = useState<IncidentAll[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    api
      .listIncidentsAll("1")
      .then(setItems)
      .catch((e) => setError(e instanceof Error ? e.message : "Failed to load"))
      .finally(() => setLoading(false));
  }, []);

  return (
    <main className="min-h-screen bg-slate-950 text-slate-100 p-6 md:p-10">
      <div className="max-w-6xl mx-auto space-y-6">
        <header className="border-b border-slate-800 pb-5">
          <Link href="/dashboard" className="text-sm text-emerald-400 hover:text-emerald-300">
            Back to dashboard
          </Link>
          <h1 className="mt-2 text-2xl font-semibold">Incidents</h1>
          <p className="text-sm text-slate-400">
            Reliability, security and external API failures in one list.
          </p>
        </header>

        {error && <p className="text-red-300 text-sm">{error}</p>}
        {loading && <p className="text-slate-400 text-sm">Loading...</p>}
        {!loading && !error && items.length === 0 && (
          <p className="text-slate-400 text-sm">No incidents recorded yet.</p>
        )}

        {items.length > 0 && (
          <div className="overflow-x-auto rounded-xl border border-slate-800 bg-slate-900/70">
            <table className="w-full text-sm">
              <thead>
                <tr className="text-left text-slate-400 border-b border-slate-800">
                  <th className="p-3 font-medium">Kind</th>
                  <th className="p-3 font-medium">Rule</th>
                  <th className="p-3 font-medium">Description</th>
                  <th className="p-3 font-medium">Count</th>
                  <th className="p-3 font-medium">Status</th>
                  <th className="p-3 font-medium">Action</th>
                  <th className="p-3 font-medium">Last seen</th>
                </tr>
              </thead>
              <tbody>
                {items.map((i) => (
                  <tr key={`${i.kind}-${i.id}`} className="border-b border-slate-800/60">
                    <td className="p-3">{i.kind}</td>
                    <td className="p-3">{i.rule || "-"}</td>
                    <td className="p-3">{i.description}</td>
                    <td className="p-3 tabular-nums">{i.occurrences}</td>
                    <td className="p-3">{i.status}</td>
                    <td className="p-3">{i.policy_action || "-"}</td>
                    <td className="p-3 text-slate-400">
                      {new Date(i.last_seen_at).toLocaleString()}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </div>
    </main>
  );
}