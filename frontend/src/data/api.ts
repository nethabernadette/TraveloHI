

export interface FlightSearchParams {
  originCode?: string;
  destinationCode?: string;
  departureDate?: string;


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
