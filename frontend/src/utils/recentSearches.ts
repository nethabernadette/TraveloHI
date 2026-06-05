

const KEY = "travelohi.recent_searches";
const MAX = 3;

export type SearchKind = "flight" | "hotel" | "mixed";

export interface RecentSearch {
  query: string;
  kind: SearchKind;
  at: number; 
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


  const filtered = current.filter((r) => r.query.toLowerCase() !== q.toLowerCase());
  const next = [{ query: q, kind, at: now }, ...filtered].slice(0, MAX);
  try {
    window.localStorage.setItem(KEY, JSON.stringify(next));
  } catch {
    
  }
}

export function clearRecent(): void {
  try {
    window.localStorage.removeItem(KEY);
  } catch {
    
  }
}
