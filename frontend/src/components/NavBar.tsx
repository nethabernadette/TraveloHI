import { useCallback, useEffect, useRef, useState } from "react";
import { Link, useNavigate } from "react-router-dom";
import { useAuth } from "../contexts/AuthContext";
import { useCurrency } from "../contexts/CurrencyContext";
import { useTheme } from "../contexts/ThemeContext";
import { getWalletBalance } from "../api/wallet";
import { listPaymentMethods } from "../api/users";
import { listAirports } from "../api/flights";
import { searchHotels } from "../api/hotels";
import { getCart, getOngoingTickets } from "../api/booking";
import type { PaymentMethodInfo, Airport } from "../data/types";
import { getRecent, recordRecent, type RecentSearch, type SearchKind } from "../utils/recentSearches";
import {
  Search, Plane, Hotel, ShoppingCart, Ticket, CreditCard, Moon, Sun,
  Menu as MenuIcon, Globe, LogOut, Shield, MessageCircle, Gamepad2,
  ChevronDown, History, User, Clock, ArrowRight,
} from "lucide-react";
import "./NavBar.scss";

// Suggestion category the user has toggled at the top of the popover. "all"
// shows both flight + hotel groups; the others narrow.
type SearchCategory = "all" | "flight" | "hotel";

// Lightweight suggestion shape used inside the popover. Flight suggestions
// come from the airports catalog; hotel suggestions come from a debounced
// hotel search. Both flow through the same handleSuggestionClick path.
interface Suggestion {
  query: string;       // what gets pushed into ?q=
  label: string;       // displayed text (may differ from query)
  sub?: string;        // secondary label (city, country, etc.)
  kind: SearchKind;    // "flight" | "hotel"
}

