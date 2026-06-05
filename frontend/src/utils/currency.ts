

export type Currency = "USD" | "IDR";


export const DEFAULT_USD_TO_IDR = 18_000;


export const USD_TO_IDR = DEFAULT_USD_TO_IDR;

let current: Currency = "USD";
let rate = DEFAULT_USD_TO_IDR;

export function getCurrentCurrency(): Currency {
  return current;
}

export function setCurrentCurrency(c: Currency): void {
  current = c;
}

 
export function getUsdToIdr(): number {
  return rate;
}

 
export function setUsdToIdr(r: number): void {
  if (Number.isFinite(r) && r > 0) {
    rate = r;
  }
}
