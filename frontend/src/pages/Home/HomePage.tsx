import { useEffect, useMemo, useRef, useState } from "react";
import { Link, useNavigate } from "react-router-dom";
import { StarRating } from "../../components/StarRating";
import { getPopularDestinations, listAirports } from "../../api/flights";
import { getPopularHotels } from "../../api/hotels";
import type { Airport, Hotel, PopularDestination, Promo } from "../../data/types";
import { formatPrice } from "../../utils/format";
import {
  Plane, Hotel as HotelIcon, PartyPopper, Users, MapPin, Flame, Wallet,
  ShieldCheck, Globe, Zap, Search, ArrowRight, ChevronLeft, ChevronRight,
} from "lucide-react";
import type { ReactNode } from "react";
import "./HomePage.scss";


const PROMO_ICONS: Record<string, ReactNode> = {
  "pr-1": <Plane size={30} aria-hidden="true" />,
  "pr-2": <HotelIcon size={30} aria-hidden="true" />,
  "pr-3": <PartyPopper size={30} aria-hidden="true" />,
  "pr-4": <Plane size={30} aria-hidden="true" />,
  "pr-5": <Users size={30} aria-hidden="true" />,
};


const EVERGREEN_EXPIRY = 4070908800;


const promos: Promo[] = [
  { id: "pr-1", title: "Bali Flash Sale", description: "Up to 40% off flights to Bali. Book now and save big on your tropical getaway.", gradient: "#003e84", icon: "pr-1", expiresAt: EVERGREEN_EXPIRY },
  { id: "pr-2", title: "Hotel Weekend Deal", description: "Enjoy 25% off weekend stays at 5-star hotels across Southeast Asia.", gradient: "#0057ba", icon: "pr-2", expiresAt: EVERGREEN_EXPIRY },
  { id: "pr-3", title: "New User Bonus", description: "First-time bookings get $20 off with code WELCOME20. Limited-time offer.", gradient: "#0064d2", icon: "pr-3", expiresAt: EVERGREEN_EXPIRY },
  { id: "pr-4", title: "Golden Week Special", description: "Fly to Tokyo or Osaka with special fares starting from $299 round trip.", gradient: "#00695f", icon: "pr-4", expiresAt: EVERGREEN_EXPIRY },
  { id: "pr-5", title: "Family Holiday Bundle", description: "Bundle 2 rooms + 4 flight seats and save an extra 10% at checkout.", gradient: "#1d4ed8", icon: "pr-5", expiresAt: EVERGREEN_EXPIRY },
];

