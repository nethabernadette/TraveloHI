// Real gRPC-Web adapter for search-service. The federated Search RPC is
// public; GetUserHistory is auth-gated and falls back to empty for anonymous.

import { searchClient, authMeta } from "./client";
import { SearchKind, type UserHistoryEntry } from "../proto/search";
import type { SearchSuggestion } from "../data/api";

export async function getPopularSearches(limit = 5): Promise<SearchSuggestion[]> {
  const res = await searchClient.GetPopularSearches({ limit });
  return res.terms.map((t) => ({ query: t.query, kind: "mixed" as const, count: t.count }));
}

export async function getRecentSearches(limit = 5): Promise<SearchSuggestion[]> {
  try {
    const res = await searchClient.GetUserHistory({ limit }, authMeta());
    return res.entries.map((e: UserHistoryEntry) => ({
      query: e.query,
      kind: e.kind === SearchKind.FLIGHT ? "flight" : e.kind === SearchKind.HOTEL ? "hotel" : "mixed",
      count: 0,
    }));
  } catch {
    return [];
  }
}

export async function recordSearch(query: string, kind: "ALL" | "FLIGHT" | "HOTEL" = "ALL"): Promise<void> {
  const k = kind === "FLIGHT" ? SearchKind.FLIGHT : kind === "HOTEL" ? SearchKind.HOTEL : SearchKind.ALL;
  try {
    await searchClient.RecordSearch({ query, kind: k }, authMeta());
  } catch {
    // silent — recording is best-effort
  }
}

// recordRecentSearch is the popover-shape adapter: pages and the NavBar deal
// in "flight" | "hotel" | "mixed" strings (see SearchSuggestion); the proto
// expects the SearchKind enum and "ALL" for mixed. We dedup nothing here —
// the server keeps a per-user history that GetUserHistory already returns in
// most-recent-first order and de-duplicates by query.
export async function recordRecentSearch(query: string, kind: "flight" | "hotel" | "mixed"): Promise<void> {
  const k = kind === "flight" ? "FLIGHT" : kind === "hotel" ? "HOTEL" : "ALL";
  await recordSearch(query, k);
}
