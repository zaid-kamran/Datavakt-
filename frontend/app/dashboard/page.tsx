"use client";

import Link from "next/link";
import { useEffect, useState } from "react";
import { api, type AISystem, type IncidentAll } from "../../lib/norguard-api";

export default function DashboardPage() {
  const [orgId] = useState("1");
  const [systems, setSystems] = useState<AISystem[]>([]);
  const [incidents, setIncidents] = useState<IncidentAll[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    let active = true;
    setLoading(true);
    setError(null);

    Promise.all([api.listAISystems(orgId), api.listIncidentsAll(orgId)])
      .then(([sys, inc]) => {
        if (!active) return;
        setSystems(sys);
        setIncidents(inc);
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
          <nav className="flex flex-wrap items-center gap-4 text-sm text-slate-300">
            <Link className="hover:text-white" href="/ai-systems">AI Systems</Link>
            <Link className="hover:text-white" href="/incidents">Incidents</Link>
            <Link className="hover:text-white" href="/security">Security</Link>
            <Link className="hover:text-white" href="/policies">Policies</Link>
            <Link className="hover:text-white" href="/agents">Agents</Link>
            <Link className="hover:text-white" href="/evaluations">Evaluations</Link>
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
      </div>
    </main>
  );
}