export function HomePage() {
  const [destinations, setDestinations] = useState<PopularDestination[]>([]);
  const [popularHotels, setPopularHotels] = useState<Hotel[]>([]);
  const [destLoading, setDestLoading] = useState(true);
  const [hotelLoading, setHotelLoading] = useState(true);
  const [destError, setDestError] = useState<string | null>(null);
  const [hotelError, setHotelError] = useState<string | null>(null);

  const [promoIdx, setPromoIdx] = useState(0);
  
  
  const [promoPaused, setPromoPaused] = useState(false);


  const ongoingPromos = useMemo(() => {
    const nowSec = Math.floor(Date.now() / 1000);
    return promos.filter((p) => !p.expiresAt || p.expiresAt > nowSec);
  }, []);

  useEffect(() => {
    let alive = true;
    getPopularDestinations(5)
      .then((d) => { if (alive) { setDestinations(d); setDestLoading(false); } })
      .catch((err) => { if (alive) { setDestError((err as Error).message); setDestLoading(false); } });
    getPopularHotels(5)
      .then((h) => { if (alive) { setPopularHotels(h); setHotelLoading(false); } })
      .catch((err) => { if (alive) { setHotelError((err as Error).message); setHotelLoading(false); } });
    return () => { alive = false; };
  }, []);


  useEffect(() => {
    if (promoPaused || ongoingPromos.length <= 1) return;
    const id = setInterval(
      () => setPromoIdx((i) => (i + 1) % ongoingPromos.length),
      5000,
    );
    return () => clearInterval(id);
  }, [promoPaused, ongoingPromos.length]);


  useEffect(() => {
    if (promoIdx >= ongoingPromos.length) {
      setPromoIdx(0);
    }
  }, [ongoingPromos.length, promoIdx]);


  const pauseTimerRef = useRef<number | null>(null);
  const nudgePause = (paused: boolean) => {
    setPromoPaused(paused);
    if (pauseTimerRef.current) window.clearTimeout(pauseTimerRef.current);
    if (paused) {
      pauseTimerRef.current = window.setTimeout(() => setPromoPaused(false), 8000);
    }
  };
  useEffect(() => () => {
    if (pauseTimerRef.current) window.clearTimeout(pauseTimerRef.current);
  }, []);

  const promoPrev = () => {
    if (ongoingPromos.length === 0) return;
    setPromoIdx((i) => (i - 1 + ongoingPromos.length) % ongoingPromos.length);
    nudgePause(true);
  };
  const promoNext = () => {
    if (ongoingPromos.length === 0) return;
    setPromoIdx((i) => (i + 1) % ongoingPromos.length);
    nudgePause(true);
  };

  return (
    <div className="home" data-testid="home-page">

      <section className="home__hero">
        <div className="home__hero-content">
          <h1>Find your next stay<br /><span>or your next flight</span></h1>
          <p>Book hotels and flights across Southeast Asia and beyond — all in one place.</p>
          <BookingWidget />
          <div className="home__hero-tags">
            <Link to="/search?type=flight&q=Bali" className="home__tag"><MapPin size={14} aria-hidden="true" /> Bali</Link>
            <Link to="/search?type=flight&q=Singapore" className="home__tag"><MapPin size={14} aria-hidden="true" /> Singapore</Link>
            <Link to="/search?type=flight&q=Tokyo" className="home__tag"><MapPin size={14} aria-hidden="true" /> Tokyo</Link>
            <Link to="/search?type=hotel&q=Bangkok" className="home__tag"><MapPin size={14} aria-hidden="true" /> Bangkok</Link>
          </div>
        </div>
      </section>


      <section className="home__section" data-testid="promo-slider" aria-label="Ongoing promotions">
        <h2><Flame size={22} aria-hidden="true" /> Hot Deals</h2>
        {ongoingPromos.length === 0 ? (
          
          
          <div className="home__promo-empty" data-testid="promo-empty">
            No ongoing promotions right now. Check back soon.
          </div>
        ) : (
          <div
            className="home__promos"
            onMouseEnter={() => setPromoPaused(true)}
            onMouseLeave={() => setPromoPaused(false)}
          >
            <div
              className="home__promo-track"
              style={{ transform: `translateX(-${promoIdx * 100}%)` }}
              aria-live="polite"
            >
              {ongoingPromos.map((p) => (
                <div
                  key={p.id}
                  className="home__promo-slide"
                  style={{ background: `linear-gradient(135deg, ${p.gradient} 0%, color-mix(in srgb, ${p.gradient} 62%, #000) 100%)` }}
                  data-testid={`promo-slide-${p.id}`}
                >
                  <span className="home__promo-icon" aria-hidden="true">{PROMO_ICONS[p.icon] ?? <Flame size={30} aria-hidden="true" />}</span>
                  <div>
                    <h3>{p.title}</h3>
                    <p>{p.description}</p>
                  </div>
                </div>
              ))}
            </div>
            <button
              type="button"
              className="home__promo-nav home__promo-nav--prev"
              onClick={promoPrev}
              aria-label="Previous promotion"
              disabled={ongoingPromos.length < 2}
              data-testid="promo-prev"
            >
              <ChevronLeft size={20} aria-hidden="true" />
            </button>
            <button
              type="button"
              className="home__promo-nav home__promo-nav--next"
              onClick={promoNext}
              aria-label="Next promotion"
              disabled={ongoingPromos.length < 2}
              data-testid="promo-next"
            >
              <ChevronRight size={20} aria-hidden="true" />
            </button>
            <div className="home__promo-dots" role="tablist" aria-label="Promo selector">
              {ongoingPromos.map((_, i) => (
                <button
                  key={i}
                  className={`home__promo-dot ${i === promoIdx ? "active" : ""}`}
                  onClick={() => { setPromoIdx(i); nudgePause(true); }}
                  role="tab"
                  aria-selected={i === promoIdx}
                  aria-label={`Go to promo ${i + 1}`}
                />
              ))}
            </div>
          </div>
        )}
      </section>

      
      <section className="home__section home__why" data-testid="why-section">
        <h2>Why Travel with TraveloHI</h2>
        <div className="home__why-grid">
          {[
            { icon: <Wallet size={26} aria-hidden="true" />, title: "Best Price Guarantee", desc: "We match any lower price you find on the same flight or hotel." },
            { icon: <ShieldCheck size={26} aria-hidden="true" />, title: "Secure Booking", desc: "Your data is encrypted and your payments are protected end-to-end." },
            { icon: <Globe size={26} aria-hidden="true" />, title: "500+ Destinations", desc: "Fly to destinations across Asia-Pacific with 6 partner airlines." },
            { icon: <Zap size={26} aria-hidden="true" />, title: "Instant Confirmation", desc: "Get instant booking confirmation and e-tickets delivered to your email." },
          ].map((v) => (
            <div key={v.title} className="home__why-card">
              <span className="home__why-icon">{v.icon}</span>
              <h3>{v.title}</h3>
              <p>{v.desc}</p>
            </div>
          ))}
        </div>
      </section>

      
      <section className="home__section" data-testid="popular-destinations">
        <div className="home__section-header">
          <h2><Plane size={22} aria-hidden="true" /> Popular Destinations</h2>
          <Link to="/search?type=flight" className="home__see-all">See all <ArrowRight size={14} aria-hidden="true" /></Link>
        </div>
        {destLoading ? (
          <div className="home__scroll-row" aria-busy="true" data-testid="dest-loading">
            {[0, 1, 2, 3, 4].map((i) => (
              <div key={i} className="home__dest-card home__dest-card--skeleton" aria-hidden />
            ))}
          </div>
        ) : destError ? (
          <div className="home__row-error" role="alert" data-testid="dest-error">
            Couldn't load destinations. Try refreshing.
          </div>
        ) : destinations.length === 0 ? (
          <div className="home__row-empty" data-testid="dest-empty">
            No destinations to show yet — check back as bookings roll in.
          </div>
        ) : (
          <div className="home__scroll-row">
            {destinations.map((d) => (
              <Link
                key={d.airport.code}
                to={`/search?type=flight&dest=${d.airport.code}`}
                className="home__dest-card"
                data-testid={`dest-card-${d.airport.code}`}
              >
                <div className="home__dest-rank">#{d.rank}</div>
                <div className="home__dest-info">
                  <h3>{d.airport.city}</h3>
                  <p>{d.airport.country}</p>
                  <span className="home__dest-code">{d.airport.code}</span>
                </div>
              </Link>
            ))}
          </div>
        )}
      </section>

      
      <section className="home__section" data-testid="popular-hotels">
        <div className="home__section-header">
          <h2><HotelIcon size={22} aria-hidden="true" /> Popular Hotels</h2>
          <Link to="/search?type=hotel" className="home__see-all">See all <ArrowRight size={14} aria-hidden="true" /></Link>
        </div>
        {hotelLoading ? (
          <div className="home__scroll-row" aria-busy="true" data-testid="hotel-loading">
            {[0, 1, 2, 3, 4].map((i) => (
              <div key={i} className="home__hotel-card home__hotel-card--skeleton" aria-hidden />
            ))}
          </div>
        ) : hotelError ? (
          <div className="home__row-error" role="alert" data-testid="hotel-error">
            Couldn't load hotels. Try refreshing.
          </div>
        ) : popularHotels.length === 0 ? (
          <div className="home__row-empty" data-testid="hotel-empty">
            No hotels to show yet — bookings will surface here soon.
          </div>
        ) : (
          <div className="home__scroll-row">
            {popularHotels.map((h) => (
              <Link key={h.id} to={`/hotel/${h.id}`} className="home__hotel-card" data-testid={`hotel-card-${h.id}`}>
                <div className="home__hotel-img">
                  <img src={h.images[0]} alt={h.name} loading="lazy" />
                </div>
                <div className="home__hotel-body">
                  <h3>{h.name}</h3>
                  <p className="home__hotel-loc">{h.city}, {h.country}</p>
                  <div className="home__hotel-meta">
                    <StarRating rating={h.starRating} size={14} />
                    <span className="home__hotel-reviews">{h.reviewCount} reviews</span>
                  </div>
                  {h.minPrice && (
                    <div className="home__hotel-price">
                      From <strong>{formatPrice(h.minPrice)}</strong>/night
                    </div>
                  )}
                </div>
              </Link>
            ))}
          </div>
        )}
      </section>
    </div>
  );
}


