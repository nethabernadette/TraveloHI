// Module-level currency singleton. Lets utils/format.ts and any non-React
// code (e.g. canvas painters in /game) read the current display currency
// without importing the React context.
//
// Why a module singleton instead of threading through props or context:
//   - There are hundreds of formatPrice() call sites across the app. Threading
//     a currency arg through each would either need every page to call
//     useCurrency() and pass it (lots of churn), or every component touching
//     a price to be re-mounted under a Context consumer.
//   - The singleton is set exactly once per change by CurrencyProvider's
//     useEffect, and CurrencyProvider's re-render bubbles down so every
//     React subtree re-renders too. The singleton just makes the *value*
//     readable from non-React utility code.

export type Currency = "USD" | "IDR";

// Default USD→IDR reference rate. Used until (and if) the live FX feed in
// CurrencyProvider returns a fresher number. The backend always quotes USD
// minor units; we re-label client-side.
export const DEFAULT_USD_TO_IDR = 18_000;

// Backwards-compat alias for any code still importing the old constant. New
// code should call getUsdToIdr() so it picks up the live rate when present.
export const USD_TO_IDR = DEFAULT_USD_TO_IDR;

let current: Currency = "USD";
let rate = DEFAULT_USD_TO_IDR;

export function getCurrentCurrency(): Currency {
  return current;
}

export function setCurrentCurrency(c: Currency): void {
  current = c;
}

/** Current USD→IDR rate (live value when the FX feed has loaded). */
export function getUsdToIdr(): number {
  return rate;
}

/** Set by CurrencyProvider after a successful live FX fetch. Ignores bad values. */
export function setUsdToIdr(r: number): void {
  if (Number.isFinite(r) && r > 0) {
    rate = r;
  }
}
