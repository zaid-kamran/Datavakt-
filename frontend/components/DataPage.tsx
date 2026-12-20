"use client";
import { useEffect, useState } from "react";

const API = (
  process.env.NEXT_PUBLIC_API_BASE_URL ||
  process.env.NEXT_PUBLIC_API_URL ||
  ""
).replace(/\/$/, "");

function cell(v: unknown): string {
  if (v === null || v === undefined) return "-";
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
      // Render free tier sleeps, so retry a few times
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

  const th = { textAlign: "left" as const, padding: "8px", borderBottom: "1px solid #444" };
  const td = { padding: "8px", borderBottom: "1px solid #2a2a2a", verticalAlign: "top" as const };

  return (
    <main style={{ padding: 24 }}>
      <h1 style={{ fontSize: 24, marginBottom: 16 }}>{title}</h1>
      {loading && <p>Loading... (the backend may be waking up)</p>}
      {error && <p style={{ color: "#f87171" }}>Failed to load: {error}</p>}
      {!loading && !error && Array.isArray(data) && data.length === 0 && <p>Nothing here yet.</p>}
      {Array.isArray(data) && data.length > 0 && (
        <div style={{ overflowX: "auto" }}>
          <table style={{ borderCollapse: "collapse", width: "100%" }}>
            <thead>
              <tr>{Object.keys(data[0]).map((k) => <th key={k} style={th}>{k}</th>)}</tr>
            </thead>
            <tbody>
              {data.map((row: any, i: number) => (
                <tr key={i}>
                  {Object.keys(data[0]).map((k) => <td key={k} style={td}>{cell(row[k])}</td>)}
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
      {data && !Array.isArray(data) && (
        <pre style={{ whiteSpace: "pre-wrap" }}>{JSON.stringify(data, null, 2)}</pre>
      )}
    </main>
  );
}
