import type { ReactNode } from "react";
import { NavBar } from "./NavBar";
import { Footer } from "./Footer";
import { useCurrency } from "../contexts/CurrencyContext";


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
