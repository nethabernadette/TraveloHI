import { useEffect, useState } from "react";
import { Link, useNavigate, useParams } from "react-router-dom";
import { ArrowLeft, ArrowRight, Check, Luggage, ShoppingCart } from "lucide-react";
import { getFlight, getSeatMap, getLuggageOptions } from "../../api/flights";
import { addToCart } from "../../api/booking";
import { useAuth } from "../../contexts/AuthContext";
import type { Flight, Seat, SeatMap, LuggageOption } from "../../data/types";
import { formatDate, formatDuration, formatPrice, formatTime } from "../../utils/format";
import "./FlightDetailPage.scss";

// Summarize seat availability per seat class from the seat map. Returns one
// row per class present on the aircraft (in a stable, sensible order), each
// with available + total counts. Satisfies the PDF's "seat availability for
// each available seat class".
const SEAT_CLASS_ORDER = ["FIRST", "BUSINESS", "ECONOMY"];
function seatClassAvailability(seatMap: SeatMap): { seatClass: string; available: number; total: number }[] {
  const byClass = new Map<string, { available: number; total: number }>();
  for (const seat of seatMap.seats) {
    const cls = seat.seatClass || "ECONOMY";
    const entry = byClass.get(cls) ?? { available: 0, total: 0 };
    entry.total += 1;
    if (!seat.isTaken) entry.available += 1;
    byClass.set(cls, entry);
  }
  return [...byClass.entries()]
    .map(([seatClass, counts]) => ({ seatClass, ...counts }))
    .sort((a, b) => {
      const ia = SEAT_CLASS_ORDER.indexOf(a.seatClass);
      const ib = SEAT_CLASS_ORDER.indexOf(b.seatClass);
      return (ia === -1 ? 99 : ia) - (ib === -1 ? 99 : ib);
    });
}

