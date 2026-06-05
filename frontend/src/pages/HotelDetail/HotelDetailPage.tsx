import { useEffect, useState } from "react";
import { Link, useNavigate, useParams } from "react-router-dom";
import { StarRating } from "../../components/StarRating";
import { getHotel, getRooms, getReviews, getAvailability } from "../../api/hotels";
import { addToCart } from "../../api/booking";
import { useAuth } from "../../contexts/AuthContext";
import type { Hotel, RoomType, Review, Availability } from "../../data/types";
import { formatPrice, timeAgo } from "../../utils/format";
import { ArrowLeft, ArrowRight, MapPin, Star, User, Ban, BedDouble, ShoppingCart } from "lucide-react";
import "./HotelDetailPage.scss";


function nightsBetween(from: string, to: string): number {
  if (!from || !to) return 0;
  const f = new Date(from).getTime();
  const t = new Date(to).getTime();
  if (!Number.isFinite(f) || !Number.isFinite(t)) return 0;
  const diff = Math.round((t - f) / 86400000);
  return diff > 0 ? diff : 0;
}


function addDays(iso: string, n: number): string {
  if (!iso) return iso;
  const d = new Date(iso);
  d.setDate(d.getDate() + n);
  return d.toISOString().slice(0, 10);
}

export function HotelDetailPage() {
  const { id } = useParams<{ id: string }>();
  const navigate = useNavigate();
  const { state: authState } = useAuth();
  const [hotel, setHotel] = useState<Hotel | null>(null);
  const [rooms, setRooms] = useState<RoomType[]>([]);
  const [reviews, setReviews] = useState<Review[]>([]);
  const [reviewTotal, setReviewTotal] = useState(0);
  const [activeImg, setActiveImg] = useState(0);
  const [loading, setLoading] = useState(true);
  const [busyRoomId, setBusyRoomId] = useState<string | null>(null);
  const [actionError, setActionError] = useState<string | null>(null);
  const [actionSuccess, setActionSuccess] = useState<string | null>(null);
  
  const isAdmin = authState.user?.role === "admin";


  const handleAddRoom = async (room: RoomType, gotoCart: boolean) => {
    if (!id) return;
    
    if (isAdmin) {
      setActionError("Admin accounts can preview this page but cannot perform customer actions.");
      return;
    }
    if (authState.status !== "authed") {
      navigate(`/login?next=${encodeURIComponent(`/hotel/${id}`)}`);
      return;
    }


    const isoToday = new Date().toISOString().split("T")[0];
    if (!checkIn || !checkOut) {
      setActionError("Please pick both check-in and check-out dates.");
      return;
    }
    if (checkIn < isoToday) {
      setActionError("Check-in date cannot be in the past.");
      return;
    }
    if (checkOut <= checkIn) {
      setActionError("Check-out date must be after the check-in date.");
      return;
    }
    
    
    if (availability?.[room.id] === 0) {
      setActionError("This room is sold out for the selected dates.");
      return;
    }
    setBusyRoomId(room.id);
    setActionError(null);
    setActionSuccess(null);
    try {
      await addToCart("HOTEL_ITEM", `${id}:${room.id}`, 1, {
        checkInDate: checkIn,
        checkOutDate: checkOut,
      });
      if (gotoCart) {
        navigate("/cart");
      } else {
        const nights = Math.max(1, Math.round((new Date(checkOut).getTime() - new Date(checkIn).getTime()) / 86400000));
        setActionSuccess(`Added ${room.name} (${nights} night${nights > 1 ? "s" : ""}) to your cart`);
      }
    } catch (err) {
      setActionError((err as Error)?.message ?? "Could not add to cart");
    } finally {
      setBusyRoomId(null);
    }
  };


  const today = new Date().toISOString().split("T")[0];
  const [checkIn, setCheckIn] = useState(today);
  const tomorrow = new Date(Date.now() + 86400000).toISOString().split("T")[0];
  const [checkOut, setCheckOut] = useState(tomorrow);


  const [availability, setAvailability] = useState<Record<string, number> | null>(null);


  const nights = nightsBetween(checkIn, checkOut);
  const dateError: string | null =
    !checkIn || !checkOut
      ? "Please pick both check-in and check-out dates."
      : checkIn < today
      ? "Check-in date cannot be in the past."
      : checkOut <= checkIn
      ? "Check-out date must be after the check-in date."
      : null;

  useEffect(() => {
    if (!id) return;
    setLoading(true);
    Promise.all([getHotel(id), getRooms(id), getReviews(id)])
      .then(([h, rm, rv]) => {
        setHotel(h ?? null);
        setRooms(rm);
        setReviews(rv.reviews);
        setReviewTotal(rv.total);
      })
      .finally(() => setLoading(false));
  }, [id]);


  useEffect(() => {
    if (!id || dateError) {
      setAvailability(null);
      return;
    }
    let cancelled = false;
    getAvailability(id, checkIn, checkOut)
      .then((rows: Availability[]) => {
        if (cancelled) return;
        const minByRoom: Record<string, number> = {};
        for (const row of rows) {
          
          
          if (row.date >= checkOut) continue;
          const cur = minByRoom[row.roomTypeId];
          minByRoom[row.roomTypeId] = cur === undefined ? row.availableCount : Math.min(cur, row.availableCount);
        }
        setAvailability(minByRoom);
      })
      .catch(() => {
        if (!cancelled) setAvailability(null);
      });
    return () => { cancelled = true; };
  }, [id, checkIn, checkOut, dateError]);

  if (loading) {
    return (
      <div className="hotel-detail" data-testid="hotel-detail">
        <div className="hotel-detail__loading">
          <div className="btn-spinner" style={{ width: 32, height: 32, borderWidth: 3, borderColor: "var(--c-border)", borderTopColor: "var(--c-brand-500)" }} />
          <p>Loading hotel details…</p>
        </div>
      </div>
    );
  }

  if (!hotel) {
    return (
      <div className="hotel-detail" data-testid="hotel-detail">
        <div className="hotel-detail__not-found">
          <h2>Hotel not found</h2>
          <Link to="/search?type=hotel"><ArrowLeft size={16} aria-hidden="true" /> Back to search</Link>
        </div>
      </div>
    );
  }


  const hasRatings = hotel.reviewCount > 0;
  const overallNum = hasRatings
    ? (hotel.avgCleanliness + hotel.avgComfort + hotel.avgLocation + hotel.avgService) / 4
    : 0;
  const overallRating = overallNum.toFixed(1);
  const overallLabel = !hasRatings
    ? "No ratings yet"
    : overallNum >= 4.5
    ? "Excellent"
    : overallNum >= 4
    ? "Very good"
    : overallNum >= 3
    ? "Good"
    : overallNum >= 2
    ? "Okay"
    : "Mixed";

  return (
    <div className="hotel-detail" data-testid="hotel-detail">
      
      <section className="hotel-detail__gallery" data-testid="hotel-gallery">
        <div className="hotel-detail__main-img">
          <img src={hotel.images[activeImg]} alt={`${hotel.name} photo ${activeImg + 1}`} />
        </div>
        <div className="hotel-detail__thumbs">
          {hotel.images.map((img, i) => (
            <button
              key={i}
              className={`hotel-detail__thumb ${i === activeImg ? "active" : ""}`}
              onClick={() => setActiveImg(i)}
              data-testid={`gallery-thumb-${i}`}
            >
              <img src={img} alt={`Thumbnail ${i + 1}`} loading="lazy" />
            </button>
          ))}
        </div>
      </section>

      
      <section className="hotel-detail__info">
        <div className="hotel-detail__info-main">
          <div className="hotel-detail__name-block">
            <h1>{hotel.name}</h1>
            <div className="hotel-detail__meta">
              <StarRating rating={hotel.starRating} size={18} />
              <span className="hotel-detail__location"><MapPin size={16} aria-hidden="true" /> {hotel.city}, {hotel.country}</span>
            </div>
            {hotel.address && (
              <p className="hotel-detail__address" data-testid="hotel-address">{hotel.address}</p>
            )}
          </div>
          <div className="hotel-detail__overall-score" data-testid="overall-score">
            {hasRatings ? (
              <>
                <span className="hotel-detail__score">{overallRating}</span>
                <span className="hotel-detail__score-label">{overallLabel}</span>
                <span className="hotel-detail__review-count">{hotel.reviewCount} reviews</span>
              </>
            ) : (
              <>
                <span className="hotel-detail__score-label hotel-detail__score-label--empty">{overallLabel}</span>
                <span className="hotel-detail__review-count">0 reviews</span>
              </>
            )}
          </div>
        </div>

        <p className="hotel-detail__desc">{hotel.description}</p>

        <div className="hotel-detail__facilities" data-testid="hotel-facilities">
          {hotel.facilities.map((f) => (
            <span key={f.id} className="hotel-detail__facility-tag">
              {f.icon} {f.name}
            </span>
          ))}
        </div>
      </section>

      
      <section className="hotel-detail__section hotel-detail__ratings" data-testid="rating-breakdown">
        <h2>Rating Breakdown</h2>
        <div className="hotel-detail__rating-bars">
          {[
            { label: "Cleanliness", value: hotel.avgCleanliness },
            { label: "Comfort", value: hotel.avgComfort },
            { label: "Location", value: hotel.avgLocation },
            { label: "Service", value: hotel.avgService },
          ].map((r) => (
            <div key={r.label} className="hotel-detail__rating-row">
              <span className="hotel-detail__rating-label">{r.label}</span>
              <div className="hotel-detail__rating-bar-bg">
                <div
                  className="hotel-detail__rating-bar-fill"
                  style={{ width: `${(r.value / 5) * 100}%` }}
                />
              </div>
              <span className="hotel-detail__rating-value">{r.value.toFixed(1)}</span>
            </div>
          ))}
        </div>
      </section>

      
      <section className="hotel-detail__section" data-testid="hotel-reviews">
        <h2>What Guests Say ({reviewTotal})</h2>


        <div className="hotel-detail__review-form" data-testid="review-form">
          <div className="hotel-detail__review-cta">
            <p>Reviews can only be written for a completed stay you booked.</p>
            {authState.status === "authed" && authState.user?.role !== "admin" && (
              <Link to="/history" className="btn btn-gradient" data-testid="review-goto-history">
                <Star size={16} aria-hidden="true" /> Review a stay from your Booking History
              </Link>
            )}
            {authState.status !== "authed" && (
              <Link
                to={`/login?next=${encodeURIComponent("/history")}`}
                className="btn btn-gradient"
                data-testid="review-signin"
              >
                Sign in to review your stays
              </Link>
            )}
          </div>
        </div>

        {reviews.length === 0 && (
          <p className="hotel-detail__no-reviews">No reviews yet. Be the first!</p>
        )}
        <div className="hotel-detail__review-list">
          {reviews.map((r) => (
            <div key={r.id} className="hotel-detail__review">
              <div className="hotel-detail__review-header">


                <div className="hotel-detail__review-avatar" data-testid="review-avatar">
                  {!r.anonymous && r.authorAvatarUrl ? (
                    <img
                      src={r.authorAvatarUrl}
                      alt=""
                      className="hotel-detail__review-avatar-img"
                    />
                  ) : r.anonymous ? (
                    <User size={18} aria-hidden="true" />
                  ) : (
                    <span aria-hidden="true">{(r.authorLabel.trim()[0] || "?").toUpperCase()}</span>
                  )}
                </div>
                <div>
                  <span className="hotel-detail__review-author">{r.authorLabel}</span>
                  <span className="hotel-detail__review-date">{timeAgo(r.createdAt)}</span>
                </div>
                <div className="hotel-detail__review-score">
                  {((r.ratingCleanliness + r.ratingComfort + r.ratingLocation + r.ratingService) / 4).toFixed(1)}
                </div>
              </div>
              <p className="hotel-detail__review-comment">{r.comment}</p>
            </div>
          ))}
        </div>
      </section>

      
      <section className="hotel-detail__section" data-testid="hotel-rooms">
        <h2>Available Rooms</h2>

        <div className="hotel-detail__date-picker" data-testid="date-picker">
          <div className="field" style={{ flex: 1 }}>
            <label htmlFor="check-in">Check-in</label>
            <input
              id="check-in"
              type="date"
              value={checkIn}
              min={today}
              onChange={(e) => setCheckIn(e.target.value)}
              data-testid="check-in"
            />
          </div>
          <div className="field" style={{ flex: 1 }}>
            <label htmlFor="check-out">Check-out</label>
            

            <input
              id="check-out"
              type="date"
              value={checkOut}
              min={addDays(checkIn, 1)}
              onChange={(e) => setCheckOut(e.target.value)}
              data-testid="check-out"
            />
          </div>
          <div className="hotel-detail__stay-summary" data-testid="stay-summary">
            {dateError ? (
              <span className="hotel-detail__date-error" data-testid="date-error">{dateError}</span>
            ) : (
              <span><strong>{nights}</strong> night{nights === 1 ? "" : "s"}</span>
            )}
          </div>
        </div>

        {actionError && (
          <div className="banner banner-error" role="alert" data-testid="hotel-action-error">
            {actionError}
          </div>
        )}
        {actionSuccess && (
          <div className="banner banner-success" role="status" data-testid="hotel-action-success">
            {actionSuccess} <Link to="/cart">View cart <ArrowRight size={14} aria-hidden="true" /></Link>
          </div>
        )}
        <div className="hotel-detail__room-list">
          {rooms.map((rm) => {
            const isBusy = busyRoomId === rm.id;


            const avail = availability?.[rm.id];
            const knownUnavailable = avail !== undefined && avail === 0;
            const seatsLeft = avail ?? rm.totalRooms;
            const stayTotal = nights > 0 ? rm.basePrice * nights : rm.basePrice;


            const bookingBlocked = !!dateError || knownUnavailable;
            return (
              <div
                key={rm.id}
                className={`hotel-detail__room ${knownUnavailable ? "hotel-detail__room--unavailable" : ""}`}
                data-testid={`room-${rm.id}`}
                data-available={String(seatsLeft)}
              >
                <div className="hotel-detail__room-info">
                  <h3>{rm.name}</h3>
                  <div className="hotel-detail__room-details">
                    <span><User size={14} aria-hidden="true" /> Up to {rm.capacity} guests</span>
                    <span data-testid={`room-availability-${rm.id}`}>
                      {knownUnavailable
                        ? <><Ban size={14} aria-hidden="true" /> Sold out for these dates</>
                        : <><BedDouble size={14} aria-hidden="true" /> {seatsLeft} room{seatsLeft === 1 ? "" : "s"} left</>}
                    </span>
                  </div>
                  {rm.roomFacilities.length > 0 && (
                    <div className="hotel-detail__room-facilities" data-testid={`room-facilities-${rm.id}`}>
                      {rm.roomFacilities.map((f) => (
                        <span key={f} className="hotel-detail__room-facility-tag">{f}</span>
                      ))}
                    </div>
                  )}
                </div>
                <div className="hotel-detail__room-right">
                  <div className="hotel-detail__room-price">
                    <span className="hotel-detail__room-amount">{formatPrice(rm.basePrice)}</span>
                    <span className="hotel-detail__room-per">/night</span>
                  </div>
                  

                  {!dateError && (
                    <div className="hotel-detail__room-stay-total" data-testid={`room-stay-total-${rm.id}`}>
                      {nights} × {formatPrice(rm.basePrice)} ={" "}
                      <strong>{formatPrice(stayTotal)}</strong>
                    </div>
                  )}
                  <div className="hotel-detail__room-actions">
                    {isAdmin ? (
                      <span className="hotel-detail__admin-note" data-testid={`room-admin-note-${rm.id}`}>
                        Admin preview — customer booking actions are disabled.
                      </span>
                    ) : (
                      <>
                        <button
                          className="btn btn-secondary"
                          style={{ height: 36, fontSize: "0.8rem" }}
                          onClick={() => handleAddRoom(rm, false)}
                          disabled={isBusy || bookingBlocked}
                          title={dateError ? dateError : knownUnavailable ? "Sold out for these dates" : undefined}
                          data-testid={`room-cart-${rm.id}`}
                        >
                          {isBusy ? "…" : <><ShoppingCart size={14} aria-hidden="true" /> Cart</>}
                        </button>
                        <button
                          className="btn btn-gradient"
                          style={{ height: 36, fontSize: "0.8rem" }}
                          onClick={() => handleAddRoom(rm, true)}
                          disabled={isBusy || bookingBlocked}
                          title={dateError ? dateError : knownUnavailable ? "Sold out for these dates" : undefined}
                          data-testid={`room-book-${rm.id}`}
                        >
                          {isBusy ? "…" : "Book Now"}
                        </button>
                      </>
                    )}
                  </div>
                </div>
              </div>
            );
          })}
        </div>
      </section>
    </div>
  );
}
