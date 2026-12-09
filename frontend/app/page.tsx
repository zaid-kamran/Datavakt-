"use client";

import { useEffect, useState } from "react";

type APIRequest = { name: string; url: string; status: string; };
type Incident = { id: number; source_id: number; description: string; status: string; started_at: string; resolved_at: string | null; };
type HistoryRecord = { id: number; source_id: number; status_code: number; response_time_ms: number; checked_at: string; };

export default function Dashboard() {
  const [sources, setSources] = useState<APIRequest[]>([]);
  const [incidents, setIncidents] = useState<Incident[]>([]);
  const [history, setHistory] = useState<HistoryRecord[]>([]);
  const [loading, setLoading] = useState(true);
  
  const [aiReports, setAiReports] = useState<Record<number, string>>({});
  const [investigating, setInvestigating] = useState<number | null>(null);

  // SMART URL DETECTION: 
  // If we are on localhost, use local Go server. If on Vercel, use Render.
  const isLocal = typeof window !== "undefined" && window.location.hostname === "localhost";
  const apiUrl = isLocal ? "http://localhost:8080" : "https://datavakt-backend.onrender.com";

  useEffect(() => {
    const fetchWithRetry = async (url: string, retries = 4) => {
      for (let i = 0; i < retries; i++) {
        try {
          const res = await fetch(url);
          if (res.ok) return await res.json();
        } catch (err) {
          if (i === retries - 1) throw err;
          await new Promise((resolve) => setTimeout(resolve, 3000));
        }
      }
    };

    Promise.all([
      fetchWithRetry(`${apiUrl}/api/sources`),
      fetchWithRetry(`${apiUrl}/api/incidents`),
      fetchWithRetry(`${apiUrl}/api/history`),
    ])
      .then(([sourcesData, incidentsData, historyData]) => {
        setSources(sourcesData || []);
        setIncidents(incidentsData || []);
        setHistory(historyData || []);
        setLoading(false);
      })
      .catch((err) => {
        console.error("Failed to fetch data", err);
        setLoading(false);
      });
  }, [apiUrl]);

  const investigateIncident = async (id: number) => {
    setInvestigating(id);
    try {
      const res = await fetch(`${apiUrl}/api/investigate?id=${id}`);
      
      if (!res.ok) {
        throw new Error("Cloud backend cannot reach local Ollama.");
      }
      
      const data = await res.json();
      setAiReports((prev) => ({ ...prev, [id]: data.report }));
    } catch (err: any) {
      if (isLocal) {
        alert(`Error: ${err.message}. Make sure Ollama is running locally!`);
      } else {
        alert(`🤖 AI Notice: The AI agent is designed to run 100% locally for privacy and to avoid API costs. Deploy it locally to see the magic!`);
      }
    } finally {
      setInvestigating(null);
    }
  };

  if (loading) {
    return (
      <main className="min-h-screen bg-gray-900 text-white p-10 flex items-center justify-center">
        <div className="text-center">
          <p className="text-xl text-blue-400 animate-pulse mb-2">Waking up the backend...</p>
        </div>
      </main>
    );
  }

  return (
    <main className="min-h-screen bg-gray-900 text-white p-10 font-sans">
      <div className="max-w-6xl mx-auto space-y-10">
        
        <header>
          <h1 className="text-4xl font-bold mb-2">DataVakt Dashboard</h1>
          <p className="text-gray-400">Monitoring the health of your APIs</p>
        </header>

        <section>
          <h2 className="text-2xl font-semibold mb-4 border-b border-gray-700 pb-2">Monitored Sources</h2>
          <div className="grid gap-4 md:grid-cols-2">
            {sources.map((source, index) => (
              <div key={index} className="bg-gray-800 p-6 rounded-xl border border-gray-700 shadow-lg">
                <div className="flex justify-between items-center">
                  <h3 className="text-xl font-semibold text-white">{source.name}</h3>
                  <span className="bg-green-500/20 text-green-400 px-3 py-1 rounded-full text-sm font-medium">{source.status}</span>
                </div>
                <p className="text-gray-400 mt-2 font-mono text-sm">{source.url}</p>
              </div>
            ))}
          </div>
        </section>

        <section>
          <h2 className="text-2xl font-semibold mb-4 border-b border-gray-700 pb-2">Recent Incidents</h2>
          {incidents.length === 0 ? (
            <p className="text-gray-500 italic">No incidents recorded yet.</p>
          ) : (
            <div className="space-y-4">
              {incidents.map((incident) => (
                <div key={incident.id} className={`p-4 rounded-lg border-l-4 ${incident.status === 'open' ? 'border-red-500 bg-red-500/10' : 'border-green-500 bg-green-500/10'}`}>
                  <div className="flex justify-between items-start">
                    <div>
                      <p className="font-semibold">{incident.description}</p>
                      <p className="text-gray-400 text-sm mt-1">Source ID: {incident.source_id} | Started: {new Date(incident.started_at).toLocaleString()}</p>
                    </div>
                    
                    <button 
                      onClick={() => investigateIncident(incident.id)}
                      disabled={investigating === incident.id}
                      className="bg-purple-600 hover:bg-purple-700 text-white text-xs font-bold py-2 px-4 rounded transition-colors disabled:opacity-50"
                    >
                      {investigating === incident.id ? "🤖 Thinking..." : "🤖 Investigate with AI"}
                    </button>
                  </div>
                  
                  {aiReports[incident.id] && (
                    <div className="mt-4 p-4 bg-gray-900/50 rounded border border-purple-500/30">
                      <p className="text-purple-400 text-xs font-bold uppercase mb-2">AI SRE Investigation Report</p>
                      <p className="text-gray-300 text-sm whitespace-pre-wrap">{aiReports[incident.id]}</p>
                    </div>
                  )}
                </div>
              ))}
            </div>
          )}
        </section>

        <section>
          <h2 className="text-2xl font-semibold mb-4 border-b border-gray-700 pb-2">Recent Monitoring History</h2>
          <div className="bg-gray-800 rounded-xl border border-gray-700 overflow-hidden">
            <table className="w-full text-left text-sm">
              <thead className="bg-gray-750 text-gray-400 border-b border-gray-700">
                <tr>
                  <th className="px-6 py-4">Source ID</th>
                  <th className="px-6 py-4">Status Code</th>
                  <th className="px-6 py-4">Response Time</th>
                  <th className="px-6 py-4">Checked At</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-gray-700">
                {history.map((record) => (
                  <tr key={record.id} className="hover:bg-gray-700/50 transition-colors">
                    <td className="px-6 py-4">API #{record.source_id}</td>
                    <td className="px-6 py-4">
                      <span className={`px-2 py-1 rounded text-xs font-bold ${record.status_code === 200 ? 'bg-green-500/20 text-green-400' : 'bg-red-500/20 text-red-400'}`}>{record.status_code}</span>
                    </td>
                    <td className="px-6 py-4 text-gray-300">{record.response_time_ms} ms</td>
                    <td className="px-6 py-4 text-gray-400">{new Date(record.checked_at).toLocaleString()}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </section>

      </div>
    </main>
  );
}