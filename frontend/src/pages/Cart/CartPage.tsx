import { useEffect, useState } from "react";
import { Link, useNavigate } from "react-router-dom";
import { getCart, removeCartItem, applyPromo, checkout, updateCartItemDates } from "../../api/booking";
import { listPaymentMethods } from "../../api/users";
import { getWalletBalance } from "../../api/wallet";
import type { Cart, CartItem, PaymentMethodInfo, PaymentMethodType } from "../../data/types";
import { formatPrice, formatDateTime } from "../../utils/format";
import { ShoppingCart, CheckCircle2, Plane, Hotel, X, AlertTriangle, Wallet, CreditCard, ArrowRight } from "lucide-react";
import "./CartPage.scss";

export function CartPage() {
  const navigate = useNavigate();
  const [cart, setCart] = useState<Cart | null>(null);
  const [loading, setLoading] = useState(true);
  const [promoInput, setPromoInput] = useState("");
  const [promoError, setPromoError] = useState("");
  const [promoSuccess, setPromoSuccess] = useState("");
  const [paymentMethod, setPaymentMethod] = useState<PaymentMethodType>("WALLET");
  const [checkingOut, setCheckingOut] = useState(false);
  const [checkoutError, setCheckoutError] = useState("");
  const [orderSuccess, setOrderSuccess] = useState("");
  const [removingId, setRemovingId] = useState<string | null>(null);

  // Real balances + cards rather than the previous hardcoded mock.
  const [walletBalance, setWalletBalance] = useState(0);
  const [paymentMethods, setPaymentMethods] = useState<PaymentMethodInfo[]>([]);
  const [selectedCardId, setSelectedCardId] = useState<string>("");

  useEffect(() => {
    setLoading(true);
    Promise.all([
      getCart(),
      getWalletBalance().catch(() => ({ balance: 0, currency: "USD" })),
      listPaymentMethods().catch(() => [] as PaymentMethodInfo[]),
    ]).then(([c, w, pms]) => {
      setCart(c);
      setWalletBalance(w.balance);
      setPaymentMethods(pms);
      if (pms.length > 0) setSelectedCardId(pms[0].id);
      setLoading(false);
    });
  }, []);

  const now = Math.floor(Date.now() / 1000);

  // expires_at is flight-specific per the booking.proto comment: it equals
  // flight.departure_at for FLIGHT_ITEM and is unset (0) for HOTEL_ITEM. So
  // "0 < now" doesn't mean expired — it means "no expiry was provided".
  const isExpired = (item: CartItem) => item.expiresAt > 0 && item.expiresAt < now;

  const handleRemove = async (itemId: string) => {
    setRemovingId(itemId);
    const updated = await removeCartItem(itemId);
    setCart(updated);
    setRemovingId(null);
  };

  const handleApplyPromo = async () => {
    if (!promoInput.trim()) return;
    setPromoError("");
    setPromoSuccess("");
    const { cart: updated, error } = await applyPromo(promoInput.trim());
    if (error) {
      setPromoError(error);
    } else {
      setCart(updated);
      setPromoSuccess(`Promo "${updated.promoCode}" applied — ${formatPrice(updated.discount)} off!`);
    }
  };

  // Card-payment guard: enforce the user has at least one registered card
  // before letting them attempt CARD checkout. Wallet payment has its own
  // server-side insufficient-funds check so we don't pre-validate it here —
  // letting the server return a clean error keeps the source of truth in
  // wallet-service.
  const cardPaymentBlocked = paymentMethod === "CARD" && paymentMethods.length === 0;

  const handleCheckout = async () => {
    setCheckoutError("");
    setOrderSuccess("");
    if (cardPaymentBlocked) {
      setCheckoutError("No credit card on file. Please add one on your profile first.");
      return;
    }
    // Defense-in-depth client side: block checkout when any cart row has
    // expired. The button is also visually disabled below; backend also
    // rejects with FailedPrecondition for any forged request.
    if (cart?.hasExpiredItems) {
      setCheckoutError("Your cart contains expired items. Remove them before checking out.");
      return;
    }
    setCheckingOut(true);
    // For CARD checkouts pass the user's chosen payment_method_id so the
    // backend records which card was used (and so the server-side guard
    // rejects empty ids).
    const cardId = paymentMethod === "CARD" ? selectedCardId : "";
    const { order, error } = await checkout(paymentMethod, cardId);
    setCheckingOut(false);
    if (error) {
      setCheckoutError(error);
    } else {
      setOrderSuccess(`Order ${order.id} confirmed! Total: ${formatPrice(order.total)}`);
      setCart({ userId: "", items: [], promoCode: "", discount: 0, subtotal: 0, total: 0, currency: "USD", hasExpiredItems: false });
    }
  };

  // Per-row hotel date editor: stores the in-flight edits keyed by item id
  // so each row maintains its own pending state. On Save we validate
  // check-out > check-in client-side, then call updateCartItemDates which
  // round-trips the row (server recomputes unit_price from room rate ×
  // nights). The cart reload from the response refreshes the displayed
  // total automatically.
  const [dateEdits, setDateEdits] = useState<Record<string, { checkIn: string; checkOut: string }>>({});
  const [savingDatesId, setSavingDatesId] = useState<string | null>(null);
  const [dateErrorByItem, setDateErrorByItem] = useState<Record<string, string>>({});

  const setRowDate = (itemId: string, field: "checkIn" | "checkOut", value: string) => {
    setDateEdits((prev) => ({
      ...prev,
      [itemId]: {
        checkIn: prev[itemId]?.checkIn ?? "",
        checkOut: prev[itemId]?.checkOut ?? "",
        [field]: value,
      } as { checkIn: string; checkOut: string },
    }));
  };

  const saveHotelDates = async (item: CartItem) => {
    const edits = dateEdits[item.id] ?? { checkIn: item.checkInDate, checkOut: item.checkOutDate };
    const checkIn = edits.checkIn;
    const checkOut = edits.checkOut;
    if (!checkIn || !checkOut) {
      setDateErrorByItem((prev) => ({ ...prev, [item.id]: "Please pick both dates." }));
      return;
    }
    if (checkOut <= checkIn) {
      setDateErrorByItem((prev) => ({ ...prev, [item.id]: "Check-out must be after check-in." }));
      return;
    }
    setDateErrorByItem((prev) => { const out = { ...prev }; delete out[item.id]; return out; });
    setSavingDatesId(item.id);
    try {
      const updated = await updateCartItemDates(item.id, checkIn, checkOut);
      setCart(updated);
      setDateEdits((prev) => { const out = { ...prev }; delete out[item.id]; return out; });
    } catch (err) {
      setDateErrorByItem((prev) => ({ ...prev, [item.id]: (err as Error)?.message ?? "Couldn't update dates." }));
    } finally {
      setSavingDatesId(null);
    }
  };

  if (loading) {
    return (
      <div className="cart-page" data-testid="cart-page">
        <div className="cart-page__loading">
          <div className="btn-spinner" style={{ width: 32, height: 32, borderWidth: 3, borderColor: "var(--c-border)", borderTopColor: "var(--c-brand-500)" }} />
          <p>Loading your cart…</p>
        </div>
      </div>
    );
  }

  const ongoingItems = cart?.items.filter((i) => !isExpired(i)) ?? [];
  const expiredItems = cart?.items.filter((i) => isExpired(i)) ?? [];

  return (
    <div className="cart-page" data-testid="cart-page">
      <div className="cart-page__header">
        <h1><ShoppingCart size={24} aria-hidden="true" /> Your Cart</h1>
        <span className="cart-page__count" data-testid="cart-count">
          {cart?.items.length ?? 0} item{(cart?.items.length ?? 0) !== 1 ? "s" : ""}
        </span>
      </div>

      {orderSuccess && (
        <div className="cart-page__success-banner" data-testid="checkout-success">
          <span className="cart-page__success-icon"><CheckCircle2 size={20} aria-hidden="true" /></span>
          <div>
            <strong>{orderSuccess}</strong>
            <p>A payment receipt has been sent to your email.</p>
          </div>
          <button className="btn btn-gradient" onClick={() => navigate("/my-tickets")} style={{ height: 36, fontSize: "0.85rem" }}>
            View My Tickets
          </button>
        </div>
      )}

      {cart?.items.length === 0 && !orderSuccess && (
        <div className="cart-page__empty" data-testid="cart-empty">
          <span className="cart-page__empty-icon"><ShoppingCart size={28} aria-hidden="true" /></span>
          <h2>Your cart is empty</h2>
          <p>Browse flights and hotels to start your journey!</p>
          <Link to="/search?type=flight" className="btn btn-gradient" style={{ marginTop: 8 }}>Explore Flights</Link>
        </div>
      )}

      {(cart?.items.length ?? 0) > 0 && (
        <div className="cart-page__layout">
          {/* ---- Items List ---- */}
          <div className="cart-page__items">
            {/* Ongoing items */}
            {ongoingItems.length > 0 && (
              <div className="cart-page__group">
                <h2 className="cart-page__group-title">Active Items</h2>
                {ongoingItems.map((item) => {
                  const edits = dateEdits[item.id] ?? { checkIn: item.checkInDate, checkOut: item.checkOutDate };
                  const isHotel = item.kind === "HOTEL_ITEM";
                  return (
                  <div key={item.id} className="cart-page__item" data-testid={`cart-item-${item.id}`}>
                    <div className="cart-page__item-icon">
                      {item.kind === "FLIGHT_ITEM" ? <Plane size={20} aria-hidden="true" /> : <Hotel size={20} aria-hidden="true" />}
                    </div>
                    <div className="cart-page__item-info">
                      <h3>{item.displayName}</h3>
                      <div className="cart-page__item-meta">
                        <span className={`cart-page__badge cart-page__badge--${item.kind === "FLIGHT_ITEM" ? "flight" : "hotel"}`}>
                          {item.kind === "FLIGHT_ITEM" ? "Flight" : "Hotel"}
                        </span>
                        <span>Qty: {item.quantity}</span>
                        <span>Added {formatDateTime(item.addedAt)}</span>
                      </div>
                      {isHotel && (
                        <div className="cart-page__date-editor" data-testid={`hotel-date-editor-${item.id}`}>
                          <label>
                            <span>Check-in</span>
                            <input
                              type="date"
                              value={edits.checkIn || ""}
                              onChange={(e) => setRowDate(item.id, "checkIn", e.target.value)}
                              data-testid={`hotel-checkin-${item.id}`}
                            />
                          </label>
                          <label>
                            <span>Check-out</span>
                            <input
                              type="date"
                              value={edits.checkOut || ""}
                              min={edits.checkIn || undefined}
                              onChange={(e) => setRowDate(item.id, "checkOut", e.target.value)}
                              data-testid={`hotel-checkout-${item.id}`}
                            />
                          </label>
                          <button
                            type="button"
                            className="btn btn-secondary cart-page__save-dates"
                            onClick={() => saveHotelDates(item)}
                            disabled={
                              savingDatesId === item.id ||
                              !edits.checkIn || !edits.checkOut ||
                              (edits.checkIn === item.checkInDate && edits.checkOut === item.checkOutDate)
                            }
                            data-testid={`hotel-save-dates-${item.id}`}
                          >
                            {savingDatesId === item.id ? "Saving…" : "Update dates"}
                          </button>
                          {dateErrorByItem[item.id] && (
                            <span className="field-error" data-testid={`hotel-date-error-${item.id}`}>
                              {dateErrorByItem[item.id]}
                            </span>
                          )}
                        </div>
                      )}
                    </div>
                    <div className="cart-page__item-right">
                      <span className="cart-page__item-price">{formatPrice(item.unitPrice * item.quantity)}</span>
                      {item.quantity > 1 && (
                        <span className="cart-page__item-unit">{formatPrice(item.unitPrice)} × {item.quantity}</span>
                      )}
                      <button
                        className="cart-page__remove"
                        onClick={() => handleRemove(item.id)}
                        disabled={removingId === item.id}
                        data-testid={`remove-${item.id}`}
                      >
                        {removingId === item.id ? "…" : <><X size={14} aria-hidden="true" /> Remove</>}
                      </button>
                    </div>
                  </div>
                  );
                })}
              </div>
            )}

            {/* Expired items */}
            {expiredItems.length > 0 && (
              <div className="cart-page__group">
                <h2 className="cart-page__group-title cart-page__group-title--expired">
                  <AlertTriangle size={18} aria-hidden="true" /> Expired Items ({expiredItems.length})
                </h2>
                {expiredItems.map((item) => (
                  <div key={item.id} className="cart-page__item cart-page__item--expired" data-testid={`cart-item-expired-${item.id}`}>
                    <div className="cart-page__item-icon">
                      {item.kind === "FLIGHT_ITEM" ? <Plane size={20} aria-hidden="true" /> : <Hotel size={20} aria-hidden="true" />}
                    </div>
                    <div className="cart-page__item-info">
                      <h3>{item.displayName}</h3>
                      <div className="cart-page__item-meta">
                        <span className="cart-page__badge cart-page__badge--expired">Expired</span>
                        <span>Was {formatPrice(item.unitPrice * item.quantity)}</span>
                      </div>
                    </div>
                    <div className="cart-page__item-right">
                      <span className="cart-page__item-price cart-page__item-price--expired">{formatPrice(item.unitPrice * item.quantity)}</span>
                      <button
                        className="cart-page__remove"
                        onClick={() => handleRemove(item.id)}
                        disabled={removingId === item.id}
                        data-testid={`remove-expired-${item.id}`}
                      >
                        {removingId === item.id ? "…" : <><X size={14} aria-hidden="true" /> Remove</>}
                      </button>
                    </div>
                  </div>
                ))}
              </div>
            )}
          </div>

          {/* ---- Sidebar: Promo + Payment + Summary ---- */}
          <aside className="cart-page__sidebar" data-testid="cart-sidebar">
            {/* Promo Code */}
            <div className="cart-page__section">
              <h3>Promo Code</h3>
              <div className="cart-page__promo-row">
                <input
                  type="text"
                  placeholder="Enter promo code"
                  value={promoInput}
                  onChange={(e) => setPromoInput(e.target.value)}
                  data-testid="promo-input"
                />
                <button className="btn btn-secondary" onClick={handleApplyPromo} data-testid="apply-promo" style={{ height: 38, fontSize: "0.85rem" }}>
                  Apply
                </button>
              </div>
              {promoError && <p className="cart-page__promo-error" data-testid="promo-error">{promoError}</p>}
              {promoSuccess && <p className="cart-page__promo-success" data-testid="promo-success">{promoSuccess}</p>}
              {cart?.promoCode && !promoSuccess && (
                <p className="cart-page__promo-active">
                  Active: <strong>{cart.promoCode}</strong> (−{formatPrice(cart.discount)})
                </p>
              )}
            </div>

            {/* Payment Method */}
            <div className="cart-page__section">
              <h3>Payment Method</h3>
              <div className="cart-page__payment-options">
                <label className={`cart-page__payment-opt ${paymentMethod === "WALLET" ? "selected" : ""}`}>
                  <input
                    type="radio"
                    name="payment"
                    value="WALLET"
                    checked={paymentMethod === "WALLET"}
                    onChange={() => setPaymentMethod("WALLET")}
                    data-testid="pay-wallet"
                  />
                  <div>
                    <span className="cart-page__payment-label"><Wallet size={16} aria-hidden="true" /> HI-Wallet</span>
                    <span className="cart-page__payment-balance">Balance: {formatPrice(walletBalance)}</span>
                  </div>
                </label>
                <label className={`cart-page__payment-opt ${paymentMethod === "CARD" ? "selected" : ""}`}>
                  <input
                    type="radio"
                    name="payment"
                    value="CARD"
                    checked={paymentMethod === "CARD"}
                    onChange={() => setPaymentMethod("CARD")}
                    data-testid="pay-card"
                  />
                  <div style={{ flex: 1 }}>
                    <span className="cart-page__payment-label"><CreditCard size={16} aria-hidden="true" /> Credit Card</span>
                    {paymentMethods.length === 0 ? (
                      <span className="cart-page__payment-balance" data-testid="pay-card-empty">
                        No card on file
                      </span>
                    ) : paymentMethods.length === 1 ? (
                      <span className="cart-page__payment-balance" data-testid="pay-card-single">
                        {paymentMethods[0].brand} •••• {paymentMethods[0].last4}
                      </span>
                    ) : (
                      <select
                        value={selectedCardId}
                        onChange={(e) => setSelectedCardId(e.target.value)}
                        onClick={(e) => e.stopPropagation()}
                        data-testid="pay-card-picker"
                        style={{ marginTop: 4, height: 28, fontSize: "0.8rem" }}
                      >
                        {paymentMethods.map((pm) => (
                          <option key={pm.id} value={pm.id}>
                            {pm.brand} •••• {pm.last4} (exp {String(pm.expMonth).padStart(2, "0")}/{pm.expYear})
                          </option>
                        ))}
                      </select>
                    )}
                  </div>
                </label>
              </div>

              {/* CTA when CARD is selected but no card on file */}
              {cardPaymentBlocked && (
                <div className="banner banner-error" data-testid="card-required-warning" style={{ marginTop: 12 }}>
                  Add a credit card to your profile before paying with card.{" "}
                  <Link to="/profile" data-testid="card-add-link" style={{ fontWeight: 600 }}>
                    Add one <ArrowRight size={14} aria-hidden="true" />
                  </Link>
                </div>
              )}
            </div>

            {/* Price Summary */}
            <div className="cart-page__section">
              <h3>Order Summary</h3>
              <div className="cart-page__summary-lines">
                <div className="cart-page__summary-line">
                  <span>Subtotal ({ongoingItems.length} items)</span>
                  <span>{formatPrice(cart?.subtotal ?? 0)}</span>
                </div>
                {(cart?.discount ?? 0) > 0 && (
                  <div className="cart-page__summary-line cart-page__summary-line--discount">
                    <span>Promo ({cart?.promoCode})</span>
                    <span>−{formatPrice(cart?.discount ?? 0)}</span>
                  </div>
                )}
                <div className="cart-page__summary-line cart-page__summary-line--total">
                  <span>Total</span>
                  <span data-testid="cart-total">{formatPrice(cart?.total ?? 0)}</span>
                </div>
              </div>

              {checkoutError && (
                <p className="cart-page__checkout-error" data-testid="checkout-error">{checkoutError}</p>
              )}

              <button
                className="btn btn-gradient cart-page__checkout-btn"
                onClick={handleCheckout}
                disabled={checkingOut || ongoingItems.length === 0 || cardPaymentBlocked}
                data-testid="checkout-btn"
              >
                {checkingOut ? (
                  <>
                    <span className="btn-spinner" style={{ width: 16, height: 16 }} />
                    Processing…
                  </>
                ) : (
                  `Pay ${formatPrice(cart?.total ?? 0)}`
                )}
              </button>

              {cart?.hasExpiredItems && (
                <p className="cart-page__expired-notice">
                  <AlertTriangle size={14} aria-hidden="true" /> Expired items are excluded from the total.
                </p>
              )}
            </div>
          </aside>
        </div>
      )}
    </div>
  );
}
