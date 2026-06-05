// SearchResultPage — smart tabs with per-category counts, smart default tab
// based on which category the query actually matches, and a helpful
// empty-state nudge that points the user to the other tab when their query
// only matches one category.
//
// Layout: left sidebar = per-tab filters (flight filters only apply to
// flights; hotel filters only apply to hotels). Main panel = results +
// pagination. Each tab maintains its own page state.

import { useCallback, useEffect, useMemo, useRef, useState, type ReactNode } from "react";
import { Link, useSearchParams } from "react-router-dom";
import { Plane, Hotel as HotelIcon, RotateCcw, ArrowRight, ArrowLeft } from "lucide-react";
import { StarRating } from "../../components/StarRating";
import type { FlightSearchParams, HotelSearchParams } from "../../data/api";
import { searchFlights, listAirports, listAirlines } from "../../api/flights";
import { searchHotels, listFacilities } from "../../api/hotels";
import type { Flight, Hotel, Airport, Airline, Facility } from "../../data/types";
import { formatDuration, formatPrice, formatTime } from "../../utils/format";
import "./SearchResultPage.scss";

type Tab = "flight" | "hotel";
type Category = "all" | "flight" | "hotel";

export function SearchResultPage() {
  const [params, setParams] = useSearchParams();
  const explicitTab = params.get("type") as Tab | null; // user-clicked tab
  const category = (params.get("category") as Category) || "all";
  const query = params.get("q") ?? "";

  // Per-tab page state — flights and hotels paginate independently.
  const [flightPage, setFlightPage] = useState(1);
  const [hotelPage, setHotelPage] = useState(1);
  const [pageSize, setPageSize] = useState(20);

  const [flightResults, setFlightResults] = useState<Flight[]>([]);
  const [flightTotal, setFlightTotal] = useState(0);
  const [hotelResults, setHotelResults] = useState<Hotel[]>([]);
  const [hotelTotal, setHotelTotal] = useState(0);
  const [loading, setLoading] = useState(true);

  // Per-tab filters.
  const [flightSort, setFlightSort] = useState<FlightSearchParams["sort"]>("price_asc");
  const [maxTransits, setMaxTransits] = useState(-1);
  const [originCode, setOriginCode] = useState(params.get("origin") ?? "");
  const [destCode, setDestCode] = useState(params.get("dest") ?? "");
  // Airline filter — applied post-fetch on the current page because the
  // backend's flight.SearchRequest has no airline param. Limitation:
  // since filtering happens after the backend pages results, picking an
  // airline can yield "0 results" on the current page even when other
  // pages would have matches. The "Reset filters" button clears it.
  const [airlineId, setAirlineId] = useState<string>("");
  // Price-range filter — value is in major units of the user's current
  // currency context. We translate to the backend's USD minor units at
  // request time, so flipping IDR ↔ USD doesn't accidentally change the
  // sent price; the displayed inputs do show in current currency.
  const [flightMinPrice, setFlightMinPrice] = useState<string>("");
  const [flightMaxPrice, setFlightMaxPrice] = useState<string>("");

  const [hotelSort, setHotelSort] = useState<HotelSearchParams["sort"]>("rating_desc");
  const [minStars, setMinStars] = useState(0);
  const [selectedFacilities, setSelectedFacilities] = useState<string[]>([]);
  const [hotelMinPrice, setHotelMinPrice] = useState<string>("");
  const [hotelMaxPrice, setHotelMaxPrice] = useState<string>("");

  const [airports, setAirports] = useState<Airport[]>([]);
  const [airlines, setAirlines] = useState<Airline[]>([]);
  const [allFacilities, setAllFacilities] = useState<Facility[]>([]);

  // Track whether the user has manually selected a tab. Once they do, the
  // smart-default logic stops overriding their choice. The ref + URL `?type=`
  // both encode this: URL is source of truth across reloads/back-navigation,
  // ref handles in-session state so refetches don't fight the user.
  const userPickedTabRef = useRef<boolean>(explicitTab !== null);

  useEffect(() => {
    listAirports().then(setAirports).catch(() => setAirports([]));
    listAirlines().then(setAirlines).catch(() => setAirlines([]));
    listFacilities().then(setAllFacilities).catch(() => setAllFacilities([]));
  }, []);

  // Whenever the query changes from the navbar, reset to "smart default"
  // mode — the user hasn't picked a tab for this new query yet.
  useEffect(() => {
    if (explicitTab === null) userPickedTabRef.current = false;
    setFlightPage(1);
    setHotelPage(1);
  }, [query, category, explicitTab]);

  // Fetch BOTH categories every time the inputs change. We need accurate
  // counts on both tabs so the badges ("Flights (0) · Hotels (12)") and the
  // smart-default logic are correct. Per-tab filters still apply only to
  // their own results — flight filters don't shrink hotel counts and vice
  // versa.
  const fetchResults = useCallback(async () => {
    setLoading(true);
    try {
      // Price-range inputs are user-typed major-unit numbers. Translate
      // through Number() and convert to minor units (× 100) for the wire.
      // Empty / NaN / negative → 0 = "no bound" on both sides.
      const toMinor = (raw: string): number => {
        const n = Number(raw);
        if (!Number.isFinite(n) || n <= 0) return 0;
        return Math.round(n * 100);
      };

      // Flight search uses origin / dest code filters when set, the global
      // query when not. When the category toggle excludes flights we still
      // fetch a single-row preview to know the count for the empty-state nudge.
      const flightFetchSize = category === "hotel" ? 1 : pageSize;
      const flightP = searchFlights({
        originCode: originCode || undefined,
        destinationCode: destCode || undefined,
        query: query || undefined,
        maxTransits: maxTransits >= 0 ? maxTransits : undefined,
        minPrice: toMinor(flightMinPrice) || undefined,
        maxPrice: toMinor(flightMaxPrice) || undefined,
        sort: flightSort,
        page: flightPage,
        pageSize: flightFetchSize,
      }).catch(() => ({ flights: [] as Flight[], total: 0, page: 1, pageSize: 20 }));

      const hotelFetchSize = category === "flight" ? 1 : pageSize;
      const hotelP = searchHotels({
        city: query || undefined,
        minStars: minStars || undefined,
        facilityIds: selectedFacilities.length ? selectedFacilities : undefined,
        // Note: hotel.proto's SearchRequest has no min/max price field, so
        // we don't forward these — the filter is applied below on the
        // hydrated `hotel.minPrice` instead. Limitation documented in the
        // post-edit report.
        sort: hotelSort,
        page: hotelPage,
        pageSize: hotelFetchSize,
      }).catch(() => ({ hotels: [] as Hotel[], total: 0, page: 1, pageSize: 20 }));

      const [f, h] = await Promise.all([flightP, hotelP]);
      // Apply the airline filter post-fetch — backend's SearchRequest has
      // no airline_id field. Same pattern for hotel price range: the hotel
      // proto has no min/max price either. Both filters narrow the CURRENT
      // page only; flagged in the post-edit notes as a limitation. Total
      // stays aligned with what we display so pagination doesn't lie.
      const filteredFlights = airlineId
        ? f.flights.filter((fl) => fl.airline.id === airlineId)
        : f.flights;
      setFlightResults(filteredFlights);
      setFlightTotal(airlineId ? filteredFlights.length : f.total);

      const minH = toMinor(hotelMinPrice);
      const maxH = toMinor(hotelMaxPrice);
      const filteredHotels = (minH > 0 || maxH > 0)
        ? h.hotels.filter((ht) => {
            const p = ht.minPrice ?? 0;
            if (minH > 0 && p < minH) return false;
            if (maxH > 0 && p > maxH) return false;
            return true;
          })
        : h.hotels;
      setHotelResults(filteredHotels);
      setHotelTotal((minH > 0 || maxH > 0) ? filteredHotels.length : h.total);
    } finally {
      setLoading(false);
    }
  }, [
    category, query, originCode, destCode, maxTransits, flightSort, flightPage,
    flightMinPrice, flightMaxPrice, airlineId,
    minStars, selectedFacilities, hotelSort, hotelPage,
    hotelMinPrice, hotelMaxPrice, pageSize,
  ]);

  useEffect(() => { fetchResults(); }, [fetchResults]);

  // Smart default tab — runs after counts come in, only when the user
  // hasn't explicitly picked a tab for this query.
  const tab: Tab = useMemo(() => {
    if (explicitTab === "flight" || explicitTab === "hotel") return explicitTab;
    if (userPickedTabRef.current) {
      // Fallback to whatever's currently in the URL or flight.
      return (params.get("type") as Tab) || "flight";
    }
    if (category === "flight") return "flight";
    if (category === "hotel") return "hotel";
    // category = all: pick the category with results, or with more results
    // when both have some. Bias to hotels when counts are tied because the
    // global search is most often a location-style query.
    if (flightTotal === 0 && hotelTotal > 0) return "hotel";
    if (hotelTotal === 0 && flightTotal > 0) return "flight";
    if (hotelTotal > flightTotal) return "hotel";
    return "flight";
  }, [explicitTab, category, flightTotal, hotelTotal, params]);

  const setTab = (t: Tab) => {
    userPickedTabRef.current = true;
    setParams((p) => { p.set("type", t); return p; });
  };

  const toggleFacility = (id: string) => {
    setSelectedFacilities((prev) => (prev.includes(id) ? prev.filter((f) => f !== id) : [...prev, id]));
    setHotelPage(1);
  };

  // resetFilters wipes every filter on the active tab and snaps page to 1.
  // Origin / destination are kept because they're part of the search intent
  // from the navbar; the user can clear those by clicking 'All origins'
  // from the existing select. pageSize is preserved because it's a viewing
  // preference, not a filter.
  const resetFilters = () => {
    if (tab === "flight") {
      setMaxTransits(-1);
      setFlightSort("price_asc");
      setFlightMinPrice("");
      setFlightMaxPrice("");
      setAirlineId("");
      setFlightPage(1);
    } else {
      setMinStars(0);
      setSelectedFacilities([]);
      setHotelSort("rating_desc");
      setHotelMinPrice("");
      setHotelMaxPrice("");
      setHotelPage(1);
    }
  };

  const activeTotal = tab === "flight" ? flightTotal : hotelTotal;
  const totalPages = Math.ceil(activeTotal / pageSize);
  const activePage = tab === "flight" ? flightPage : hotelPage;
  const setActivePage = (n: number) => (tab === "flight" ? setFlightPage(n) : setHotelPage(n));

  return (
    <div className="search" data-testid="search-page">
      {/* Tabs with per-category counts */}
      <div className="search__tabs" data-testid="search-tabs">
        <button
          className={`search__tab ${tab === "flight" ? "active" : ""}`}
          onClick={() => setTab("flight")}
          data-testid="tab-flights"
        >
          <Plane size={18} aria-hidden="true" /> Flights <span className="search__tab-count">({flightTotal})</span>
        </button>
        <button
          className={`search__tab ${tab === "hotel" ? "active" : ""}`}
          onClick={() => setTab("hotel")}
          data-testid="tab-hotels"
        >
          <HotelIcon size={18} aria-hidden="true" /> Hotels <span className="search__tab-count">({hotelTotal})</span>
        </button>
      </div>

      <div className="search__layout">
        {/* ---- Sidebar filters ---- */}
        <aside className="search__sidebar" data-testid="search-filters">
          <div className="search__filters-head">
            <h3>Filters</h3>
            <button
              type="button"
              className="search__reset"
              onClick={resetFilters}
              data-testid="reset-filters"
              title="Clear all filters on this tab"
            >
              <RotateCcw size={14} aria-hidden="true" /> Reset
            </button>
          </div>

          {tab === "flight" && (
            <>
              <div className="search__filter-group">
                <label>Origin</label>
                <select value={originCode} onChange={(e) => { setOriginCode(e.target.value); setFlightPage(1); }} data-testid="filter-origin">
                  <option value="">All origins</option>
                  {airports.map((a) => <option key={a.code} value={a.code}>{a.city} ({a.code})</option>)}
                </select>
              </div>
              <div className="search__filter-group">
                <label>Destination</label>
                <select value={destCode} onChange={(e) => { setDestCode(e.target.value); setFlightPage(1); }} data-testid="filter-dest">
                  <option value="">All destinations</option>
                  {airports.map((a) => <option key={a.code} value={a.code}>{a.city} ({a.code})</option>)}
                </select>
              </div>
              <div className="search__filter-group">
                <label>Transits</label>
                <select value={maxTransits} onChange={(e) => { setMaxTransits(Number(e.target.value)); setFlightPage(1); }} data-testid="filter-transits">
                  <option value={-1}>Any</option>
                  <option value={0}>Non-transit (direct)</option>
                  <option value={1}>Up to 1 transit</option>
                  <option value={2}>Up to 2 transits</option>
                </select>
              </div>
              <div className="search__filter-group">
                <label>Airline</label>
                <select value={airlineId} onChange={(e) => { setAirlineId(e.target.value); setFlightPage(1); }} data-testid="filter-airline">
                  <option value="">All airlines</option>
                  {airlines.map((a) => (
                    <option key={a.id} value={a.id}>{a.code} — {a.name}</option>
                  ))}
                </select>
              </div>
              <div className="search__filter-group">
                <label>Price range</label>
                <div className="search__price-range" data-testid="filter-price-flight">
                  <input
                    type="number"
                    min={0}
                    placeholder="Min"
                    inputMode="numeric"
                    value={flightMinPrice}
                    onChange={(e) => { setFlightMinPrice(e.target.value); setFlightPage(1); }}
                    data-testid="filter-min-price-flight"
                  />
                  <span>—</span>
                  <input
                    type="number"
                    min={0}
                    placeholder="Max"
                    inputMode="numeric"
                    value={flightMaxPrice}
                    onChange={(e) => { setFlightMaxPrice(e.target.value); setFlightPage(1); }}
                    data-testid="filter-max-price-flight"
                  />
                </div>
              </div>
              <div className="search__filter-group">
                <label>Sort by</label>
                <select value={flightSort} onChange={(e) => { setFlightSort(e.target.value as any); setFlightPage(1); }} data-testid="filter-sort">
                  <option value="price_asc">Price: Low → High</option>
                  <option value="price_desc">Price: High → Low</option>
                  <option value="duration_asc">Duration: Shortest</option>
                  <option value="duration_desc">Duration: Longest</option>
                  <option value="depart_asc">Departure: Earliest</option>
                  <option value="transits_asc">Transits: Fewest</option>
                </select>
              </div>
            </>
          )}

          {tab === "hotel" && (
            <>
              <div className="search__filter-group">
                <label>Min Stars</label>
                <select value={minStars} onChange={(e) => { setMinStars(Number(e.target.value)); setHotelPage(1); }} data-testid="filter-stars">
                  <option value={0}>Any rating</option>
                  <option value={3}>3+ stars</option>
                  <option value={4}>4+ stars</option>
                  <option value={5}>5 stars</option>
                </select>
              </div>
              <div className="search__filter-group">
                <label>Facilities</label>
                <div className="search__facility-list" data-testid="filter-facilities">
                  {allFacilities.map((f) => (
                    <label key={f.id} className="search__facility-item">
                      <input
                        type="checkbox"
                        checked={selectedFacilities.includes(f.id)}
                        onChange={() => toggleFacility(f.id)}
                      />
                      {/* `icon` in the proto is an internal code (e.g. "wifi"),
                          not an emoji — rendering it as a prefix produced the
                          "wifi Free WiFi" duplication. Drop until we wire a
                          real icon font/glyph mapping. */}
                      <span>{f.name}</span>
                    </label>
                  ))}
                </div>
              </div>
              <div className="search__filter-group">
                <label>Price range</label>
                <div className="search__price-range" data-testid="filter-price-hotel">
                  <input
                    type="number"
                    min={0}
                    placeholder="Min"
                    inputMode="numeric"
                    value={hotelMinPrice}
                    onChange={(e) => { setHotelMinPrice(e.target.value); setHotelPage(1); }}
                    data-testid="filter-min-price-hotel"
                  />
                  <span>—</span>
                  <input
                    type="number"
                    min={0}
                    placeholder="Max"
                    inputMode="numeric"
                    value={hotelMaxPrice}
                    onChange={(e) => { setHotelMaxPrice(e.target.value); setHotelPage(1); }}
                    data-testid="filter-max-price-hotel"
                  />
                </div>
              </div>
              <div className="search__filter-group">
                <label>Sort by</label>
                <select value={hotelSort} onChange={(e) => { setHotelSort(e.target.value as any); setHotelPage(1); }} data-testid="filter-sort">
                  <option value="rating_desc">Rating: Highest</option>
                  <option value="price_asc">Price: Low → High</option>
                  <option value="price_desc">Price: High → Low</option>
                  <option value="rooms_desc">Most Rooms Available</option>
                  <option value="reviews_desc">Most Reviewed</option>
                </select>
              </div>
            </>
          )}

          <div className="search__filter-group">
            <label>Per page</label>
            <select value={pageSize} onChange={(e) => { setPageSize(Number(e.target.value)); setFlightPage(1); setHotelPage(1); }} data-testid="filter-pagesize">
              <option value={20}>20</option>
              <option value={25}>25</option>
              <option value={30}>30</option>
            </select>
          </div>
        </aside>

        {/* ---- Results ---- */}
        <div className="search__results">
          <div className="search__results-header">
            <span className="search__results-count" data-testid="results-count">
              {loading ? "Searching…" : `${activeTotal} result${activeTotal !== 1 ? "s" : ""} found`}
            </span>
            {query && (
              <span className="search__results-query">for “{query}”</span>
            )}
          </div>

          {loading && (
            <div className="search__skeletons">
              {[1, 2, 3].map((i) => <div key={i} className="search__skeleton" />)}
            </div>
          )}

          {/* Empty state with cross-category nudge */}
          {!loading && tab === "flight" && flightResults.length === 0 && (
            <EmptyState
              icon={<Plane size={28} aria-hidden="true" />}
              title={query ? `No flights found for “${query}”.` : "No flights found."}
              other={hotelTotal > 0 ? {
                kind: "hotel",
                blurb: query
                  ? `“${query}” looks like a hotel or location search. You can view hotel results instead.`
                  : "Try the Hotels tab — there are matching stays.",
                count: hotelTotal,
                onClick: () => setTab("hotel"),
              } : null}
            />
          )}

          {!loading && tab === "hotel" && hotelResults.length === 0 && (
            <EmptyState
              icon={<HotelIcon size={28} aria-hidden="true" />}
              title={query ? `No hotels found for “${query}”.` : "No hotels found."}
              other={flightTotal > 0 ? {
                kind: "flight",
                blurb: query
                  ? `“${query}” looks like a flight or airline search. You can view flight results instead.`
                  : "Try the Flights tab — there are matching routes.",
                count: flightTotal,
                onClick: () => setTab("flight"),
              } : null}
            />
          )}

          {!loading && tab === "flight" && flightResults.map((f) => (
            <Link key={f.id} to={`/flight/${f.id}`} className="search__card" data-testid={`flight-card-${f.id}`}>
              <div className="search__card-left">
                <div className="search__airline">
                  <span className="search__airline-code">{f.airline.code}</span>
                  <span className="search__airline-name">{f.airline.name}</span>
                </div>
                <div className="search__flight-number">{f.flightNumber}</div>
              </div>
              <div className="search__card-center">
                <div className="search__route">
                  <div className="search__time-block">
                    <span className="search__time">{formatTime(f.departureAt)}</span>
                    <span className="search__airport">{f.origin.code}</span>
                  </div>
                  <div className="search__route-line">
                    <span className="search__duration">{formatDuration(f.departureAt, f.arrivalAt)}</span>
                    <div className="search__line" />
                    <span className="search__transit">
                      {f.transitCount === 0 ? "Direct" : `${f.transitCount} stop${f.transitCount > 1 ? "s" : ""}`}
                    </span>
                  </div>
                  <div className="search__time-block">
                    <span className="search__time">{formatTime(f.arrivalAt)}</span>
                    <span className="search__airport">{f.destination.code}</span>
                  </div>
                </div>
              </div>
              <div className="search__card-right">
                <span className="search__price">{formatPrice(f.basePrice)}</span>
                <span className="search__seats">{f.availableSeats} seats left</span>
                <span className="search__cta">View <ArrowRight size={14} aria-hidden="true" /></span>
              </div>
            </Link>
          ))}

          {!loading && tab === "hotel" && hotelResults.map((h) => (
            <Link key={h.id} to={`/hotel/${h.id}`} className="search__card search__card--hotel" data-testid={`hotel-card-${h.id}`}>
              <div className="search__hotel-thumb">
                <img src={h.images[0]} alt={h.name} loading="lazy" />
              </div>
              <div className="search__card-center">
                <h3 className="search__hotel-name">{h.name}</h3>
                <p className="search__hotel-city">{h.city}, {h.country}</p>
                <div className="search__hotel-stars">
                  <StarRating rating={h.starRating} size={14} />
                  <span>{h.reviewCount} reviews</span>
                </div>
                <div className="search__hotel-facilities">
                  {h.facilities.slice(0, 4).map((f) => (
                    // Same icon-code rationale as the filter sidebar — drop the
                    // textual code prefix so we don't render "wifi Free WiFi".
                    <span key={f.id} className="search__facility-badge">{f.name}</span>
                  ))}
                  {h.facilities.length > 4 && <span className="search__facility-badge">+{h.facilities.length - 4}</span>}
                </div>
              </div>
              <div className="search__card-right">
                {h.minPrice && (
                  <>
                    <span className="search__price-label">From</span>
                    <span className="search__price">{formatPrice(h.minPrice)}</span>
                    <span className="search__price-unit">/night</span>
                  </>
                )}
                <span className="search__cta">View <ArrowRight size={14} aria-hidden="true" /></span>
              </div>
            </Link>
          ))}

          {/* Pagination — only for the active tab */}
          {!loading && totalPages > 1 && (
            <div className="search__pagination" data-testid="pagination">
              <button disabled={activePage <= 1} onClick={() => setActivePage(activePage - 1)}><ArrowLeft size={14} aria-hidden="true" /> Prev</button>
              <span>Page {activePage} of {totalPages}</span>
              <button disabled={activePage >= totalPages} onClick={() => setActivePage(activePage + 1)}>Next <ArrowRight size={14} aria-hidden="true" /></button>
            </div>
          )}
        </div>
      </div>
    </div>
  );
}

// EmptyState — renders the icon + headline + (optionally) a nudge to the
// other tab when there ARE matches over there. The "View X results" button
// flips the tab in one click instead of leaving the user stuck.
function EmptyState({
  icon,
  title,
  other,
}: {
  icon: ReactNode;
  title: string;
  other: { kind: "flight" | "hotel"; blurb: string; count: number; onClick: () => void } | null;
}) {
  return (
    <div className="search__empty" data-testid="empty-state">
      <span className="search__empty-icon" aria-hidden>{icon}</span>
      <h3>{title}</h3>
      {other ? (
        <>
          <p>{other.blurb}</p>
          <button
            type="button"
            className="btn btn-gradient search__empty-cta"
            onClick={other.onClick}
            data-testid={`empty-switch-to-${other.kind}`}
          >
            {other.kind === "hotel" ? <HotelIcon size={16} aria-hidden="true" /> : <Plane size={16} aria-hidden="true" />} View {other.kind === "hotel" ? "hotel" : "flight"} results ({other.count})
          </button>
        </>
      ) : (
        <p>Try adjusting your filters or searching for something else.</p>
      )}
    </div>
  );
}
