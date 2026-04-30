import type { ReactNode } from "react";

export const metadata = { title: "DeFi Portfolio Tracker" };

export default function RootLayout({ children }: { children: ReactNode }) {
  return (
    <html lang="en">
      <body style={{ fontFamily: "system-ui, sans-serif", margin: 0, background: "#0b0d12", color: "#e7e9ee" }}>
        {children}
      </body>
    </html>
  );
}
