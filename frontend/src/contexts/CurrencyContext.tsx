import { createContext, useCallback, useContext, useEffect, useMemo, useState, type ReactNode } from "react";
import { formatPrice } from "../utils/format";
import { type Currency, setCurrentCurrency, getUsdToIdr, setUsdToIdr } from "../utils/currency";

// Free, no-key, CORS-enabled FX endpoint. Returns { rates: { IDR: number, … } }.
// Best-effort only — any failure falls back to the 18,000 default in
// currency.ts, so the app works fully offline / behind a firewall.
const FX_ENDPOINT = "https://open.er-api.com/v6/latest/USD";

// USD ↔ IDR display toggle. The proto contract is always minor units (USD
// cents) — we don't *convert* on the wire, we re-label client-side using a
// fixed reference rate. The actual formatting lives in utils/format.ts so
// non-React code (canvas painters, helpers) can use it too. This provider
// just keeps the React tree subscribed and syncs the module-level singleton
// on every change.

const STORAGE_KEY = "travelohi.currency";

interface CurrencyContextValue {
  currency: Currency;
  setCurrency: (c: Currency) => void;
  // Current USD→IDR rate (live when the FX feed has loaded, else 18,000).
  usdToIdr: number;
  // format wraps utils/format.formatPrice for components that prefer the
  // context API. Equivalent to formatPrice(minor) — both flip with the
  // current currency.
  format: (minorUnitsUSD: number) => string;
}

const CurrencyContext = createContext<CurrencyContextValue | null>(null);

export function CurrencyProvider({ children }: { children: ReactNode }) {
  const [currency, setCurrencyState] = useState<Currency>(() => {
    const stored = typeof window !== "undefined" ? window.localStorage.getItem(STORAGE_KEY) : null;
    const initial: Currency = stored === "IDR" ? "IDR" : "USD";
    // Seed the singleton on first render so anything formatted during the
    // initial paint reads the right currency instead of "USD" default.
    setCurrentCurrency(initial);
    return initial;
  });

  // Live FX rate. Seeded from the module default (18,000) and overwritten on
  // a successful fetch. Held in React state so a fresh rate re-renders every
  // price consumer subscribed through the context.
  const [usdToIdr, setUsdToIdrState] = useState<number>(() => getUsdToIdr());

  const setCurrency = useCallback((c: Currency) => {
    setCurrencyState(c);
    setCurrentCurrency(c);
    window.localStorage.setItem(STORAGE_KEY, c);
  }, []);

  // Sync if another tab flips it.
  useEffect(() => {
    const onStorage = (e: StorageEvent) => {
      if (e.key === STORAGE_KEY && (e.newValue === "USD" || e.newValue === "IDR")) {
        setCurrencyState(e.newValue);
        setCurrentCurrency(e.newValue);
      }
    };
    window.addEventListener("storage", onStorage);
    return () => window.removeEventListener("storage", onStorage);
  }, []);

  // Best-effort live FX fetch on mount. Updates both the module singleton
  // (so non-React code like the game canvas reads it) and React state (so
  // the tree re-renders with the fresh number). Fails silently → 18,000.
  useEffect(() => {
    let alive = true;
    fetch(FX_ENDPOINT)
      .then((r) => r.json())
      .then((data) => {
        const idr = data?.rates?.IDR;
        if (alive && typeof idr === "number" && idr > 0) {
          setUsdToIdr(idr);        // module singleton
          setUsdToIdrState(idr);   // React state → re-render
        }
      })
      .catch(() => {
        /* offline / blocked — keep the 18,000 default */
      });
    return () => { alive = false; };
  }, []);

  const value = useMemo<CurrencyContextValue>(
    () => ({
      currency,
      setCurrency,
      usdToIdr,
      format: (minor: number) => formatPrice(minor),
    }),
    [currency, setCurrency, usdToIdr],
  );

  return <CurrencyContext.Provider value={value}>{children}</CurrencyContext.Provider>;
}

export function useCurrency(): CurrencyContextValue {
  const ctx = useContext(CurrencyContext);
  if (!ctx) {
    throw new Error("useCurrency must be used within a CurrencyProvider");
  }
  return ctx;
}
