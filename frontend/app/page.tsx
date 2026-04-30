"use client";

import { useState } from "react";
import useSWR from "swr";

type Holding = { symbol: string; balance: string; decimals: number; usdValue: number };
type Portfolio = { wallet: string; totalUsd: number; holdings: Holding[]; fetchedAt: string };

const API = process.env.NEXT_PUBLIC_API_URL ?? "http://localhost:8080";
const fetcher = (url: string) => fetch(url).then((r) => r.json());

export default function Page() {
  const [wallet, setWallet] = useState("");
  const [submitted, setSubmitted] = useState<string | null>(null);
  const { data, error, isLoading } = useSWR<Portfolio>(
    submitted ? `${API}/api/portfolio/${submitted}` : null,
    fetcher,
    { refreshInterval: 30_000 },
  );

  return (
    <main style={{ maxWidth: 880, margin: "60px auto", padding: 24 }}>
      <h1 style={{ fontSize: 28, marginBottom: 8 }}>DeFi Portfolio Tracker</h1>
      <p style={{ color: "#8a92a6", marginTop: 0 }}>Watch any Ethereum wallet's stablecoin & ETH holdings.</p>

      <form
        onSubmit={(e) => {
          e.preventDefault();
          setSubmitted(wallet.trim());
        }}
        style={{ display: "flex", gap: 8, marginTop: 24 }}
      >
        <input
          value={wallet}
          onChange={(e) => setWallet(e.target.value)}
          placeholder="0x..."
          style={{ flex: 1, padding: 12, background: "#151823", color: "#fff", border: "1px solid #2a2f3d", borderRadius: 8 }}
        />
        <button type="submit" style={{ padding: "0 20px", background: "#5b8cff", color: "#fff", border: 0, borderRadius: 8, cursor: "pointer" }}>
          Track
        </button>
      </form>

      {isLoading && <p style={{ marginTop: 24 }}>Loading…</p>}
      {error && <p style={{ marginTop: 24, color: "#ff6b6b" }}>Failed to load portfolio.</p>}
      {data && (
        <section style={{ marginTop: 32 }}>
          <h2 style={{ fontSize: 36, margin: 0 }}>${data.totalUsd.toLocaleString(undefined, { maximumFractionDigits: 2 })}</h2>
          <p style={{ color: "#8a92a6", marginTop: 4 }}>Total value · {data.holdings?.length ?? 0} assets</p>
          <ul style={{ listStyle: "none", padding: 0, marginTop: 24 }}>
            {(data.holdings ?? []).map((h) => (
              <li key={h.symbol} style={{ display: "flex", justifyContent: "space-between", padding: "16px 20px", background: "#151823", borderRadius: 12, marginBottom: 8 }}>
                <strong>{h.symbol}</strong>
                <span>${h.usdValue.toLocaleString(undefined, { maximumFractionDigits: 2 })}</span>
              </li>
            ))}
          </ul>
        </section>
      )}
    </main>
  );
}
