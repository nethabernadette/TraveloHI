// Formatting helpers used across pages. All price values are stored as minor
// units of USD (cents) per the proto contract. Display can be flipped to IDR
// via the CurrencyProvider — see currency.ts in this folder.

import { getCurrentCurrency, getUsdToIdr } from "./currency";

/**
 * Format a stored-USD-minor-units price for display.
 *
 * Centralized so every price in the app reads from the single
 * CurrencyProvider state. Callers never need to thread the currency through
 * — flipping the navbar dropdown re-renders every consumer naturally because
 * the provider re-renders the React tree, and uncontrolled DOM (e.g. canvas)
 * picks up the new value on its next paint.
 *
 * Backwards-compat: the second `currency` argument is optional and overrides
 * the global state when supplied (used in a couple of places that want to
 * force a specific display, like the cart's USD-only wallet pill).
 *
 * Examples:
 *   formatPrice(15_000)              // current = USD → "$150.00"
 *   formatPrice(15_000)              // current = IDR → "Rp 2.400.000"
 *   formatPrice(15_000, "USD")       // always "$150.00"
 */
export function formatPrice(minorUnitsUSD: number, currency?: "USD" | "IDR"): string {
  const target = currency ?? getCurrentCurrency();
  const majorUSD = minorUnitsUSD / 100;
  if (target === "IDR") {
    // Convert USD major → IDR major using the current rate (live FX when
    // loaded, else the 18,000 default), then group with id-ID locale.
    const idrMajor = Math.round(majorUSD * getUsdToIdr());
    return `Rp ${idrMajor.toLocaleString("id-ID", { minimumFractionDigits: 0 })}`;
  }
  return `$${majorUSD.toLocaleString("en-US", { minimumFractionDigits: 2, maximumFractionDigits: 2 })}`;
}

/**
 * Calculate and format duration between two unix timestamps.
 * Returns "2h 30m" style string.
 */
export function formatDuration(departUnix: number, arriveUnix: number): string {
  const totalMins = Math.round((arriveUnix - departUnix) / 60);
  const h = Math.floor(totalMins / 60);
  const m = totalMins % 60;
  if (h === 0) return `${m}m`;
  if (m === 0) return `${h}h`;
  return `${h}h ${m}m`;
}

/**
 * Format a unix timestamp to a short time string.
 * Returns "06:30" style.
 */
export function formatTime(unix: number): string {
  const d = new Date(unix * 1000);
  return d.toLocaleTimeString("en-GB", { hour: "2-digit", minute: "2-digit" });
}

/**
 * Format a unix timestamp to a date string.
 * Returns "Mon, 20 May" style.
 */
export function formatDate(unix: number): string {
  const d = new Date(unix * 1000);
  return d.toLocaleDateString("en-US", { weekday: "short", day: "numeric", month: "short" });
}

/**
 * Format a unix timestamp to a full date+time string.
 * Returns "Mon, 20 May 2026 at 06:30" style.
 */
export function formatDateTime(unix: number): string {
  const d = new Date(unix * 1000);
  return d.toLocaleDateString("en-US", {
    weekday: "short", day: "numeric", month: "short", year: "numeric",
  }) + " at " + formatTime(unix);
}

/**
 * Format a date string like "2026-05-20" to "Tue, 20 May".
 */
export function formatDateStr(dateStr: string): string {
  const d = new Date(dateStr + "T00:00:00");
  return d.toLocaleDateString("en-US", { weekday: "short", day: "numeric", month: "short" });
}

/**
 * Return "x days ago" or the date if older than 30 days.
 */
export function timeAgo(unix: number): string {
  const diffSec = Math.floor(Date.now() / 1000) - unix;
  const days = Math.floor(diffSec / 86400);
  if (days < 1) return "today";
  if (days === 1) return "yesterday";
  if (days < 30) return `${days} days ago`;
  return formatDate(unix);
}
