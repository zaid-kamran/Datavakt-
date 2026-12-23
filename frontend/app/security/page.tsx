"use client";

import { useState } from "react";
import { api, CheckResponse } from "@/lib/api";

export default function SecurityPage() {
  const [prompt, setPrompt] = useState(
    "My customer's fødselsnummer is 01019010046. Can you analyse this customer? Mail kari@example.no"
  );
  const [result, setResult] = useState<CheckResponse | null>(null);
  const [error, setError] = useState("");
  const [loading, setLoading] = useState(false);

  async function check() {
    setLoading(true);
    setError("");
    setResult(null);
    try {
      const r = await api.check(prompt);
      setResult(r);
    } catch (e: any) {
      setError(e.message);
    } finally {
      setLoading(false);
    }
  }

  const tone = (d: string) =>
    d === "block"
      ? "border-red-500/40 bg-red-950/50 text-red-200"
      : d === "warn"
      ? "border-amber-500/40 bg-amber-950/50 text-amber-200"
      : "border-emerald-500/40 bg-emerald-950/50 text-emerald-200";

  return (
    <main className="flex-1 p-6 md:p-10">
      <div className="max-w-4xl mx-auto">
        <h1 className="text-2xl md:text-3xl font-semibold tracking-tight mb-2">
          Security check
        </h1>
        <p className="text-sm text-slate-400 mb-6">
          Paste a prompt. NORGUARD decides before anything reaches a model.
        </p>

        <textarea
          value={prompt}
          onChange={(e) => setPrompt(e.target.value)}
          rows={6}
          className="w-full rounded-xl border border-slate-800 bg-slate-900/70 p-4 text-sm text-slate-100 placeholder-slate-500 focus:outline-none focus:border-emerald-500"
          placeholder="Write a prompt..."
        />

        <div className="flex gap-3 mt-3">
          <button
            onClick={check}
            disabled={loading}
            className="rounded-lg bg-emerald-600 hover:bg-emerald-500 disabled:opacity-50 px-4 py-2 text-sm font-medium text-white"
          >
            {loading ? "Checking..." : "Check prompt"}
          </button>
        </div>

        {error && (
          <div className="mt-6 rounded-lg border border-red-500/40 bg-red-950/50 px-4 py-3 text-sm text-red-200">
            {error}
          </div>
        )}

        {result && (
          <div className={`mt-6 rounded-xl border p-5 ${tone(result.decision)}`}>
            <div className="flex items-baseline justify-between mb-3">
              <span className="text-xs uppercase tracking-widest opacity-80">
                Decision
              </span>
              <span className="text-2xl font-semibold uppercase">
                {result.decision}
              </span>
            </div>

            {result.reasons.length > 0 && (
              <div className="mb-4">
                <div className="text-xs uppercase tracking-widest opacity-70 mb-1">
                  Why
                </div>
                <ul className="text-sm space-y-1">
                  {result.reasons.map((r, i) => (
                    <li key={i}>· {r}</li>
                  ))}
                </ul>
              </div>
            )}

            <div>
              <div className="text-xs uppercase tracking-widest opacity-70 mb-1">
                Redacted prompt (what gets stored and forwarded)
              </div>
              <pre className="text-sm whitespace-pre-wrap font-mono bg-black/30 rounded-lg p-3">
                {result.redacted_prompt}
              </pre>
            </div>

            <div className="text-xs opacity-70 mt-3">
              Saved as event #{result.id}
            </div>
          </div>
        )}
      </div>
    </main>
  );
}