export function NavBar() {
  const { state, logout } = useAuth();
  const { theme, toggle } = useTheme();
  const { currency, setCurrency, format } = useCurrency();
  const navigate = useNavigate();
  const [query, setQuery] = useState("");
  const [menuOpen, setMenuOpen] = useState(false);

  // ---- Wallet balance (authed only — RPC requires bearer) ----
  const [walletBalance, setWalletBalance] = useState<number | null>(null);
  useEffect(() => {
    if (state.status !== "authed") { setWalletBalance(null); return; }
    getWalletBalance().then((w) => setWalletBalance(w.balance)).catch(() => setWalletBalance(null));
  }, [state.status]);

  // ---- Registered payment methods for the Payment dropdown ----
  const [paymentMethods, setPaymentMethods] = useState<PaymentMethodInfo[]>([]);
  useEffect(() => {
    if (state.status !== "authed") { setPaymentMethods([]); return; }
    listPaymentMethods().then(setPaymentMethods).catch(() => setPaymentMethods([]));
  }, [state.status]);

  // ---- Cart item count for the cart badge ----
  // Reflects how many items are currently in the cart. The badge is hidden
  // entirely when the cart is empty (cartCount === 0). The count refreshes
  // whenever the user lands on a new route — covers add-to-cart and checkout
  // bumping the number without a full reload.
  const [cartCount, setCartCount] = useState(0);
  useEffect(() => {
    if (state.status !== "authed") { setCartCount(0); return; }
    getCart()
      .then((cart) => setCartCount(cart.items.length))
      .catch(() => setCartCount(0));
  }, [state.status, navigate]);

  // ---- Ongoing-reservation count for the My Tickets badge ----
  // Distinct from the cart count: this is the number of PAID + ONGOING flight
  // tickets and hotel bookings (getOngoingTickets returns status==CONFIRMED).
  // PDF: "Must display number of ongoing ticket or hotel reservation."
  const [ongoingCount, setOngoingCount] = useState(0);
  useEffect(() => {
    if (state.status !== "authed") { setOngoingCount(0); return; }
    getOngoingTickets()
      .then((orders) => setOngoingCount(orders.length))
      .catch(() => setOngoingCount(0));
  }, [state.status, navigate]);

  // ---- Search popover ----
  const [showPopover, setShowPopover] = useState(false);
  const [category, setCategory] = useState<SearchCategory>("all");
  const [recent, setRecent] = useState<RecentSearch[]>([]);
  const [airports, setAirports] = useState<Airport[]>([]);
  const [hotelHits, setHotelHits] = useState<Suggestion[]>([]);
  const [loadingHotels, setLoadingHotels] = useState(false);
  const popoverRef = useRef<HTMLDivElement>(null);
  const searchRef = useRef<HTMLFormElement>(null);
  const hotelDebounceRef = useRef<number | null>(null);

  // Airports are tiny + memcached server-side, so a single per-mount fetch is
  // enough. We use them as flight-side suggestions: "Bali" → DPS, "DPS" → DPS.
  useEffect(() => {
    listAirports().then(setAirports).catch(() => setAirports([]));
  }, []);

  const refreshRecent = useCallback(() => {
    setRecent(getRecent());
  }, []);

  const handleSearchFocus = () => {
    refreshRecent();
    setShowPopover(true);
  };

  // Build flight suggestions from the airports catalog. With empty query we
  // show a few popular default destinations; with a typed query we substring
  // match across code / city / name. Capped at 5 so the popover stays scannable.
  const flightSuggestions: Suggestion[] = (() => {
    if (category === "hotel") return [];
    const q = query.trim().toLowerCase();
    const filtered = q
      ? airports.filter(
          (a) =>
            a.code.toLowerCase().includes(q) ||
            a.city.toLowerCase().includes(q) ||
            a.name.toLowerCase().includes(q),
        )
      : airports.slice(0, 5);
    return filtered.slice(0, 5).map<Suggestion>((a) => ({
      query: a.city || a.code,
      label: `Flights to ${a.city || a.code}`,
      sub: `${a.code} · ${a.country}`,
      kind: "flight",
    }));
  })();

  // Hotel suggestions: debounced live search against hotel-service.
  // Empty query → no fetch (keeps the popover instant on focus).
  useEffect(() => {
    if (category === "flight") {
      setHotelHits([]);
      return;
    }
    const q = query.trim();
    if (!q) {
      setHotelHits([]);
      return;
    }
    if (hotelDebounceRef.current) window.clearTimeout(hotelDebounceRef.current);
    hotelDebounceRef.current = window.setTimeout(() => {
      setLoadingHotels(true);
      searchHotels({ city: q, page: 1, pageSize: 5 })
        .then((res) =>
          setHotelHits(
            res.hotels.slice(0, 5).map<Suggestion>((h) => ({
              query: h.name,
              label: h.name,
              sub: `${h.city}, ${h.country}`,
              kind: "hotel",
            })),
          ),
        )
        .catch(() => setHotelHits([]))
        .finally(() => setLoadingHotels(false));
    }, 250);
    return () => {
      if (hotelDebounceRef.current) window.clearTimeout(hotelDebounceRef.current);
    };
  }, [query, category]);

  // ---- Profile menu (avatar dropdown for authed users) ----
  const [userMenuOpen, setUserMenuOpen] = useState(false);
  const userMenuRef = useRef<HTMLDivElement>(null);

  // ---- Payment menu ----
  const [payMenuOpen, setPayMenuOpen] = useState(false);
  const payMenuRef = useRef<HTMLDivElement>(null);

  // ---- Currency menu ----
  const [curMenuOpen, setCurMenuOpen] = useState(false);
  const curMenuRef = useRef<HTMLDivElement>(null);

  // Single click-outside handler for every popover/dropdown so they close
  // when the user clicks anywhere else (including each other).
  useEffect(() => {
    const onClick = (e: MouseEvent) => {
      const target = e.target as Node;
      if (searchRef.current && !searchRef.current.contains(target) &&
          popoverRef.current && !popoverRef.current.contains(target)) {
        setShowPopover(false);
      }
      if (userMenuRef.current && !userMenuRef.current.contains(target)) {
        setUserMenuOpen(false);
      }
      if (payMenuRef.current && !payMenuRef.current.contains(target)) {
        setPayMenuOpen(false);
      }
      if (curMenuRef.current && !curMenuRef.current.contains(target)) {
        setCurMenuOpen(false);
      }
    };
    document.addEventListener("mousedown", onClick);
    return () => document.removeEventListener("mousedown", onClick);
  }, []);

  // Centralized navigation: every suggestion/recent click + the bare form
  // submit funnel through here, so the recent-3 + URL params stay consistent.
  const goToSearch = (q: string, kind: SearchKind) => {
    recordRecent(q, kind);
    const cat = category === "all" ? "" : `&category=${category}`;
    navigate(`/search?q=${encodeURIComponent(q)}${cat}`);
    setQuery("");
    setShowPopover(false);
  };

  const handleSuggestionClick = (suggestion: Suggestion) => {
    goToSearch(suggestion.query, suggestion.kind);
  };
  const handleRecentClick = (r: RecentSearch) => {
    goToSearch(r.query, r.kind);
  };

  const onSearch = (e: React.FormEvent) => {
    e.preventDefault();
    const q = query.trim();
    if (q) {
      goToSearch(q, category === "all" ? "mixed" : category);
      setMenuOpen(false);
    }
  };

  const initial = state.user?.email?.[0]?.toUpperCase() ?? "U";
  const isAdmin = state.user?.role === "admin";

  return (
    <nav className="navbar" data-testid="navbar">
      <div className="navbar__inner">
        {/* Logo */}
        <Link to="/" className="navbar__logo" data-testid="navbar-logo">
          <img 
            src="/images/appLogo/WhiteTraveloHI.png" 
            alt="TraveloHI Logo" 
            className="navbar__logo-img"
          />
        </Link>

        {/* Search with popover */}
        <div className="navbar__search-wrapper">
          <form className="navbar__search" onSubmit={onSearch} data-testid="navbar-search" ref={searchRef}>
            <Search className="navbar__search-icon" size={18} aria-hidden="true" />
            <input
              type="text"
              placeholder="Search flights, hotels…"
              value={query}
              onChange={(e) => setQuery(e.target.value)}
              onFocus={handleSearchFocus}
              data-testid="navbar-search-input"
            />
          </form>

          {showPopover && (
            <div className="navbar__popover" ref={popoverRef} data-testid="search-popover">
              {/* Category toggle — narrows both the result page and the
                  popover suggestions below. */}
              <div className="navbar__popover-toggle" role="tablist">
                {(["all", "flight", "hotel"] as const).map((c) => (
                  <button
                    key={c}
                    role="tab"
                    aria-selected={category === c}
                    className={`navbar__popover-toggle-btn ${category === c ? "active" : ""}`}
                    onClick={() => setCategory(c)}
                    data-testid={`search-cat-${c}`}
                  >
                    {c === "all" ? (
                      "All"
                    ) : c === "flight" ? (
                      <><Plane size={14} aria-hidden="true" /> Flights</>
                    ) : (
                      <><Hotel size={14} aria-hidden="true" /> Hotels</>
                    )}
                  </button>
                ))}
              </div>

              {/* Recent searches — always show, capped at 3 by storage. Hide
                  while the user is mid-typing so the live suggestions get
                  the visual weight. */}
              {!query.trim() && recent.length > 0 && (
                <div className="navbar__popover-section">
                  <h4><Clock size={14} aria-hidden="true" /> Recent</h4>
                  {recent.map((r) => (
                    <button
                      key={r.query}
                      className="navbar__popover-item"
                      onClick={() => handleRecentClick(r)}
                      data-testid={`recent-${r.query}`}
                    >
                      <span className="navbar__popover-icon">
                        {r.kind === "flight" ? <Plane size={15} /> : r.kind === "hotel" ? <Hotel size={15} /> : <Search size={15} />}
                      </span>
                      <span>{r.query}</span>
                    </button>
                  ))}
                </div>
              )}

              {/* Flights group — hidden when category=hotel */}
              {category !== "hotel" && (
                <div className="navbar__popover-section" data-testid="suggest-flights">
                  <h4><Plane size={14} aria-hidden="true" /> Flights</h4>
                  {flightSuggestions.length > 0 ? (
                    flightSuggestions.map((s) => (
                      <button
                        key={`f-${s.query}`}
                        className="navbar__popover-item"
                        onClick={() => handleSuggestionClick(s)}
                        data-testid={`suggest-flight-${s.query}`}
                      >
                        <span className="navbar__popover-icon"><Plane size={15} /></span>
                        <span>{s.label}</span>
                        {s.sub && <span className="navbar__popover-count">{s.sub}</span>}
                      </button>
                    ))
                  ) : (
                    <div className="navbar__popover-empty">No flight matches.</div>
                  )}
                </div>
              )}

              {/* Hotels & Places group — hidden when category=flight */}
              {category !== "flight" && (
                <div className="navbar__popover-section" data-testid="suggest-hotels">
                  <h4><Hotel size={14} aria-hidden="true" /> Hotels &amp; Places</h4>
                  {loadingHotels ? (
                    <div className="navbar__popover-empty">Searching hotels…</div>
                  ) : hotelHits.length > 0 ? (
                    hotelHits.map((s) => (
                      <button
                        key={`h-${s.query}`}
                        className="navbar__popover-item"
                        onClick={() => handleSuggestionClick(s)}
                        data-testid={`suggest-hotel-${s.query}`}
                      >
                        <span className="navbar__popover-icon"><Hotel size={15} /></span>
                        <span>{s.label}</span>
                        {s.sub && <span className="navbar__popover-count">{s.sub}</span>}
                      </button>
                    ))
                  ) : (
                    <div className="navbar__popover-empty">
                      {query.trim() ? "No hotel matches." : "Type to search hotels."}
                    </div>
                  )}
                </div>
              )}
            </div>
          )}
        </div>

        {/* Desktop actions. Each item is flex-shrink:0 (see SCSS) so the search
            bar is the only element that flexes — nav items never get squeezed
            awkwardly. Labels show on desktop, collapse to icon-only when narrow. */}
        <div className="navbar__actions">
          <Link to="/search?type=flight" className="navbar__link navbar__link--nav" data-testid="nav-flights">
            <Plane size={18} aria-hidden="true" />
            <span className="navbar__link-label">Flights</span>
          </Link>
          <Link to="/search?type=hotel" className="navbar__link navbar__link--nav" data-testid="nav-hotels">
            <Hotel size={18} aria-hidden="true" />
            <span className="navbar__link-label">Hotels</span>
          </Link>

          {/* My Order (cart) — customers only (admins have no cart). */}
          {state.status === "authed" && !isAdmin && (
            <Link to="/cart" className="navbar__icon-btn navbar__icon-btn--badged" data-testid="nav-cart" aria-label="My Order (cart)" title="My Order">
              <ShoppingCart size={20} aria-hidden="true" />
              {cartCount > 0 && (
                <span className="navbar__count-badge" data-testid="cart-count" aria-label={`${cartCount} item${cartCount === 1 ? "" : "s"} in cart`}>
                  {cartCount > 99 ? "99+" : cartCount}
                </span>
              )}
            </Link>
          )}

          {/* My Tickets — customers only. Badge = ongoing paid reservations. */}
          {state.status === "authed" && !isAdmin && (
            <Link to="/my-tickets" className="navbar__icon-btn navbar__icon-btn--badged" data-testid="nav-tickets" aria-label="My Tickets" title="My Tickets">
              <Ticket size={20} aria-hidden="true" />
              {ongoingCount > 0 && (
                <span className="navbar__count-badge navbar__count-badge--ongoing" data-testid="ongoing-count" aria-label={`${ongoingCount} ongoing reservation${ongoingCount === 1 ? "" : "s"}`}>
                  {ongoingCount > 99 ? "99+" : ongoingCount}
                </span>
              )}
            </Link>
          )}

          {/* Language indicator — static (PDF: "display current language"). */}
          <span className="navbar__chip navbar__chip--static" data-testid="navbar-language" aria-label="Current language: English" title="Language: English">
            <Globe size={16} aria-hidden="true" />
            <span className="navbar__chip-label">EN</span>
          </span>

          {/* Currency selector — compact icon + code, always visible */}
          <div className="navbar__menu-wrap" ref={curMenuRef}>
            <button
              className="navbar__chip"
              onClick={() => setCurMenuOpen((v) => !v)}
              aria-haspopup="menu"
              aria-expanded={curMenuOpen}
              data-testid="navbar-currency-toggle"
              title="Change currency"
            >
              <span className="navbar__chip-label">{currency === "USD" ? "$ USD" : "Rp IDR"}</span>
              <ChevronDown size={14} aria-hidden="true" />
            </button>
            {curMenuOpen && (
              <div className="navbar__dropdown" role="menu" data-testid="navbar-currency-menu">
                <button
                  className={`navbar__dropdown-item ${currency === "USD" ? "active" : ""}`}
                  onClick={() => { setCurrency("USD"); setCurMenuOpen(false); }}
                  data-testid="currency-usd"
                >
                  $ USD — US Dollar
                </button>
                <button
                  className={`navbar__dropdown-item ${currency === "IDR" ? "active" : ""}`}
                  onClick={() => { setCurrency("IDR"); setCurMenuOpen(false); }}
                  data-testid="currency-idr"
                >
                  Rp IDR — Indonesian Rupiah
                </button>
              </div>
            )}
          </div>

          {/* Payment methods — customers only (admins have no wallet/cards). */}
          {state.status === "authed" && !isAdmin && (
            <div className="navbar__menu-wrap" ref={payMenuRef}>
              <button
                className="navbar__icon-btn"
                onClick={() => setPayMenuOpen((v) => !v)}
                aria-haspopup="menu"
                aria-expanded={payMenuOpen}
                data-testid="navbar-payment-toggle"
                aria-label="Payment methods"
                title="Payment methods"
              >
                <CreditCard size={20} aria-hidden="true" />
              </button>
              {payMenuOpen && (
                <div className="navbar__dropdown navbar__dropdown--wide" role="menu" data-testid="navbar-payment-menu">
                  <div className="navbar__dropdown-section">
                    <span className="navbar__dropdown-label">HI-Wallet</span>
                    <strong>{walletBalance !== null ? format(walletBalance) : "—"}</strong>
                  </div>
                  <div className="navbar__dropdown-divider" />
                  <div className="navbar__dropdown-section">
                    <span className="navbar__dropdown-label">Cards on file</span>
                    {paymentMethods.length === 0 ? (
                      <span className="navbar__dropdown-empty">No cards yet</span>
                    ) : (
                      paymentMethods.map((pm) => (
                        <span key={pm.id} className="navbar__dropdown-card">
                          {pm.brand} •••• {pm.last4}
                        </span>
                      ))
                    )}
                  </div>
                  <Link
                    to="/profile"
                    className="navbar__dropdown-item navbar__dropdown-item--cta"
                    onClick={() => setPayMenuOpen(false)}
                    data-testid="navbar-payment-manage"
                  >
                    Manage cards <ArrowRight size={14} aria-hidden="true" />
                  </Link>
                </div>
              )}
            </div>
          )}

          {/* Theme toggle */}
          <button className="navbar__icon-btn" onClick={toggle} aria-label="Toggle theme" title="Toggle theme" data-testid="navbar-theme">
            {theme === "light" ? <Moon size={20} aria-hidden="true" /> : <Sun size={20} aria-hidden="true" />}
          </button>

          {/* User chip → dropdown menu, or Sign in for guests */}
          {state.status === "authed" ? (
            <div className="navbar__menu-wrap" ref={userMenuRef}>
              {/* Profile is a circular avatar button ONLY — no email beside it.
                  The email lives inside the dropdown header below. */}
              <button
                className="navbar__avatar-btn"
                onClick={() => setUserMenuOpen((v) => !v)}
                aria-haspopup="menu"
                aria-expanded={userMenuOpen}
                aria-label="Account menu"
                title={state.user?.email ?? "Account"}
                data-testid="navbar-user-toggle"
              >
                <span className="navbar__avatar">{initial}</span>
              </button>
              {userMenuOpen && (
                <div className="navbar__dropdown navbar__dropdown--wide" role="menu" data-testid="navbar-user-menu">
                  <div className="navbar__dropdown-account">
                    <span className="navbar__avatar navbar__avatar--lg">{initial}</span>
                    <span className="navbar__dropdown-email" title={state.user?.email}>{state.user?.email}</span>
                  </div>
                  <div className="navbar__dropdown-divider" />
                  {isAdmin ? (
                    /* Admin: compact, admin-focused menu only — no customer
                       profile, tickets, history, or game. */
                    <>
                      <Link to="/admin" className="navbar__dropdown-item navbar__dropdown-item--admin" onClick={() => setUserMenuOpen(false)} data-testid="menu-admin">
                        <Shield size={16} aria-hidden="true" /> Admin Dashboard
                      </Link>
                      <Link to="/complain" className="navbar__dropdown-item" onClick={() => setUserMenuOpen(false)} data-testid="menu-complain">
                        <MessageCircle size={16} aria-hidden="true" /> Admin Chat
                      </Link>
                    </>
                  ) : (
                    <>
                      <Link to="/profile" className="navbar__dropdown-item" onClick={() => setUserMenuOpen(false)} data-testid="menu-profile">
                        <User size={16} aria-hidden="true" /> Profile
                      </Link>
                      <Link to="/my-tickets" className="navbar__dropdown-item" onClick={() => setUserMenuOpen(false)} data-testid="menu-tickets">
                        <Ticket size={16} aria-hidden="true" /> My Tickets
                      </Link>
                      <Link to="/history" className="navbar__dropdown-item" onClick={() => setUserMenuOpen(false)} data-testid="menu-history">
                        <History size={16} aria-hidden="true" /> Booking History
                      </Link>
                      <Link to="/complain" className="navbar__dropdown-item" onClick={() => setUserMenuOpen(false)} data-testid="menu-complain">
                        <MessageCircle size={16} aria-hidden="true" /> Support / Complain
                      </Link>
                      <Link to="/game" className="navbar__dropdown-item" onClick={() => setUserMenuOpen(false)} data-testid="menu-game">
                        <Gamepad2 size={16} aria-hidden="true" /> Game
                      </Link>
                    </>
                  )}
                  <div className="navbar__dropdown-divider" />
                  <button
                    className="navbar__dropdown-item navbar__dropdown-item--danger"
                    onClick={() => { logout(); setUserMenuOpen(false); }}
                    data-testid="navbar-logout"
                  >
                    <LogOut size={16} aria-hidden="true" /> Sign out
                  </button>
                </div>
              )}
            </div>
          ) : (
            <>
              <Link to="/login" className="navbar__link" data-testid="navbar-signin">Sign in</Link>
              <Link to="/register" className="btn btn-gradient" style={{ height: 36, fontSize: "0.875rem", padding: "0 16px" }} data-testid="navbar-signup">Sign up</Link>
            </>
          )}
        </div>

        {/* Mobile hamburger */}
        <button className="navbar__hamburger" onClick={() => setMenuOpen(!menuOpen)} aria-label="Menu" data-testid="navbar-menu">
          <MenuIcon size={22} aria-hidden="true" />
        </button>
      </div>

      {/* Mobile menu */}
      {menuOpen && (
        <div className="navbar__mobile-menu" data-testid="navbar-mobile-menu">
          <form onSubmit={onSearch} className="navbar__mobile-search">
            <input type="text" placeholder="Search…" value={query} onChange={(e) => setQuery(e.target.value)} />
            <button type="submit">Go</button>
          </form>
          <Link to="/search?type=flight" onClick={() => setMenuOpen(false)}><Plane size={18} aria-hidden="true" /> Flights</Link>
          <Link to="/search?type=hotel" onClick={() => setMenuOpen(false)}><Hotel size={18} aria-hidden="true" /> Hotels</Link>
          {/* Customer-only links — hidden for admins. */}
          {state.status === "authed" && !isAdmin && <Link to="/cart" onClick={() => setMenuOpen(false)}><ShoppingCart size={18} aria-hidden="true" /> My Order</Link>}
          {state.status === "authed" && !isAdmin && <Link to="/my-tickets" onClick={() => setMenuOpen(false)}><Ticket size={18} aria-hidden="true" /> My Tickets</Link>}
          {state.status === "authed" && !isAdmin && <Link to="/history" onClick={() => setMenuOpen(false)}><History size={18} aria-hidden="true" /> History</Link>}
          {state.status === "authed" && !isAdmin && <Link to="/profile" onClick={() => setMenuOpen(false)}><User size={18} aria-hidden="true" /> Profile</Link>}
          {state.status === "authed" && <Link to="/complain" onClick={() => setMenuOpen(false)}><MessageCircle size={18} aria-hidden="true" /> {isAdmin ? "Admin Chat" : "Complain"}</Link>}
          {state.status === "authed" && !isAdmin && <Link to="/game" onClick={() => setMenuOpen(false)}><Gamepad2 size={18} aria-hidden="true" /> Game</Link>}
          {isAdmin && <Link to="/admin" onClick={() => setMenuOpen(false)}><Shield size={18} aria-hidden="true" /> Admin</Link>}
          <button onClick={() => { setCurrency(currency === "USD" ? "IDR" : "USD"); setMenuOpen(false); }}>
            <Globe size={18} aria-hidden="true" /> {currency === "USD" ? "Switch to IDR" : "Switch to USD"}
          </button>
          <button onClick={() => { toggle(); setMenuOpen(false); }}>
            {theme === "light" ? <><Moon size={18} aria-hidden="true" /> Dark Mode</> : <><Sun size={18} aria-hidden="true" /> Light Mode</>}
          </button>
          {state.status === "authed" ? (
            <button onClick={() => { logout(); setMenuOpen(false); }}>Sign out</button>
          ) : (
            <>
              <Link to="/login" onClick={() => setMenuOpen(false)}>Sign in</Link>
              <Link to="/register" onClick={() => setMenuOpen(false)}>Sign up</Link>
            </>
          )}
        </div>
      )}
    </nav>
  );
}
