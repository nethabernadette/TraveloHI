

import { getCurrentCurrency, getUsdToIdr } from "./currency";


export function formatPrice(minorUnitsUSD: number, currency?: "USD" | "IDR"): string {
  const target = currency ?? getCurrentCurrency();
  const majorUSD = minorUnitsUSD / 100;
  if (target === "IDR") {
    
    
    const idrMajor = Math.round(majorUSD * getUsdToIdr());
    return `Rp ${idrMajor.toLocaleString("id-ID", { minimumFractionDigits: 0 })}`;
  }
  return `$${majorUSD.toLocaleString("en-US", { minimumFractionDigits: 2, maximumFractionDigits: 2 })}`;
}


export function formatDuration(departUnix: number, arriveUnix: number): string {
  const totalMins = Math.round((arriveUnix - departUnix) / 60);
  const h = Math.floor(totalMins / 60);
  const m = totalMins % 60;
  if (h === 0) return `${m}m`;
  if (m === 0) return `${h}h`;
  return `${h}h ${m}m`;
}


export function formatTime(unix: number): string {
  const d = new Date(unix * 1000);
  return d.toLocaleTimeString("en-GB", { hour: "2-digit", minute: "2-digit" });
}


export function formatDate(unix: number): string {
  const d = new Date(unix * 1000);
  return d.toLocaleDateString("en-US", { weekday: "short", day: "numeric", month: "short" });
}


export function formatDateTime(unix: number): string {
  const d = new Date(unix * 1000);
  return d.toLocaleDateString("en-US", {
    weekday: "short", day: "numeric", month: "short", year: "numeric",
  }) + " at " + formatTime(unix);
}


export function formatDateStr(dateStr: string): string {
  const d = new Date(dateStr + "T00:00:00");
  return d.toLocaleDateString("en-US", { weekday: "short", day: "numeric", month: "short" });
}


export function timeAgo(unix: number): string {
  const diffSec = Math.floor(Date.now() / 1000) - unix;
  const days = Math.floor(diffSec / 86400);
  if (days < 1) return "today";
  if (days === 1) return "yesterday";
  if (days < 30) return `${days} days ago`;
  return formatDate(unix);
}