export function FlightDetailPage() {
  const { id } = useParams<{ id: string }>();
  const navigate = useNavigate();
  const { state: authState } = useAuth();
  // Admins get a read-only preview — no customer booking actions.
  const isAdmin = authState.user?.role === "admin";
  const [flight, setFlight] = useState<Flight | null>(null);
  const [seatMap, setSeatMap] = useState<SeatMap | null>(null);
  const [luggageOpts, setLuggageOpts] = useState<LuggageOption[]>([]);
  const [selectedSeat, setSelectedSeat] = useState<Seat | null>(null);
  const [selectedLuggage, setSelectedLuggage] = useState<LuggageOption | null>(null);
  const [loading, setLoading] = useState(true);
  const [busy, setBusy] = useState(false);
  const [actionError, setActionError] = useState<string | null>(null);
  const [actionSuccess, setActionSuccess] = useState<string | null>(null);

  // handleAdd shares the cart-add flow between "Add to Cart" (stay) and "Buy
  // Now" (jump to /cart). Anonymous users get bounced to /login with a return
  // path so they land back here after auth.
  //
  // The selected seat and luggage IDs are forwarded so booking-service can
  // fold their addon prices into the cart item's unit_price and suffix the
  // labels onto display_name. Both are optional — booking without picking a
  // seat / with cabin-only luggage still works.
  const handleAdd = async (gotoCart: boolean) => {
    if (!id || !flight) return;
    if (isAdmin) {
      setActionError("Admin accounts can preview this page but cannot perform customer actions.");
      return;
    }
    if (authState.status !== "authed") {
      navigate(`/login?next=${encodeURIComponent(`/flight/${id}`)}`);
      return;
    }
    setBusy(true);
    setActionError(null);
    setActionSuccess(null);
    try {
      await addToCart("FLIGHT_ITEM", id, 1, {
        seatId: selectedSeat?.id,
        luggageAddonId: selectedLuggage?.id,
      });
      if (gotoCart) {
        navigate("/cart");
      } else {
        const extras: string[] = [];
        if (selectedSeat) extras.push(`seat ${selectedSeat.row}${selectedSeat.col}`);
        if (selectedLuggage) extras.push(`${selectedLuggage.weightKg} kg luggage`);
        setActionSuccess(extras.length ? `Added to your cart (${extras.join(" + ")})` : "Added to your cart");
      }
    } catch (err) {
      setActionError((err as Error)?.message ?? "Could not add to cart");
    } finally {
      setBusy(false);
    }
  };

  useEffect(() => {
    if (!id) return;
    setLoading(true);
    Promise.all([getFlight(id), getSeatMap(id), getLuggageOptions(id)])
      .then(([f, sm, lo]) => {
        setFlight(f ?? null);
        setSeatMap(sm ?? null);
        setLuggageOpts(lo);
      })
      .finally(() => setLoading(false));
  }, [id]);

  if (loading) {
    return (
      <div className="flight-detail" data-testid="flight-detail">
        <div className="flight-detail__loading">
          <div className="btn-spinner" style={{ width: 32, height: 32, borderWidth: 3, borderColor: "var(--c-border)", borderTopColor: "var(--c-brand-500)" }} />
          <p>Loading flight details…</p>
        </div>
      </div>
    );
  }

  if (!flight) {
    return (
      <div className="flight-detail" data-testid="flight-detail">
        <div className="flight-detail__not-found">
          <h2>Flight not found</h2>
          <Link to="/search?type=flight"><ArrowLeft size={16} aria-hidden="true" /> Back to search</Link>
        </div>
      </div>
    );
  }

  const totalPrice = flight.basePrice + (selectedSeat?.priceAddon ?? 0) + (selectedLuggage?.price ?? 0);

  const seatClassColor = (sc: string) => {
    switch (sc) {
      case "FIRST": return "#a855f7";
      case "BUSINESS": return "#0064d2";
      default: return "var(--c-text-subtle)";
    }
  };

  return (
    <div className="flight-detail" data-testid="flight-detail">
      {/* ---- Flight Header ---- */}
      <section className="flight-detail__header">
        <div className="flight-detail__header-inner">
          <div className="flight-detail__airline-badge">
            <span className="flight-detail__airline-code">{flight.airline.code}</span>
            <div>
              <h1>{flight.airline.name}</h1>
              <span className="flight-detail__flight-num" data-testid="flight-airplane-code">
                Airplane code: <strong>{flight.flightNumber}</strong>
              </span>
            </div>
          </div>

          <div className="flight-detail__route">
            <div className="flight-detail__endpoint">
              <span className="flight-detail__big-time">{formatTime(flight.departureAt)}</span>
              <span className="flight-detail__code">{flight.origin.code}</span>
              <span className="flight-detail__city">{flight.origin.city}</span>
              <span className="flight-detail__date">{formatDate(flight.departureAt)}</span>
            </div>

            <div className="flight-detail__route-vis">
              <span className="flight-detail__duration-label">{formatDuration(flight.departureAt, flight.arrivalAt)}</span>
              <div className="flight-detail__route-bar">
                <div className="flight-detail__dot" />
                <div className="flight-detail__bar" />
                <svg width="16" height="16" viewBox="0 0 24 24" fill="var(--c-brand-500)">
                  <path d="M21 16v-2l-8-5V3.5a1.5 1.5 0 00-3 0V9l-8 5v2l8-2.5V19l-2 1.5V22l3.5-1 3.5 1v-1.5L13 19v-5.5l8 2.5z" />
                </svg>
              </div>
              <span className="flight-detail__transit-label">
                {flight.transitCount === 0 ? "Direct" : `${flight.transitCount} stop`}
              </span>
            </div>

            <div className="flight-detail__endpoint">
              <span className="flight-detail__big-time">{formatTime(flight.arrivalAt)}</span>
              <span className="flight-detail__code">{flight.destination.code}</span>
              <span className="flight-detail__city">{flight.destination.city}</span>
              <span className="flight-detail__date">{formatDate(flight.arrivalAt)}</span>
            </div>
          </div>
        </div>
      </section>

      <div className="flight-detail__body">
        {/* ---- Seat Map ---- */}
        <section className="flight-detail__section" data-testid="seat-map">
          <h2>Select Your Seat</h2>

          {/* Per-class seat availability summary (PDF: "seat availability for
              each available seat class"). Computed from the seat map so it
              always matches the grid below. */}
          {seatMap && (
            <div className="flight-detail__class-availability" data-testid="seat-class-availability">
              {seatClassAvailability(seatMap).map(({ seatClass, available, total }) => (
                <div key={seatClass} className="flight-detail__class-avail-item">
                  <span className="flight-detail__class-avail-dot" style={{ background: seatClassColor(seatClass) }} />
                  <span className="flight-detail__class-avail-label">{seatClass}</span>
                  <span className="flight-detail__class-avail-count">
                    <strong>{available}</strong> of {total} available
                  </span>
                </div>
              ))}
            </div>
          )}

          <div className="flight-detail__seat-legend">
            <span><span className="flight-detail__seat-sample" style={{ background: "#0064d2" }} /> Business</span>
            <span><span className="flight-detail__seat-sample" style={{ background: "var(--c-text-subtle)" }} /> Economy</span>
            <span><span className="flight-detail__seat-sample flight-detail__seat-sample--taken" /> Taken</span>
            <span><span className="flight-detail__seat-sample flight-detail__seat-sample--selected" /> Selected</span>
          </div>

          {seatMap && (
            <div className="flight-detail__seat-grid">
              {/* Column headers */}
              <div className="flight-detail__seat-row flight-detail__seat-row--header">
                <div className="flight-detail__seat-label" />
                {seatMap.cols.map((c) => (
                  <div key={c} className="flight-detail__seat-col-label">{c}</div>
                ))}
              </div>
              {/* Rows */}
              {Array.from({ length: seatMap.rows }, (_, r) => r + 1).map((row) => (
                <div key={row} className="flight-detail__seat-row">
                  <div className="flight-detail__seat-label">{row}</div>
                  {seatMap.cols.map((col) => {
                    const seat = seatMap.seats.find((s) => s.row === row && s.col === col);
                    if (!seat) return <div key={col} className="flight-detail__seat-cell" />;
                    const isSelected = selectedSeat?.id === seat.id;
                    return (
                      <button
                        key={col}
                        className={`flight-detail__seat-cell ${seat.isTaken ? "taken" : ""} ${isSelected ? "selected" : ""}`}
                        disabled={seat.isTaken}
                        onClick={() => setSelectedSeat(isSelected ? null : seat)}
                        title={`${row}${col} — ${seat.seatClass}${seat.isTaken ? " (Taken)" : ""} ${seat.priceAddon ? `+${formatPrice(seat.priceAddon)}` : ""}`}
                        data-testid={`seat-${row}${col}`}
                        style={{ "--seat-color": seatClassColor(seat.seatClass) } as React.CSSProperties}
                      >
                        {isSelected ? <Check size={14} aria-hidden="true" /> : `${row}${col}`}
                      </button>
                    );
                  })}
                  {/* Aisle gap after C */}
                  {seatMap.cols.length === 6 && null}
                </div>
              ))}
            </div>
          )}

          {selectedSeat && (
            <div className="flight-detail__seat-info" data-testid="seat-info">
              Selected: <strong>{selectedSeat.row}{selectedSeat.col}</strong> ({selectedSeat.seatClass})
              {selectedSeat.priceAddon > 0 && <> — +{formatPrice(selectedSeat.priceAddon)}</>}
            </div>
          )}
        </section>

        {/* ---- Luggage ---- */}
        <section className="flight-detail__section" data-testid="luggage-section">
          <h2>Add-on Luggage</h2>
          <div className="flight-detail__luggage-grid">
            <button
              className={`flight-detail__luggage-opt ${!selectedLuggage ? "selected" : ""}`}
              onClick={() => setSelectedLuggage(null)}
            >
              <span className="flight-detail__luggage-icon"><Luggage size={18} aria-hidden="true" /></span>
              <span className="flight-detail__luggage-label">Cabin only</span>
              <span className="flight-detail__luggage-price">Free</span>
            </button>
            {luggageOpts.map((lo) => (
              <button
                key={lo.id}
                className={`flight-detail__luggage-opt ${selectedLuggage?.id === lo.id ? "selected" : ""}`}
                onClick={() => setSelectedLuggage(selectedLuggage?.id === lo.id ? null : lo)}
                data-testid={`luggage-${lo.weightKg}`}
              >
                <span className="flight-detail__luggage-icon"><Luggage size={18} aria-hidden="true" /></span>
                <span className="flight-detail__luggage-label">{lo.weightKg} kg</span>
                <span className="flight-detail__luggage-price">+{formatPrice(lo.price)}</span>
              </button>
            ))}
          </div>
        </section>

        {/* ---- Price Summary ---- */}
        <section className="flight-detail__section flight-detail__summary" data-testid="price-summary">
          <h2>Price Summary</h2>
          <div className="flight-detail__price-lines">
            <div className="flight-detail__price-line">
              <span>Base fare</span>
              <span>{formatPrice(flight.basePrice)}</span>
            </div>
            {selectedSeat && selectedSeat.priceAddon > 0 && (
              <div className="flight-detail__price-line">
                <span>Seat {selectedSeat.row}{selectedSeat.col} ({selectedSeat.seatClass})</span>
                <span>+{formatPrice(selectedSeat.priceAddon)}</span>
              </div>
            )}
            {selectedLuggage && (
              <div className="flight-detail__price-line">
                <span>Luggage ({selectedLuggage.weightKg} kg)</span>
                <span>+{formatPrice(selectedLuggage.price)}</span>
              </div>
            )}
            <div className="flight-detail__price-line flight-detail__price-line--total">
              <span>Total</span>
              <span>{formatPrice(totalPrice)}</span>
            </div>
          </div>

          {actionError && (
            <div className="banner banner-error" role="alert" data-testid="flight-action-error" style={{ marginTop: 12 }}>
              {actionError}
            </div>
          )}
          {actionSuccess && (
            <div className="banner banner-success" role="status" data-testid="flight-action-success" style={{ marginTop: 12 }}>
              {actionSuccess} <Link to="/cart">View cart <ArrowRight size={14} aria-hidden="true" /></Link>
            </div>
          )}
          <div className="flight-detail__actions">
            {isAdmin ? (
              <p className="flight-detail__admin-note" data-testid="flight-admin-note">
                Admin accounts can preview this page but cannot perform customer actions.
              </p>
            ) : (
              <>
                <button
                  className="btn btn-secondary"
                  data-testid="add-to-cart"
                  onClick={() => handleAdd(false)}
                  disabled={busy}
                >
                  {busy ? "Adding…" : <><ShoppingCart size={16} aria-hidden="true" /> Add to Cart</>}
                </button>
                <button
                  className="btn btn-gradient"
                  data-testid="buy-now"
                  onClick={() => handleAdd(true)}
                  disabled={busy}
                >
                  {busy ? "Working…" : "Buy Now"}
                </button>
              </>
            )}
          </div>
        </section>
      </div>
    </div>
  );
}
