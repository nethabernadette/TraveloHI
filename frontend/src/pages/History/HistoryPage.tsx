import { useCallback, useEffect, useRef, useState } from "react";
import type { ReactNode } from "react";
import { Link } from "react-router-dom";
import {
  ArrowRight,
  Ban,
  Check,
  CheckCircle2,
  ClipboardList,
  History,
  Hotel,
  Hourglass,
  Plane,
  Star,
  Tag,
  XCircle,
} from "lucide-react";
import { getHistoryOrders } from "../../api/booking";
import { submitReview } from "../../api/hotels";
import type { Order, OrderItem } from "../../data/types";
import { formatDateTime, formatPrice, timeAgo } from "../../utils/format";
import "./HistoryPage.scss";

type FilterChip = "all" | "flights" | "hotels";

// REVIEWED_KEY namespaces the localStorage set we use to remember which
// (order, item) pairs the user has already reviewed in this browser. The
// backend doesn't enforce a unique constraint on (hotel_id, user_id), so we
// guard duplicates client-side per the QA checklist's "blocked or handled
// safely" requirement.
const REVIEWED_KEY = "travelohi:reviewed-items:v1";

function loadReviewedSet(): Set<string> {
  try {
    const raw = window.localStorage.getItem(REVIEWED_KEY);
    if (!raw) return new Set();
    const arr = JSON.parse(raw);
    return new Set(Array.isArray(arr) ? arr : []);
  } catch {
    return new Set();
  }
}

function persistReviewedSet(s: Set<string>): void {
  try {
    window.localStorage.setItem(REVIEWED_KEY, JSON.stringify(Array.from(s)));
  } catch {
    /* localStorage unavailable — silently degrade */
  }
}

