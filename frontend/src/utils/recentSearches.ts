// Local-storage backed recent-search history for the global navbar.
//
// Why localStorage rather than the server-side search-service history:
//   - It works for guests (no JWT required), giving every visitor the same
//     UX.
//   - It works offline / when the search-service is down.
//   - It survives page reloads without an extra RPC.
//
// The list is intentionally capped at MAX (3) so the dropdown stays glanceable
// and we don't pretend to be a search history product. Newer entries push
// older ones out, and re-searching the same query just bumps it back to the
// top instead of duplicating.

const KEY = "travelohi.recent_searches";
const MAX = 3;

export type SearchKind = "flight" | "hotel" | "mixed";

export interface RecentSearch {
  query: string;
  kind: SearchKind;
  at: number; // unix ms — used to display "x minutes ago" if we ever want to
}

export function getRecent(): RecentSearch[] {
  try {
    const raw = window.localStorage.getItem(KEY);
    if (!raw) return [];
    const parsed = JSON.parse(raw) as RecentSearch[];
    if (!Array.isArray(parsed)) return [];
    return parsed.slice(0, MAX);
  } catch {
    return [];
  }
}

export function recordRecent(query: string, kind: SearchKind): void {
  const q = query.trim();
  if (!q) return;
  const now = Date.now();
  const current = getRecent();
  // Dedup by case-insensitive query: re-typing the same thing bumps it to
  // the top without duplicating, and the kind tag refreshes to whatever
  // category the user was in when they re-ran the search.
  const filtered = current.filter((r) => r.query.toLowerCase() !== q.toLowerCase());
  const next = [{ query: q, kind, at: now }, ...filtered].slice(0, MAX);
  try {
    window.localStorage.setItem(KEY, JSON.stringify(next));
  } catch {
    // Quota errors are non-fatal — just drop the write.
  }
}

export function clearRecent(): void {
  try {
    window.localStorage.removeItem(KEY);
  } catch {
    // ignore
  }
}
