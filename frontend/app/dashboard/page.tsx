"use client";

import Link from "next/link";
import { useEffect, useState } from "react";
import { api, type AISystem, type IncidentAll } from "../../lib/norguard-api";

export default function DashboardPage() {
  const [orgId] = useState("1");
  const [systems, setSystems] = useState<AISystem[]>([]);
  const [incidents, setIncidents] = useState<IncidentAll[]>([]);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    Promise.all([api.listAISystems(orgId), api.listIncidentsAll(orgId)])
      .then(([sys, inc]) => {
        setSystems(sys);
        setIncidents(inc);
      })
      .catch((err) => setError(err instanceof Error ? err.message : "Failed to load"));
  }, [orgId]);

  const activeIncidents = incidents.filter((i) => i.status !== "resolved").length;
  const policyViolations = incidents.filter((i) => i.kind === "security").length;

  return (
    <main className="p-6 space-y-6">
      <div className="flex items-center justify-between">
        <h1 className="text-2xl font-semibold">NORGUARD AI Dashboard</h1>
        <Link className="underline text-sm" href="/incidents">
          View all incidents
        </Link>
      </div>
      {error && <p className="text-red-600">{error}</p>}
      <div className="grid grid-cols-1 sm:grid-cols-3 gap-4">
        <div className="border p-4">
          <div className="text-sm text-gray-500">Registered AI Systems</div>
          <div className="text-2xl font-semibold">{systems.length}</div>
        </div>
        <div className="border p-4">
          <div className="text-sm text-gray-500">Active Incidents</div>
          <div className="text-2xl font-semibold">{activeIncidents}</div>
        </div>
        <div className="border p-4">
          <div className="text-sm text-gray-500">Security Policy Violations</div>
          <div className="text-2xl font-semibold">{policyViolations}</div>
        </div>
      </div>
    </main>
  );
}
