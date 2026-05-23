import { useCallback, useEffect, useState } from "react";
import type { ReactNode } from "react";
import { Link } from "react-router-dom";
import {
  ArrowRight,
  Ban,
  CheckCircle2,
  ClipboardList,
  CreditCard,
  Hotel,
  Hourglass,
  Plane,
  Tag,
  Ticket,
  Wallet,
  XCircle,
} from "lucide-react";
import { getOngoingTickets } from "../../api/booking";
import type { Order } from "../../data/types";
import { formatDateTime, formatPrice } from "../../utils/format";
import "./MyTicketsPage.scss";

type FilterChip = "all" | "flights" | "hotels";

export function MyTicketsPage() {
  const [tickets, setTickets] = useState<Order[]>([]);
  const [loading, setLoading] = useState(true);
  const [search, setSearch] = useState("");
  // debouncedSearch lags the input by 300 ms so the network refetch doesn't
  // fire on every keystroke. The input field stays live (so the user sees
  // their typing immediately); only the fetch debounces.
  const [debouncedSearch, setDebouncedSearch] = useState("");
  const [filter, setFilter] = useState<FilterChip>("all");

  useEffect(() => {
    const t = window.setTimeout(() => setDebouncedSearch(search.trim()), 300);
    return () => window.clearTimeout(t);
  }, [search]);

  const fetch = useCallback(async () => {
    setLoading(true);
    const data = await getOngoingTickets(filter, debouncedSearch);
    setTickets(data);
    setLoading(false);
  }, [filter, debouncedSearch]);

  useEffect(() => {
    fetch();
  }, [fetch]);

  // Pick a primary detail target per order — the first item's flight or
  // hotel detail page. For HOTEL items the cart's ref_id is
  // "<hotel_id>:<room_type_id>"; we split the hotel id back out. Returns
  // null when the order has no item we can deep-link to.
  const detailHrefFor = (order: Order): string | null => {
    const first = order.items[0];
    if (!first) return null;
    if (first.kind === "FLIGHT_ITEM") return `/flight/${first.refId}`;
    const hotelId = first.refId.split(":")[0];
    return hotelId ? `/hotel/${hotelId}` : null;
  };

  const chips: { value: FilterChip; label: string; icon: ReactNode }[] = [
    { value: "all", label: "All", icon: <ClipboardList size={16} aria-hidden="true" /> },
    { value: "flights", label: "Flights", icon: <Plane size={16} aria-hidden="true" /> },
    { value: "hotels", label: "Hotels", icon: <Hotel size={16} aria-hidden="true" /> },
  ];

  return (
    <div className="tickets-page" data-testid="my-tickets-page">
      <div className="tickets-page__header">
        <h1><Ticket size={24} aria-hidden="true" /> My Tickets</h1>
        <p>All your confirmed & ongoing bookings</p>
      </div>

      {/* Search + Filter */}
      <div className="tickets-page__controls">
        <div className="tickets-page__search">
          <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
            <circle cx="11" cy="11" r="8" /><line x1="21" y1="21" x2="16.65" y2="16.65" />
          </svg>
          <input
            type="text"
            placeholder="Search by hotel name, airline, or flight code…"
            value={search}
            onChange={(e) => setSearch(e.target.value)}
            data-testid="tickets-search"
          />
        </div>
        <div className="tickets-page__chips" data-testid="filter-chips">
          {chips.map((c) => (
            <button
              key={c.value}
              className={`tickets-page__chip ${filter === c.value ? "active" : ""}`}
              onClick={() => setFilter(c.value)}
              data-testid={`chip-${c.value}`}
            >
              {c.icon} {c.label}
            </button>
          ))}
        </div>
      </div>

      {/* Results */}
      {loading && (
        <div className="tickets-page__skeletons">
          {[1, 2, 3].map((i) => (
            <div key={i} className="tickets-page__skeleton" />
          ))}
        </div>
      )}

      {!loading && tickets.length === 0 && (
        <div className="tickets-page__empty" data-testid="tickets-empty">
          {/* Empty state tailored to the active chip — "No flights" feels
              more useful than "No tickets" when the user just hit the
              Flights chip on an account with hotel bookings. */}
          <span className="tickets-page__empty-icon">
            {filter === "flights" ? (
              <Plane size={28} aria-hidden="true" />
            ) : filter === "hotels" ? (
              <Hotel size={28} aria-hidden="true" />
            ) : (
              <Ticket size={28} aria-hidden="true" />
            )}
          </span>
          <h2>
            {search
              ? "No matches"
              : filter === "flights"
                ? "No flight tickets"
                : filter === "hotels"
                  ? "No hotel bookings"
                  : "No tickets yet"}
          </h2>
          <p>
            {search
              ? `Nothing matches “${search}” in your confirmed bookings.`
              : filter === "flights"
                ? "You don't have any confirmed flight tickets right now."
                : filter === "hotels"
                  ? "You don't have any confirmed hotel bookings right now."
                  : "You don't have any confirmed bookings yet."}
          </p>
          <Link
            to={filter === "hotels" ? "/search?type=hotel" : "/search?type=flight"}
            className="btn btn-gradient"
            style={{ marginTop: 8 }}
          >
            {filter === "hotels" ? "Find a hotel" : filter === "flights" ? "Book a flight" : "Book a trip"}
          </Link>
        </div>
      )}

      {!loading && tickets.length > 0 && (
        <div className="tickets-page__list" data-testid="tickets-list">
          {tickets.map((order) => (
            <div key={order.id} className="tickets-page__card" data-testid={`ticket-${order.id}`}>
              <div className="tickets-page__card-header">
                <div className="tickets-page__order-info">
                  <span className="tickets-page__order-id">Order #{order.id}</span>
                  <span className="tickets-page__order-date">{formatDateTime(order.createdAt)}</span>
                </div>
                <div className="tickets-page__status">
                  <span className={`tickets-page__status-badge tickets-page__status-badge--${order.status.toLowerCase()}`}>
                    {order.status === "CONFIRMED" ? (
                      <><CheckCircle2 size={14} aria-hidden="true" /> Confirmed</>
                    ) : order.status === "PENDING" ? (
                      <><Hourglass size={14} aria-hidden="true" /> Pending</>
                    ) : order.status === "EXPIRED" ? (
                      <><Ban size={14} aria-hidden="true" /> Expired</>
                    ) : (
                      <><XCircle size={14} aria-hidden="true" /> Cancelled</>
                    )}
                  </span>
                  <span className="tickets-page__payment-badge">
                    {order.paymentMethod === "WALLET" ? (
                      <><Wallet size={14} aria-hidden="true" /> Wallet</>
                    ) : (
                      <><CreditCard size={14} aria-hidden="true" /> Card</>
                    )}
                  </span>
                </div>
              </div>

              <div className="tickets-page__items">
                {order.items.map((item) => (
                  <div key={item.id} className="tickets-page__ticket-item">
                    <span className="tickets-page__ticket-icon">
                      {item.kind === "FLIGHT_ITEM" ? (
                        <Plane size={18} aria-hidden="true" />
                      ) : (
                        <Hotel size={18} aria-hidden="true" />
                      )}
                    </span>
                    <div className="tickets-page__ticket-info">
                      <span className="tickets-page__ticket-name">{item.displayName}</span>
                      <span className="tickets-page__ticket-qty">
                        {item.quantity > 1 ? `${item.quantity} × ${formatPrice(item.unitPrice)}` : formatPrice(item.unitPrice)}
                      </span>
                    </div>
                    <span className="tickets-page__ticket-total">
                      {formatPrice(item.unitPrice * item.quantity)}
                    </span>
                  </div>
                ))}
              </div>

              <div className="tickets-page__card-footer">
                {order.promoCode && (
                  <span className="tickets-page__promo-tag">
                    <Tag size={14} aria-hidden="true" /> {order.promoCode} (−{formatPrice(order.discount)})
                  </span>
                )}
                <div className="tickets-page__total-block">
                  <span className="tickets-page__total-label">Total paid</span>
                  <span className="tickets-page__total-amount">{formatPrice(order.total)}</span>
                </div>
                {/* View Details — links to the first item's flight/hotel
                    detail page. Per the QA checklist, every card needs a
                    clear CTA into the underlying booking. */}
                {detailHrefFor(order) && (
                  <Link
                    to={detailHrefFor(order)!}
                    className="tickets-page__view-details"
                    data-testid={`view-details-${order.id}`}
                  >
                    View details <ArrowRight size={16} aria-hidden="true" />
                  </Link>
                )}
              </div>
            </div>
          ))}
        </div>
      )}
    </div>
  );
}