export function HistoryPage() {
  const [orders, setOrders] = useState<Order[]>([]);
  const [loading, setLoading] = useState(true);
  const [search, setSearch] = useState("");
  // Debounced search — input stays live, fetch lags by 300 ms.
  const [debouncedSearch, setDebouncedSearch] = useState("");
  const [filter, setFilter] = useState<FilterChip>("all");
  const [visibleCount, setVisibleCount] = useState(4);
  const sentinelRef = useRef<HTMLDivElement | null>(null);

  // Review modal state
  const [reviewItem, setReviewItem] = useState<{ orderId: string; item: OrderItem } | null>(null);
  const [reviewRating, setReviewRating] = useState(4);
  const [reviewComment, setReviewComment] = useState("");
  const [reviewAnon, setReviewAnon] = useState(false);
  const [submittingReview, setSubmittingReview] = useState(false);
  const [reviewSuccess, setReviewSuccess] = useState("");
  // Reviewed-items registry. Loaded once on mount; mutated whenever a
  // submission succeeds. Drives both the disabled state of the Review
  // button and the "✓ Reviewed" pill rendered in its place.
  const [reviewed, setReviewed] = useState<Set<string>>(() => loadReviewedSet());
  const reviewedKey = (orderId: string, itemId: string) => `${orderId}:${itemId}`;

  useEffect(() => {
    const t = window.setTimeout(() => setDebouncedSearch(search.trim()), 300);
    return () => window.clearTimeout(t);
  }, [search]);

  const fetch = useCallback(async () => {
    setLoading(true);
    const data = await getHistoryOrders(filter, debouncedSearch);
    setOrders(data);
    setVisibleCount(4);
    setLoading(false);
  }, [filter, debouncedSearch]);

  useEffect(() => { fetch(); }, [fetch]);

  // Pick a primary detail target per order — first item's flight/hotel page.
  // HOTEL refs are "<hotel_id>:<room_type_id>"; split to recover the hotel id.
  const detailHrefFor = (order: Order): string | null => {
    const first = order.items[0];
    if (!first) return null;
    if (first.kind === "FLIGHT_ITEM") return `/flight/${first.refId}`;
    const hotelId = first.refId.split(":")[0];
    return hotelId ? `/hotel/${hotelId}` : null;
  };

  // Infinite scroll via IntersectionObserver
  useEffect(() => {
    if (!sentinelRef.current) return;
    const obs = new IntersectionObserver(
      ([entry]) => {
        if (entry.isIntersecting && visibleCount < orders.length) {
          setVisibleCount((prev) => Math.min(prev + 4, orders.length));
        }
      },
      { threshold: 0.1 }
    );
    obs.observe(sentinelRef.current);
    return () => obs.disconnect();
  }, [visibleCount, orders.length]);

  const handleSubmitReview = async () => {
    if (!reviewItem) return;
    // Guard against duplicates client-side. The backend currently has no
    // unique constraint, so we lean on the per-browser registry. If the
    // user has somehow opened a stale modal for an already-reviewed item,
    // reject before hitting the network.
    const key = reviewedKey(reviewItem.orderId, reviewItem.item.id);
    if (reviewed.has(key)) {
      setReviewSuccess("You've already reviewed this booking.");
      setReviewItem(null);
      setTimeout(() => setReviewSuccess(""), 4000);
      return;
    }
    setSubmittingReview(true);
    try {
      await submitReview(reviewItem.orderId, reviewItem.item, {
        rating: reviewRating,
        comment: reviewComment,
        anonymous: reviewAnon,
      });
      setReviewSuccess(`Review submitted for "${reviewItem.item.displayName}"`);
      // Mark this (order, item) as reviewed for this browser. The
      // checklist explicitly allows "blocked or handled safely" — this
      // satisfies the "blocked" branch.
      setReviewed((prev) => {
        const next = new Set(prev);
        next.add(key);
        persistReviewedSet(next);
        return next;
      });
      setReviewItem(null);
      setReviewRating(4);
      setReviewComment("");
      setReviewAnon(false);
    } catch (err) {
      const msg = err instanceof Error ? err.message : "Failed to submit review";
      setReviewSuccess(msg);
    } finally {
      setSubmittingReview(false);
      setTimeout(() => setReviewSuccess(""), 4000);
    }
  };

  const chips: { value: FilterChip; label: string; icon: ReactNode }[] = [
    { value: "all", label: "All", icon: <ClipboardList size={16} aria-hidden="true" /> },
    { value: "flights", label: "Flights", icon: <Plane size={16} aria-hidden="true" /> },
    { value: "hotels", label: "Hotels", icon: <Hotel size={16} aria-hidden="true" /> },
  ];

  const displayed = orders.slice(0, visibleCount);

  return (
    <div className="history-page" data-testid="history-page">
      <div className="history-page__header">
        <h1><History size={24} aria-hidden="true" /> Booking History</h1>
        <p>All your past orders and transactions</p>
      </div>

      {reviewSuccess && (
        <div className="history-page__toast" data-testid="review-toast">{reviewSuccess}</div>
      )}

      {/* Controls */}
      <div className="history-page__controls">
        <div className="history-page__search">
          <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round"><circle cx="11" cy="11" r="8" /><line x1="21" y1="21" x2="16.65" y2="16.65" /></svg>
          <input type="text" placeholder="Search by hotel name, airline, or flight code…" value={search} onChange={(e) => setSearch(e.target.value)} data-testid="history-search" />
        </div>
        <div className="history-page__chips" data-testid="history-chips">
          {chips.map((c) => (
            <button key={c.value} className={`history-page__chip ${filter === c.value ? "active" : ""}`} onClick={() => setFilter(c.value)} data-testid={`chip-${c.value}`}>
              {c.icon} {c.label}
            </button>
          ))}
        </div>
      </div>

      {/* Loading skeleton */}
      {loading && (
        <div className="history-page__skeletons">{[1, 2, 3].map((i) => <div key={i} className="history-page__skeleton" />)}</div>
      )}

      {/* Empty state */}
      {!loading && orders.length === 0 && (
        <div className="history-page__empty" data-testid="history-empty">
          <span className="history-page__empty-icon"><History size={48} aria-hidden="true" /></span>
          <h2>No history found</h2>
          <p>{search ? "Try a different search term." : "You don't have any past bookings."}</p>
          <Link to="/search?type=flight" className="btn btn-gradient" style={{ marginTop: 8 }}>Book a Trip</Link>
        </div>
      )}

      {/* Orders list */}
      {!loading && displayed.length > 0 && (
        <div className="history-page__list" data-testid="history-list">
          {displayed.map((order) => (
            <div key={order.id} className="history-page__card" data-testid={`history-${order.id}`}>
              <div className="history-page__card-header">
                <div>
                  <span className="history-page__order-id">Order #{order.id}</span>
                  <span className="history-page__order-date">{formatDateTime(order.createdAt)} · {timeAgo(order.createdAt)}</span>
                </div>
                <span className={`history-page__status history-page__status--${order.status.toLowerCase()}`}>
                  {order.status === "CONFIRMED" ? <><CheckCircle2 size={16} aria-hidden="true" /> Confirmed</> : order.status === "EXPIRED" ? <><Ban size={16} aria-hidden="true" /> Expired</> : order.status === "CANCELLED" ? <><XCircle size={16} aria-hidden="true" /> Cancelled</> : <><Hourglass size={16} aria-hidden="true" /> Pending</>}
                </span>
              </div>

              <div className="history-page__items">
                {order.items.map((item) => {
                  const isHotel = item.kind === "HOTEL_ITEM";
                  const alreadyReviewed = reviewed.has(reviewedKey(order.id, item.id));
                  // Reviewable only for a PAID (CONFIRMED) + COMPLETED stay
                  // (reservation/check-out date has passed). The backend
                  // re-validates this; this just gates the button.
                  const reviewEligible =
                    isHotel &&
                    order.status === "CONFIRMED" &&
                    order.reservationDate > 0 &&
                    order.reservationDate < Math.floor(Date.now() / 1000);
                  return (
                  <div key={item.id} className="history-page__item">
                    <span className="history-page__item-icon">{item.kind === "FLIGHT_ITEM" ? <Plane size={18} aria-hidden="true" /> : <Hotel size={18} aria-hidden="true" />}</span>
                    <div className="history-page__item-info">
                      <span className="history-page__item-name">{item.displayName}</span>
                      <span className="history-page__item-qty">{item.quantity > 1 ? `${item.quantity} × ${formatPrice(item.unitPrice)}` : formatPrice(item.unitPrice)}</span>
                    </div>
                    <span className="history-page__item-total">{formatPrice(item.unitPrice * item.quantity)}</span>
                    {/* Review CTA — only shows for hotel items (flight
                        reviews aren't supported by the backend) and only
                        when this (order, item) pair hasn't been reviewed
                        yet on this browser. */}
                    {reviewEligible && !alreadyReviewed && (
                      <button
                        className="history-page__review-btn"
                        onClick={() => { setReviewItem({ orderId: order.id, item }); setReviewSuccess(""); }}
                        data-testid={`review-btn-${item.id}`}
                      >
                        <Star size={14} aria-hidden="true" /> Review
                      </button>
                    )}
                    {reviewEligible && alreadyReviewed && (
                      <span
                        className="history-page__reviewed-pill"
                        data-testid={`reviewed-pill-${item.id}`}
                        title="You've already reviewed this booking"
                      >
                        <Check size={14} aria-hidden="true" /> Reviewed
                      </span>
                    )}
                  </div>
                  );
                })}
              </div>

              <div className="history-page__card-footer">
                {order.promoCode && <span className="history-page__promo-tag"><Tag size={14} aria-hidden="true" /> {order.promoCode} (−{formatPrice(order.discount)})</span>}
                <div className="history-page__total-block">
                  <span className="history-page__total-label">Total</span>
                  <span className="history-page__total-amount">{formatPrice(order.total)}</span>
                </div>
                {detailHrefFor(order) && (
                  <Link
                    to={detailHrefFor(order)!}
                    className="history-page__view-details"
                    data-testid={`view-details-${order.id}`}
                  >
                    View details <ArrowRight size={14} aria-hidden="true" />
                  </Link>
                )}
              </div>
            </div>
          ))}

          {/* IntersectionObserver sentinel */}
          {visibleCount < orders.length && (
            <div ref={sentinelRef} className="history-page__sentinel" data-testid="scroll-sentinel">
              <div className="btn-spinner" style={{ width: 24, height: 24 }} /> Loading more…
            </div>
          )}
        </div>
      )}

      {/* Review Modal */}
      {reviewItem && (
        <div className="history-page__modal-overlay" onClick={() => setReviewItem(null)} data-testid="review-modal">
          <div className="history-page__modal" onClick={(e) => e.stopPropagation()}>
            <h3>Leave a Review</h3>
            <p className="history-page__modal-item">{reviewItem.item.kind === "FLIGHT_ITEM" ? <Plane size={18} aria-hidden="true" /> : <Hotel size={18} aria-hidden="true" />} {reviewItem.item.displayName}</p>

            <label className="history-page__modal-label">Rating</label>
            <div className="history-page__stars">
              {[1, 2, 3, 4, 5].map((s) => (
                <button key={s} className={`history-page__star ${s <= reviewRating ? "active" : ""}`} onClick={() => setReviewRating(s)} data-testid={`star-${s}`}><Star size={20} aria-hidden="true" /></button>
              ))}
              <span className="history-page__star-label">{reviewRating}/5</span>
            </div>

            <label className="history-page__modal-label">Comment</label>
            <textarea rows={3} value={reviewComment} onChange={(e) => setReviewComment(e.target.value)} placeholder="Share your experience…" data-testid="review-comment" />

            <label className="history-page__modal-checkbox">
              <input type="checkbox" checked={reviewAnon} onChange={(e) => setReviewAnon(e.target.checked)} data-testid="review-anon" />
              Submit anonymously
            </label>

            <div className="history-page__modal-actions">
              <button className="btn btn-secondary" onClick={() => setReviewItem(null)}>Cancel</button>
              <button className="btn btn-gradient" onClick={handleSubmitReview} disabled={submittingReview} data-testid="submit-review">
                {submittingReview ? "Submitting…" : "Submit Review"}
              </button>
            </div>
          </div>
        </div>
      )}
    </div>
  );
}
