// Page-side request shapes. Real RPCs live under ../api/<svc>.ts; this file
// is type-only now and exists purely so existing pages can keep their import
// path for the filter-form types. All mock data + async wrappers were removed
// in Iteration 13 once every page had been wired to the live gRPC-Web stack.

export interface FlightSearchParams {
  originCode?: string;
  destinationCode?: string;
  departureDate?: string;
  // Free-text query from the global navbar search. The flight adapter
  // resolves it to an originCode / destinationCode by matching against the
  // known airports list (city, code, name). When no airport matches, the
  // adapter short-circuits to 0 flights — the empty-state nudge on
  // SearchResultPage then redirects the user to hotels.
  query?: string;
  maxTransits?: number;
  minPrice?: number;
  maxPrice?: number;
  sort?:
    | "price_asc"
    | "price_desc"
    | "duration_asc"
    | "duration_desc"
    | "depart_asc"
    | "transits_asc";
  page?: number;
  pageSize?: number;
}

export interface HotelSearchParams {
  city?: string;
  minStars?: number;
  facilityIds?: string[];
  minPrice?: number;
  maxPrice?: number;
  sort?: "rating_desc" | "price_asc" | "price_desc" | "rooms_desc" | "reviews_desc";
  page?: number;
  pageSize?: number;
}

export interface SearchSuggestion {
  query: string;
  kind: "flight" | "hotel" | "mixed";
  count: number;
}
