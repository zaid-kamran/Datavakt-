"use client";
import { useEffect, useState } from "react";
import { API_BASE } from "../../lib/norguard-api";

type ExternalAPI = {
  id: number;
  name: string;
  base_url: string;
  method: string;
  headers?: Record<string, string>;
  active?: boolean;
  created_at?: string;
};

export default function Page() {
  const [apis, setApis] = useState<ExternalAPI[]>([]);
  const [name, setName] = useState("");
  const [url, setUrl] = useState("");
  const [method, setMethod] = useState("GET");
  const [headers, setHeaders] = useState("");
  const [sampleBody, setSampleBody] = useState("");
  const [schema, setSchema] = useState("");
  const [message, setMessage] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);

  async function loadApis() {
    const res = await fetch(API_BASE + "/api/external-apis", {
      headers: { "X-Organisation-Id": "1" },
    });
    if (res.ok) setApis(await res.json());
  }

  useEffect(() => {
    loadApis();
  }, []);

  async function addApi() {
    setMessage(null);
    if (!name.trim() || !url.trim()) {
      setMessage("Name and URL are required");
      return;
    }
    let parsedHeaders = {};
    if (headers.trim()) {
      try { parsedHeaders = JSON.parse(headers); }
      catch { setMessage("Headers must be valid JSON"); return; }
    }
    let parsedBody: unknown = null;
    if (sampleBody.trim()) {
      try { parsedBody = JSON.parse(sampleBody); }
      catch { setMessage("Sample body must be valid JSON"); return; }
    }
    let parsedSchema: unknown = null;
    if (schema.trim()) {
      try { parsedSchema = JSON.parse(schema); }
      catch { setMessage("Expected schema must be valid JSON"); return; }
    }

    setBusy(true);
    const res = await fetch(API_BASE + "/api/external-apis", {
      method: "POST",
      headers: { "Content-Type": "application/json", "X-Organisation-Id": "1" },
      body: JSON.stringify({
        name,
        base_url: url,
        method,
        headers: parsedHeaders,
        sample_body: parsedBody,
        expected_schema: parsedSchema,
      }),
    });
    setBusy(false);
    if (!res.ok) {
      setMessage("Failed to add: " + (await res.text()));
      return;
    }
    setName(""); setUrl(""); setHeaders(""); setSampleBody(""); setSchema("");
    setMessage("API added");
    loadApis();
  }

  async function checkApi(id: number) {
    setMessage(null);
    setBusy(true);
    const res = await fetch(`${API_BASE}/api/external-apis/${id}/check`, {
      method: "POST",
      headers: { "X-Organisation-Id": "1" },
    });
    const result = await res.json();
    setBusy(false);
    setMessage(`Check result: ${JSON.stringify(result)}`);
  }

  return (
    <main className="min-h-screen bg-slate-950 text-slate-100 p-6 md:p-10">
      <div className="max-w-6xl mx-auto space-y-6">
        <div>
          <h1 className="text-2xl md:text-3xl font-semibold tracking-tight mb-2">External APIs</h1>
          <p className="text-xs uppercase tracking-widest text-emerald-400">NORGUARD AI · Org #1</p>
        </div>

        <section className="rounded-xl border border-slate-800 bg-slate-900/70 p-5 space-y-3">
          <h2 className="text-sm font-medium text-slate-300">Add API</h2>
          <div className="grid grid-cols-1 md:grid-cols-3 gap-3">
            <input value={name} onChange={(e) => setName(e.target.value)} placeholder="Name"
              className="bg-slate-800 border border-slate-700 rounded px-3 py-2 text-sm" />
            <input value={url} onChange={(e) => setUrl(e.target.value)} placeholder="https://api.example.com/data"
              className="bg-slate-800 border border-slate-700 rounded px-3 py-2 text-sm md:col-span-2" />
            <select value={method} onChange={(e) => setMethod(e.target.value)}
              className="bg-slate-800 border border-slate-700 rounded px-3 py-2 text-sm">
              <option>GET</option><option>POST</option>
            </select>
            <input value={headers} onChange={(e) => setHeaders(e.target.value)} placeholder='Headers JSON: {"Authorization":"Bearer ..."}'
              className="bg-slate-800 border border-slate-700 rounded px-3 py-2 text-sm md:col-span-2" />
            <input value={sampleBody} onChange={(e) => setSampleBody(e.target.value)} placeholder='Sample body JSON (optional)'
              className="bg-slate-800 border border-slate-700 rounded px-3 py-2 text-sm md:col-span-3" />
            <input value={schema} onChange={(e) => setSchema(e.target.value)} placeholder='Expected response schema (optional), e.g. {"id":0,"name":""}'
              className="bg-slate-800 border border-slate-700 rounded px-3 py-2 text-sm md:col-span-3" />
          </div>
          <button onClick={addApi} disabled={busy}
            className="bg-emerald-600 hover:bg-emerald-500 disabled:opacity-50 text-white px-4 py-2 rounded text-sm">
            {busy ? "Working…" : "Add API"}
          </button>
          {message && (
            <p className="text-sm text-amber-300 break-words">{message}</p>
          )}
        </section>

        <section className="rounded-xl border border-slate-800 bg-slate-900/70 p-5">
          <h2 className="text-sm font-medium text-slate-300 mb-3">Registered APIs</h2>
          {apis.length === 0 && <p className="text-sm text-slate-400">No APIs added yet.</p>}
          {apis.length > 0 && (
            <div className="overflow-x-auto">
              <table className="w-full text-sm">
                <thead>
                  <tr className="text-left text-slate-400 border-b border-slate-800">
                    <th className="py-2 pr-4 font-medium">ID</th>
                    <th className="py-2 pr-4 font-medium">Name</th>
                    <th className="py-2 pr-4 font-medium">URL</th>
                    <th className="py-2 pr-4 font-medium">Method</th>
                    <th className="py-2 font-medium">Action</th>
                  </tr>
                </thead>
                <tbody>
                  {apis.map((a) => (
                    <tr key={a.id} className="border-b border-slate-800/60">
                      <td className="py-2 pr-4">{a.id}</td>
                      <td className="py-2 pr-4">{a.name}</td>
                      <td className="py-2 pr-4 break-all">{a.base_url}</td>
                      <td className="py-2 pr-4">{a.method}</td>
                      <td className="py-2">
                        <button onClick={() => checkApi(a.id)} disabled={busy}
                          className="bg-blue-600 hover:bg-blue-500 disabled:opacity-50 text-white px-3 py-1 rounded text-xs">
                          Check now
                        </button>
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