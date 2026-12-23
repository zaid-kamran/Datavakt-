"use client";

import { useEffect, useState } from "react";
import { api, Rules, Action } from "@/lib/api";

const ACTIONS: Action[] = ["allow", "warn", "block"];

export default function PoliciesPage() {
  const [rules, setRules] = useState<Rules | null>(null);
  const [error, setError] = useState("");
  const [busy, setBusy] = useState<string | null>(null);

  async function load() {
    try {
      setRules(await api.policies());
      setError("");
    } catch (e: any) {
      setError(e.message);
    }
  }

  useEffect(() => {
    load();
  }, []);

  async function change(finding_type: string, action: Action) {
    setBusy(finding_type);
    try {
      const next = await api.setPolicy(finding_type, action);
      setRules(next);
    } catch (e: any) {
      setError(e.message);
    } finally {
      setBusy(null);
    }
  }

  return (
    <main className="flex-1 p-6 md:p-10">
      <div className="max-w-4xl mx-auto">
        <h1 className="text-2xl md:text-3xl font-semibold tracking-tight mb-2">
          Policies
        </h1>
        <p className="text-sm text-slate-400 mb-6">
          Rules are data. Change one here and the next check follows it — no restart.
        </p>

        {error && (
          <div className="rounded-lg border border-red-500/40 bg-red-950/50 px-4 py-3 text-sm text-red-200 mb-6">
            {error}
          </div>
        )}

        {rules && (
          <div className="rounded-xl border border-slate-800 bg-slate-900/70 overflow-hidden">
            <table className="w-full text-sm">
              <thead>
                <tr className="text-left text-slate-400 border-b border-slate-800">
                  <th className="py-2 px-4 font-medium">Finding type</th>
                  <th className="py-2 px-4 font-medium">Action</th>
                </tr>
              </thead>
              <tbody>
                {Object.entries(rules).map(([type, action]) => (
                  <tr key={type} className="border-b border-slate-800/60">
                    <td className="py-2 px-4 font-mono text-slate-300">{type}</td>
                    <td className="py-2 px-4">
                      <select
                        value={action}
                        disabled={busy === type}
                        onChange={(e) => change(type, e.target.value as Action)}
                        className="rounded border border-slate-700 bg-slate-800 text-slate-100 text-sm px-2 py-1 focus:outline-none focus:border-emerald-500"
                      >
                        {ACTIONS.map((a) => (
                          <option key={a} value={a}>
                            {a}
                          </option>
                        ))}
                      </select>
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