type WidgetTab = "hotel" | "flight";


function today(offsetDays = 0): string {
  const d = new Date();
  d.setDate(d.getDate() + offsetDays);
  return d.toISOString().slice(0, 10);
}

function BookingWidget() {
  const [tab, setTab] = useState<WidgetTab>("hotel");

  return (
    <div className="booking-widget" data-testid="booking-widget">
      <div className="booking-widget__tabs" role="tablist" aria-label="Search category">
        <button
          type="button"
          role="tab"
          aria-selected={tab === "hotel"}
          className={`booking-widget__tab ${tab === "hotel" ? "active" : ""}`}
          onClick={() => setTab("hotel")}
          data-testid="widget-tab-hotel"
        >
          <HotelIcon size={16} aria-hidden="true" /> Hotels
        </button>
        <button
          type="button"
          role="tab"
          aria-selected={tab === "flight"}
          className={`booking-widget__tab ${tab === "flight" ? "active" : ""}`}
          onClick={() => setTab("flight")}
          data-testid="widget-tab-flight"
        >
          <Plane size={16} aria-hidden="true" /> Flights
        </button>
      </div>

      {tab === "hotel" ? <HotelForm /> : <FlightForm />}
    </div>
  );
}

function HotelForm() {
  const navigate = useNavigate();
  const [destination, setDestination] = useState("");
  const [checkIn, setCheckIn] = useState(today(1));
  const [checkOut, setCheckOut] = useState(today(2));
  const [guests, setGuests] = useState(2);
  const [rooms, setRooms] = useState(1);

  const onSubmit = (e: React.FormEvent) => {
    e.preventDefault();


    const params = new URLSearchParams({
      type: "hotel",
      category: "hotel",
    });
    if (destination.trim()) params.set("q", destination.trim());
    if (checkIn) params.set("checkIn", checkIn);
    if (checkOut) params.set("checkOut", checkOut);
    params.set("guests", String(guests));
    params.set("rooms", String(rooms));
    navigate(`/search?${params.toString()}`);
  };

  return (
    <form className="booking-widget__form" onSubmit={onSubmit} data-testid="widget-form-hotel">
      <div className="booking-widget__field booking-widget__field--grow">
        <label htmlFor="bw-dest">Destination / hotel name</label>
        <input
          id="bw-dest"
          type="text"
          placeholder="e.g. Bali, Gading Serpong, Atria…"
          value={destination}
          onChange={(e) => setDestination(e.target.value)}
          data-testid="widget-hotel-dest"
        />
      </div>
      <div className="booking-widget__field">
        <label htmlFor="bw-checkin">Check-in</label>
        <input
          id="bw-checkin"
          type="date"
          value={checkIn}
          onChange={(e) => setCheckIn(e.target.value)}
          data-testid="widget-hotel-checkin"
        />
      </div>
      <div className="booking-widget__field">
        <label htmlFor="bw-checkout">Check-out</label>
        <input
          id="bw-checkout"
          type="date"
          value={checkOut}
          onChange={(e) => setCheckOut(e.target.value)}
          min={checkIn}
          data-testid="widget-hotel-checkout"
        />
      </div>
      <div className="booking-widget__field booking-widget__field--narrow">
        <label htmlFor="bw-guests">Guests</label>
        <select
          id="bw-guests"
          value={guests}
          onChange={(e) => setGuests(Number(e.target.value))}
          data-testid="widget-hotel-guests"
        >
          {[1, 2, 3, 4, 5, 6, 7, 8].map((n) => (
            <option key={n} value={n}>{n} guest{n > 1 ? "s" : ""}</option>
          ))}
        </select>
      </div>
      <div className="booking-widget__field booking-widget__field--narrow">
        <label htmlFor="bw-rooms">Rooms</label>
        <select
          id="bw-rooms"
          value={rooms}
          onChange={(e) => setRooms(Number(e.target.value))}
          data-testid="widget-hotel-rooms"
        >
          {[1, 2, 3, 4].map((n) => (
            <option key={n} value={n}>{n} room{n > 1 ? "s" : ""}</option>
          ))}
        </select>
      </div>
      <button type="submit" className="btn btn-gradient booking-widget__submit" data-testid="widget-hotel-submit">
        <Search size={18} aria-hidden="true" /> Search hotels
      </button>
    </form>
  );
}

