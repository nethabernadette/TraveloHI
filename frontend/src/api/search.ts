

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
    
  }
}


export async function recordRecentSearch(query: string, kind: "flight" | "hotel" | "mixed"): Promise<void> {
  const k = kind === "flight" ? "FLIGHT" : kind === "hotel" ? "HOTEL" : "ALL";
  await recordSearch(query, k);
}
