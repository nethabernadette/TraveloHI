

import { flightClient } from "./client";
import { FlightSort, type Flight as PbFlight, type SearchRequest } from "../proto/flight";
import type { Flight, Airport, Airline } from "../data/types";
import type { FlightSearchParams } from "../data/api";

function mapSort(s: FlightSearchParams["sort"]): FlightSort {
  switch (s) {
    case "price_asc": return FlightSort.PRICE_ASC;
    case "price_desc": return FlightSort.PRICE_DESC;
    case "duration_asc": return FlightSort.DURATION_ASC;
    case "duration_desc": return FlightSort.DURATION_DESC;
    case "depart_asc": return FlightSort.DEPART_ASC;
    case "transits_asc": return FlightSort.TRANSITS_ASC;
    default: return FlightSort.PRICE_ASC;
  }
}

function toFlight(f: PbFlight): Flight {
  return {
    id: f.id,
    airline: {
      id: f.airline?.id ?? "",
      code: f.airline?.code ?? "",
      name: f.airline?.name ?? "",
      logoUrl: f.airline?.logoUrl ?? "",
    },
    flightNumber: f.flightNumber,
    origin: {
      id: f.origin?.id ?? "",
      code: f.origin?.code ?? "",
      name: f.origin?.name ?? "",
      city: f.origin?.city ?? "",
      country: f.origin?.country ?? "",
    },
    destination: {
      id: f.destination?.id ?? "",
      code: f.destination?.code ?? "",
      name: f.destination?.name ?? "",
      city: f.destination?.city ?? "",
      country: f.destination?.country ?? "",
    },
    departureAt: f.departureAt,
    arrivalAt: f.arrivalAt,
    transitCount: f.transitCount,
    basePrice: f.basePrice,
    currency: f.currency || "USD",
    totalSeats: f.totalSeats,
    availableSeats: f.availableSeats,
  };
}

export async function listAirports(): Promise<Airport[]> {
  const res = await flightClient.ListAirports({});
  return res.airports.map((a) => ({
    id: a.id,
    code: a.code,
    name: a.name,
    city: a.city,
    country: a.country,
  }));
}


export async function listAirlines(): Promise<Airline[]> {
  const res = await flightClient.ListAirlines({});
  return res.airlines.map((a) => ({
    id: a.id,
    code: a.code,
    name: a.name,
    logoUrl: a.logoUrl,
  }));
}

export async function getPopularDestinations(limit = 5) {
  const res = await flightClient.GetPopularDestinations({ limit });
  return res.destinations.map((d) => ({
    airport: {
      id: d.airport?.id ?? "",
      code: d.airport?.code ?? "",
      name: d.airport?.name ?? "",
      city: d.airport?.city ?? "",
      country: d.airport?.country ?? "",
    },
    rank: d.rank,
  }));
}

export async function getFlight(id: string): Promise<Flight | undefined> {
  try {
    const f = await flightClient.GetFlight({ id });
    return toFlight(f);
  } catch {
    return undefined;
  }
}

export async function getSeatMap(flightId: string) {
  const res = await flightClient.GetSeatMap({ flightId });
  return {
    flightId: res.flightId,
    rows: res.rows,
    cols: res.cols,
    seats: res.seats.map((s) => ({
      id: s.id,
      flightId: s.flightId,
      row: s.row,
      col: s.col,
      seatClass: (s.class === 2 ? "BUSINESS" : s.class === 3 ? "FIRST" : "ECONOMY") as
        | "ECONOMY"
        | "BUSINESS"
        | "FIRST",
      priceAddon: s.priceAddon,
      isTaken: s.isTaken,
    })),
  };
}

export async function getLuggageOptions(flightId: string) {
  const res = await flightClient.GetLuggageOptions({ flightId });
  return res.options.map((o) => ({
    id: o.id,
    flightId: o.flightId,
    weightKg: o.weightKg,
    price: o.price,
    currency: o.currency,
  }));
}


let cachedAirports: Airport[] | null = null;
async function ensureAirports(): Promise<Airport[]> {
  if (cachedAirports) return cachedAirports;
  cachedAirports = await listAirports();
  return cachedAirports;
}


function resolveQueryToAirport(query: string, airports: Airport[]): Airport | null {
  const q = query.trim().toLowerCase();
  if (!q) return null;
  
  const byCode = airports.find((a) => a.code.toLowerCase() === q);
  if (byCode) return byCode;
  
  const byCity = airports.find(
    (a) => a.city.toLowerCase().includes(q) || a.name.toLowerCase().includes(q),
  );
  return byCity ?? null;
}

export async function searchFlights(
  params: FlightSearchParams,
): Promise<{ flights: Flight[]; total: number; page: number; pageSize: number }> {
  let originCode = params.originCode ?? "";
  let destinationCode = params.destinationCode ?? "";


  if (!originCode && !destinationCode && params.query) {
    const airports = await ensureAirports();
    const match = resolveQueryToAirport(params.query, airports);
    if (match) {
      destinationCode = match.code;
    } else {
      return { flights: [], total: 0, page: params.page ?? 1, pageSize: params.pageSize ?? 20 };
    }
  }

  const req: Partial<SearchRequest> = {
    originCode,
    destinationCode,
    departureDate: params.departureDate ?? "",
    maxTransits: params.maxTransits ?? -1,
    minPrice: params.minPrice ?? 0,
    maxPrice: params.maxPrice ?? 0,
    sort: mapSort(params.sort),
    page: params.page ?? 1,
    pageSize: params.pageSize ?? 20,
  };
  const res = await flightClient.Search(req);
  return {
    flights: res.flights.map(toFlight),
    total: res.total,
    page: res.page,
    pageSize: res.pageSize,
  };
}
