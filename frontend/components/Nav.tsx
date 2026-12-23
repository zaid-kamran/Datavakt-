"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";

const links = [
  { href: "/dashboard", label: "Dashboard" },
  { href: "/security", label: "Security" },
  { href: "/policies", label: "Policies" },
  { href: "/incidents", label: "Incidents" },
];

export default function Nav() {
  const pathname = usePathname();
  return (
    <header className="border-b border-slate-800 bg-slate-950">
      <nav className="max-w-6xl mx-auto flex items-center gap-6 px-6 py-3 text-sm">
        <span className="font-semibold tracking-tight text-emerald-400">
          NORGUARD
        </span>
        {links.map((l) => {
          const active = pathname === l.href;
          return (
            <Link
              key={l.href}
              href={l.href}
              className={
                "transition-colors " +
                (active
                  ? "text-slate-100"
                  : "text-slate-400 hover:text-slate-200")
              }
            >
              {l.label}
            </Link>
          );
        })}
      </nav>
    </header>
  );
}