type TripType = "oneway" | "roundtrip";

function FlightForm() {
  const navigate = useNavigate();
  const [tripType, setTripType] = useState<TripType>("roundtrip");
  const [origin, setOrigin] = useState("");
  const [destination, setDestination] = useState("");
  const [departureDate, setDepartureDate] = useState(today(1));
  const [returnDate, setReturnDate] = useState(today(8));
  const [passengers, setPassengers] = useState(1);
  const [cabinClass, setCabinClass] = useState<"ECONOMY" | "BUSINESS" | "FIRST">("ECONOMY");
  const [airports, setAirports] = useState<Airport[]>([]);

  
  useEffect(() => {
    listAirports().then(setAirports).catch(() => setAirports([]));
  }, []);

  const onSubmit = (e: React.FormEvent) => {
    e.preventDefault();


    const resolveCode = (s: string): string => {
      const trimmed = s.trim();
      if (!trimmed) return "";
      const hit = airports.find(
        (a) =>
          a.code.toLowerCase() === trimmed.toLowerCase() ||
          a.city.toLowerCase() === trimmed.toLowerCase() ||
          a.name.toLowerCase() === trimmed.toLowerCase(),
      );
      return hit ? hit.code : trimmed;
    };

    const params = new URLSearchParams({
      type: "flight",
      category: "flight",
    });
    const o = resolveCode(origin);
    const d = resolveCode(destination);
    if (o) params.set("origin", o);
    if (d) params.set("dest", d);
    
    
    if (destination.trim()) params.set("q", destination.trim());
    params.set("trip", tripType);
    if (departureDate) params.set("depart", departureDate);
    if (tripType === "roundtrip" && returnDate) params.set("return", returnDate);
    params.set("passengers", String(passengers));
    params.set("class", cabinClass);
    navigate(`/search?${params.toString()}`);
  };

  return (
    <form className="booking-widget__form" onSubmit={onSubmit} data-testid="widget-form-flight">
      <div className="booking-widget__trip-row">
        <label className={`booking-widget__radio ${tripType === "roundtrip" ? "active" : ""}`}>
          <input
            type="radio"
            name="trip"
            checked={tripType === "roundtrip"}
            onChange={() => setTripType("roundtrip")}
          />
          Round-trip
        </label>
        <label className={`booking-widget__radio ${tripType === "oneway" ? "active" : ""}`}>
          <input
            type="radio"
            name="trip"
            checked={tripType === "oneway"}
            onChange={() => setTripType("oneway")}
          />
          One-way
        </label>
      </div>
      <div className="booking-widget__field">
        <label htmlFor="bw-from">From</label>
        <input
          id="bw-from"
          list="bw-airport-list"
          type="text"
          placeholder="City or airport code"
          value={origin}
          onChange={(e) => setOrigin(e.target.value)}
          data-testid="widget-flight-from"
        />
      </div>
      <div className="booking-widget__field">
        <label htmlFor="bw-to">To</label>
        <input
          id="bw-to"
          list="bw-airport-list"
          type="text"
          placeholder="City or airport code"
          value={destination}
          onChange={(e) => setDestination(e.target.value)}
          data-testid="widget-flight-to"
        />
      </div>
      <datalist id="bw-airport-list">
        {airports.map((a) => (
          <option key={a.code} value={a.code}>{`${a.city} (${a.code})`}</option>
        ))}
      </datalist>
      <div className="booking-widget__field">
        <label htmlFor="bw-depart">Departure</label>
        <input
          id="bw-depart"
          type="date"
          value={departureDate}
          onChange={(e) => setDepartureDate(e.target.value)}
          data-testid="widget-flight-depart"
        />
      </div>
      {tripType === "roundtrip" && (
        <div className="booking-widget__field">
          <label htmlFor="bw-return">Return</label>
          <input
            id="bw-return"
            type="date"
            value={returnDate}
            min={departureDate}
            onChange={(e) => setReturnDate(e.target.value)}
            data-testid="widget-flight-return"
          />
        </div>
      )}
      <div className="booking-widget__field booking-widget__field--narrow">
        <label htmlFor="bw-pax">Passengers</label>
        <select
          id="bw-pax"
          value={passengers}
          onChange={(e) => setPassengers(Number(e.target.value))}
          data-testid="widget-flight-passengers"
        >
          {[1, 2, 3, 4, 5, 6].map((n) => (
            <option key={n} value={n}>{n} passenger{n > 1 ? "s" : ""}</option>
          ))}
        </select>
      </div>
      <div className="booking-widget__field booking-widget__field--narrow">
        <label htmlFor="bw-class">Class</label>
        <select
          id="bw-class"
          value={cabinClass}
          onChange={(e) => setCabinClass(e.target.value as "ECONOMY" | "BUSINESS" | "FIRST")}
          data-testid="widget-flight-class"
        >
          <option value="ECONOMY">Economy</option>
          <option value="BUSINESS">Business</option>
          <option value="FIRST">First</option>
        </select>
      </div>
      <button type="submit" className="btn btn-gradient booking-widget__submit" data-testid="widget-flight-submit">
        <Search size={18} aria-hidden="true" /> Search flights
      </button>
    </form>
  );
}
