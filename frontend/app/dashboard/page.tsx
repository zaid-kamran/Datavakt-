"use client";

import Link from "next/link";
import { useEffect, useState } from "react";
import { api, type AISystem, type IncidentAll, type AgentAction } from "../../lib/norguard-api";

export default function DashboardPage() {
  const [orgId] = useState("1");
  const [systems, setSystems] = useState<AISystem[]>([]);
  const [incidents, setIncidents] = useState<IncidentAll[]>([]);
  const [actions, setActions] = useState<AgentAction[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    let active = true;
    setLoading(true);
    setError(null);

    Promise.all([
      api.listAISystems(orgId),
      api.listIncidentsAll(orgId),
      api.listAgentActions(orgId),
    ])
      .then(([sys, inc, act]) => {
        if (!active) return;
        setSystems(sys);
        setIncidents(inc);
        setActions(act);
      })
      .catch((err) => {
        if (!active) return;
        setError(err instanceof Error ? err.message : "Failed to load");
      })
      .finally(() => {
        if (active) setLoading(false);
      });

    return () => {
      active = false;
    };
  }, [orgId]);

  const activeIncidents = incidents.filter((i) => i.status !== "resolved").length;
  const policyViolations = incidents.filter((i) => i.kind === "security").length;
  const blockedRequests = incidents.filter(
    (i) => i.kind === "security" && i.policy_action === "block"
  ).length;

  return (
    <main className="min-h-screen bg-slate-950 text-slate-100 p-6 md:p-10">
      <div className="max-w-6xl mx-auto space-y-8">
        <header className="flex flex-wrap items-center justify-between gap-4 border-b border-slate-800 pb-5">
          <div>
            <p className="text-xs uppercase tracking-widest text-emerald-400">
              NORGUARD AI · Org #{orgId}
            </p>
            <h1 className="text-2xl md:text-3xl font-semibold tracking-tight">
              AI Security &amp; Governance Dashboard
            </h1>
          </div>
          <nav className="flex flex-wrap items-center gap-4 text-sm">
            <Link className="text-slate-300 hover:text-white transition-colors" href="/ai-systems">AI Systems</Link>
            <Link className="text-slate-300 hover:text-white transition-colors" href="/incidents">Incidents</Link>
            <Link className="text-slate-300 hover:text-white transition-colors" href="/security">Security</Link>
            <Link className="text-slate-300 hover:text-white transition-colors" href="/policies">Policies</Link>
            <Link className="text-slate-300 hover:text-white transition-colors" href="/agents">Agents</Link>
            <Link className="text-slate-300 hover:text-white transition-colors" href="/evaluations">Evaluations</Link>
            <Link className="text-slate-300 hover:text-white transition-colors" href="/external-apis">External APIs</Link>
          </nav>
        </header>

        {error && (
          <div className="rounded-lg border border-red-500/40 bg-red-950/50 px-4 py-3 text-sm text-red-200">
            {error}. Check the API address setting in Vercel and redeploy if needed.
          </div>
        )}

        <section className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
          <div className="rounded-xl border border-slate-800 bg-slate-900/70 p-5">
            <div className="text-sm text-slate-400">Registered AI Systems</div>
            <div className="mt-2 text-3xl font-semibold tabular-nums">
              {loading ? "—" : systems.length}
            </div>
          </div>
          <div className="rounded-xl border border-slate-800 bg-slate-900/70 p-5">
            <div className="text-sm text-slate-400">Active Incidents</div>
            <div className="mt-2 text-3xl font-semibold tabular-nums text-amber-300">
              {loading ? "—" : activeIncidents}
            </div>
          </div>
          <div className="rounded-xl border border-slate-800 bg-slate-900/70 p-5">
            <div className="text-sm text-slate-400">Security Policy Violations</div>
            <div className="mt-2 text-3xl font-semibold tabular-nums text-rose-300">
              {loading ? "—" : policyViolations}
            </div>
          </div>
          <div className="rounded-xl border border-slate-800 bg-slate-900/70 p-5">
            <div className="text-sm text-slate-400">Blocked Requests</div>
            <div className="mt-2 text-3xl font-semibold tabular-nums text-orange-300">
              {loading ? "—" : blockedRequests}
            </div>
          </div>
        </section>

        <section className="rounded-xl border border-slate-800 bg-slate-900/70 p-5">
          <h2 className="text-sm font-medium text-slate-300 mb-3">Recent Agent Actions</h2>
          {loading && <p className="text-sm text-slate-400">Loading...</p>}
          {!loading && actions.length === 0 && (
            <p className="text-sm text-slate-400">No agent actions recorded yet.</p>
          )}
          {actions.length > 0 && (
            <div className="overflow-x-auto">
              <table className="w-full text-sm">
                <thead>
                  <tr className="text-left text-slate-400 border-b border-slate-800">
                    <th className="py-2 pr-4 font-medium">Status</th>
                    <th className="py-2 pr-4 font-medium">Action</th>
                    <th className="py-2 pr-4 font-medium">Reason</th>
                    <th className="py-2 font-medium">When</th>
                  </tr>
                </thead>
                <tbody>
                  {actions.map((a) => (
                    <tr key={a.id} className="border-b border-slate-800/60">
                      <td className="py-2 pr-4">{a.status}</td>
                      <td className="py-2 pr-4">{a.policy_action || "—"}</td>
                      <td className="py-2 pr-4">{a.policy_reason || "—"}</td>
                      <td className="py-2 text-slate-400">
                        {new Date(a.created_at).toLocaleString()}
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          )}
        </section>
      </div>
    </main>
  );
}