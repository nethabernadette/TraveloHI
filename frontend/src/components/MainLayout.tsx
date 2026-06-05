import type { ReactNode } from "react";
import { NavBar } from "./NavBar";
import { Footer } from "./Footer";
import { useCurrency } from "../contexts/CurrencyContext";

// Wraps NavBar + content + Footer for all public/authed pages (not auth pages).
//
// The useCurrency() call here is intentional: it subscribes this layout to
// CurrencyProvider so the entire child subtree re-renders when the user flips
// USD ↔ IDR. Pages can keep calling the plain `formatPrice(minor)` helper
// without each one needing its own context consumer — the singleton in
// utils/currency.ts always returns the current value, and the layout-level
// re-render guarantees the children pick it up.
export function MainLayout({ children }: { children: ReactNode }) {
  useCurrency();
  return (
    <div style={{ display: "flex", flexDirection: "column", minHeight: "100%" }}>
      <NavBar />
      <main style={{ flex: 1 }}>{children}</main>
      <Footer />
    </div>
  );
}
