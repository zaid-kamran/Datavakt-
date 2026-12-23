"use client";

import { useEffect, useState } from "react";
import { api, Event } from "@/lib/api";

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

export default function IncidentsPage() {
  const [events, setEvents] = useState<Event[]>([]);
  const [error, setError] = useState("");

  useEffect(() => {
    let cancelled = false;
    async function load() {
      try {
        const e = await api.events("incidents", 100);
        if (!cancelled) setEvents(e);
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
        <h1 className="text-2xl md:text-3xl font-semibold tracking-tight mb-2">
          Incidents
        </h1>
        <p className="text-sm text-slate-400 mb-6">
          Every event where the decision was not allow.
        </p>

        {error && (
          <div className="rounded-lg border border-red-500/40 bg-red-950/50 px-4 py-3 text-sm text-red-200 mb-6">
            {error}
          </div>
        )}

        <div className="overflow-x-auto rounded-xl border border-slate-800 bg-slate-900/70">
          <table className="w-full text-sm">
            <thead>
              <tr className="text-left text-slate-400 border-b border-slate-800">
                <th className="py-2 px-3 font-medium">#</th>
                <th className="py-2 px-3 font-medium">Time</th>
                <th className="py-2 px-3 font-medium">Decision</th>
                <th className="py-2 px-3 font-medium">Reasons</th>
                <th className="py-2 px-3 font-medium">Prompt</th>
              </tr>
            </thead>
            <tbody>
              {events.map((e) => (
                <tr key={e.id} className="border-b border-slate-800/60 align-top">
                  <td className="py-2 px-3 text-slate-400">{e.id}</td>
                  <td className="py-2 px-3 text-slate-400 whitespace-nowrap">
                    {new Date(e.created_at).toLocaleString()}
                  </td>
                  <td className="py-2 px-3">
                    <DecisionBadge d={e.decision} />
                  </td>
                  <td className="py-2 px-3 text-slate-300">
                    <ul className="space-y-0.5">
                      {e.reasons.map((r, i) => (
                        <li key={i}>· {r}</li>
                      ))}
                    </ul>
                  </td>
                  <td className="py-2 px-3 text-slate-300">
                    {e.redacted_prompt}
                  </td>
                </tr>
              ))}
              {events.length === 0 && !error && (
                <tr>
                  <td colSpan={5} className="py-4 px-3 text-slate-500 text-sm">
                    No incidents yet.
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
