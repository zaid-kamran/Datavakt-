"use client";
import { useEffect, useState } from "react";

const API = (
  process.env.NEXT_PUBLIC_API_BASE_URL ||
  process.env.NEXT_PUBLIC_API_URL ||
  ""
).replace(/\/$/, "");

function cell(v: unknown): string {
  if (v === null || v === undefined) return "—";
  if (typeof v === "object") return JSON.stringify(v);
  return String(v);
}

export default function DataPage({ title, path }: { title: string; path: string }) {
  const [data, setData] = useState<any>(null);
  const [error, setError] = useState("");
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    let cancelled = false;
    async function load() {
      for (let i = 0; i < 4; i++) {
        try {
          const res = await fetch(API + path, {
            headers: { "X-Organisation-Id": "1" },
          });
          if (!res.ok) throw new Error("HTTP " + res.status);
          const json = await res.json();
          if (!cancelled) { setData(json); setLoading(false); }
          return;
        } catch (e: any) {
          if (i === 3 && !cancelled) { setError(e.message); setLoading(false); }
          await new Promise((r) => setTimeout(r, 5000));
        }
      }
    }
    load();
    return () => { cancelled = true; };
  }, [path]);

  return (
    <main className="min-h-screen bg-slate-950 text-slate-100 p-6 md:p-10">
      <div className="max-w-6xl mx-auto">
        <h1 className="text-2xl md:text-3xl font-semibold tracking-tight mb-2">{title}</h1>
        <p className="text-xs uppercase tracking-widest text-emerald-400 mb-6">
          NORGUARD AI · Org #1
        </p>

        {loading && (
          <p className="text-slate-400 text-sm">Loading... (the backend may be waking up)</p>
        )}
        {error && (
          <div className="rounded-lg border border-red-500/40 bg-red-950/50 px-4 py-3 text-sm text-red-200">
            Failed to load: {error}
          </div>
        )}
        {!loading && !error && Array.isArray(data) && data.length === 0 && (
          <p className="text-slate-400 text-sm">Nothing here yet.</p>
        )}
        {Array.isArray(data) && data.length > 0 && (
          <div className="overflow-x-auto rounded-xl border border-slate-800 bg-slate-900/70">
            <table className="w-full text-sm">
              <thead>
                <tr className="text-left text-slate-400 border-b border-slate-800">
                  {Object.keys(data[0]).map((k) => (
                    <th key={k} className="py-2 px-3 font-medium">{k}</th>
                  ))}
                </tr>
              </thead>
              <tbody>
                {data.map((row: any, i: number) => (
                  <tr key={i} className="border-b border-slate-800/60">
                    {Object.keys(data[0]).map((k) => (
                      <td key={k} className="py-2 px-3 align-top">{cell(row[k])}</td>
                    ))}
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
        {data && !Array.isArray(data) && (
          <pre className="rounded-xl border border-slate-800 bg-slate-900/70 p-4 text-xs overflow-x-auto whitespace-pre-wrap">
            {JSON.stringify(data, null, 2)}
          </pre>
        )}
      </div>
    </main>
  );
}