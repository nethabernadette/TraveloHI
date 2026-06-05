import { createContext, useCallback, useContext, useEffect, useMemo, useState, type ReactNode } from "react";
import { formatPrice } from "../utils/format";
import { type Currency, setCurrentCurrency, getUsdToIdr, setUsdToIdr } from "../utils/currency";


const FX_ENDPOINT = "https://open.er-api.com/v6/latest/USD";


const STORAGE_KEY = "travelohi.currency";

interface CurrencyContextValue {
  currency: Currency;
  setCurrency: (c: Currency) => void;
  
  usdToIdr: number;


  format: (minorUnitsUSD: number) => string;
}

const CurrencyContext = createContext<CurrencyContextValue | null>(null);

export function CurrencyProvider({ children }: { children: ReactNode }) {
  const [currency, setCurrencyState] = useState<Currency>(() => {
    const stored = typeof window !== "undefined" ? window.localStorage.getItem(STORAGE_KEY) : null;
    const initial: Currency = stored === "IDR" ? "IDR" : "USD";
    
    
    setCurrentCurrency(initial);
    return initial;
  });


  const [usdToIdr, setUsdToIdrState] = useState<number>(() => getUsdToIdr());

  const setCurrency = useCallback((c: Currency) => {
    setCurrencyState(c);
    setCurrentCurrency(c);
    window.localStorage.setItem(STORAGE_KEY, c);
  }, []);

  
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


  useEffect(() => {
    let alive = true;
    fetch(FX_ENDPOINT)
      .then((r) => r.json())
      .then((data) => {
        const idr = data?.rates?.IDR;
        if (alive && typeof idr === "number" && idr > 0) {
          setUsdToIdr(idr);        
          setUsdToIdrState(idr);   
        }
      })
      .catch(() => {
         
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
