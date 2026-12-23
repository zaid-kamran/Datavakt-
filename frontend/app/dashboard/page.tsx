"use client";

import { useEffect, useState } from "react";
import Link from "next/link";
import { api, Stats, Event } from "@/lib/api";

function StatCard({
  label,
  value,
  tone,
}: {
  label: string;
  value: number;
  tone: string;
}) {
  return (
    <div className="rounded-xl border border-slate-800 bg-slate-900/70 px-5 py-4">
      <div className="text-xs uppercase tracking-widest text-slate-400">
        {label}
      </div>
      <div className={`text-3xl font-semibold mt-1 ${tone}`}>{value}</div>
    </div>
  );
}

function DecisionBadge({ d }: { d: string }) {
  const styles: Record<string, string> = {
    allow: "bg-emerald-900/40 text-emerald-300 border-emerald-700/50",
    warn: "bg-amber-900/40 text-amber-300 border-amber-700/50",
    block: "bg-red-900/40 text-red-300 border-red-700/50",
  };
  return (
    <span
      className={`inline-block rounded border px-2 py-0.5 text-xs uppercase ${styles[d] || ""}`}
    >
      {d}
    </span>
  );
}

export default function DashboardPage() {
  const [stats, setStats] = useState<Stats | null>(null);
  const [events, setEvents] = useState<Event[]>([]);
  const [error, setError] = useState("");

  useEffect(() => {
    let cancelled = false;
    async function load() {
      try {
        const [s, e] = await Promise.all([api.stats(), api.events("", 10)]);
        if (!cancelled) {
          setStats(s);
          setEvents(e);
        }
      } catch (e: any) {
        if (!cancelled) setError(e.message);
      }
    }
    load();
    const t = setInterval(load, 5000);
    return () => {
      cancelled = true;
      clearInterval(t);
    };
  }, []);

  return (
    <main className="flex-1 p-6 md:p-10">
      <div className="max-w-6xl mx-auto">
        <h1 className="text-2xl md:text-3xl font-semibold tracking-tight mb-6">
          Dashboard
        </h1>

        {error && (
          <div className="rounded-lg border border-red-500/40 bg-red-950/50 px-4 py-3 text-sm text-red-200 mb-6">
            {error}
          </div>
        )}

        {stats && (
          <div className="grid grid-cols-2 md:grid-cols-4 gap-4 mb-8">
            <StatCard label="Total" value={stats.total} tone="text-slate-100" />
            <StatCard label="Allowed" value={stats.allowed} tone="text-emerald-400" />
            <StatCard label="Warned" value={stats.warned} tone="text-amber-400" />
            <StatCard label="Blocked" value={stats.blocked} tone="text-red-400" />
          </div>
        )}

        <div className="flex items-center justify-between mb-3">
          <h2 className="text-sm uppercase tracking-widest text-slate-400">
            Newest events
          </h2>
          <Link
            href="/incidents"
            className="text-xs text-emerald-400 hover:text-emerald-300"
          >
            View incidents →
          </Link>
        </div>

        <div className="overflow-x-auto rounded-xl border border-slate-800 bg-slate-900/70">
          <table className="w-full text-sm">
            <thead>
              <tr className="text-left text-slate-400 border-b border-slate-800">
                <th className="py-2 px-3 font-medium">#</th>
                <th className="py-2 px-3 font-medium">Time</th>
                <th className="py-2 px-3 font-medium">Decision</th>
                <th className="py-2 px-3 font-medium">Prompt</th>
              </tr>
            </thead>
            <tbody>
              {events.map((e) => (
                <tr key={e.id} className="border-b border-slate-800/60">
                  <td className="py-2 px-3 text-slate-400">{e.id}</td>
                  <td className="py-2 px-3 text-slate-400 whitespace-nowrap">
                    {new Date(e.created_at).toLocaleTimeString()}
                  </td>
                  <td className="py-2 px-3">
                    <DecisionBadge d={e.decision} />
                  </td>
                  <td className="py-2 px-3 text-slate-300">
                    {e.redacted_prompt}
                  </td>
                </tr>
              ))}
              {events.length === 0 && !error && (
                <tr>
                  <td colSpan={4} className="py-4 px-3 text-slate-500 text-sm">
                    No events yet. Try the Security page.
                  </td>
                </tr>
              )}
            </tbody>
          </table>
        </div>
      </div>
    </main>
  );
}
