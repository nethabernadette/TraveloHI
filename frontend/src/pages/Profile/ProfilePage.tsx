import { useEffect, useMemo, useRef, useState } from "react";
import { useNavigate } from "react-router-dom";
import { User, Camera, Pencil, CheckCircle2, Check, X, Wallet, CreditCard, Circle, Gem, Landmark, LogOut } from "lucide-react";
import {
  getProfile, updateProfile, updateAvatar,
  listPaymentMethods, addPaymentMethod, removePaymentMethod,
  listBankAccounts, addBankAccount, removeBankAccount,
  type BankAccountInfo,
} from "../../api/users";
import { getWalletBalance, redeemCoupon } from "../../api/wallet";
import { useAuth } from "../../contexts/AuthContext";
import type { UserProfile, PaymentMethodInfo } from "../../data/types";
import { isValidName, isValidPhone, isValidCardNumber, isValidCardExpiry, isValidCVV } from "../../utils/validators";
import { formatPrice } from "../../utils/format";
import "./ProfilePage.scss";

const MAX_AVATAR_BYTES = 2 * 1024 * 1024;
const ALLOWED_AVATAR_TYPES = ["image/png", "image/jpeg", "image/webp"];

export function ProfilePage() {
  const { logout } = useAuth();
  const navigate = useNavigate();
  const [profile, setProfile] = useState<UserProfile | null>(null);
  const [payments, setPayments] = useState<PaymentMethodInfo[]>([]);
  const [banks, setBanks] = useState<BankAccountInfo[]>([]);
  const [loading, setLoading] = useState(true);
  const [editing, setEditing] = useState(false);
  const [form, setForm] = useState<Partial<UserProfile>>({});
  const [saving, setSaving] = useState(false);
  const [saveMsg, setSaveMsg] = useState("");
  const [saveErr, setSaveErr] = useState("");

  // Avatar upload
  const avatarInputRef = useRef<HTMLInputElement>(null);
  const [uploadingAvatar, setUploadingAvatar] = useState(false);
  const [avatarError, setAvatarError] = useState<string | null>(null);

  // Add card form
  const [showAddCard, setShowAddCard] = useState(false);
  const [cardForm, setCardForm] = useState({ cardNumber: "", holderName: "", expMonth: 1, expYear: 2027, cvv: "" });
  const [addingCard, setAddingCard] = useState(false);
  const [cardErr, setCardErr] = useState("");

  // Add bank form
  const [showAddBank, setShowAddBank] = useState(false);
  const [bankForm, setBankForm] = useState({ bankName: "", holderName: "", accountNumber: "" });
  const [addingBank, setAddingBank] = useState(false);
  const [bankErr, setBankErr] = useState("");

  // HI-Wallet balance + coupon redeem.
  const [walletBalance, setWalletBalance] = useState<number | null>(null);
  const [couponCode, setCouponCode] = useState("");
  const [redeeming, setRedeeming] = useState(false);
  const [couponErr, setCouponErr] = useState("");
  const [couponMsg, setCouponMsg] = useState("");

  useEffect(() => {
    Promise.all([
      getProfile(),
      listPaymentMethods(),
      listBankAccounts().catch(() => []),
      getWalletBalance().catch(() => null),
    ]).then(([p, pm, ba, wallet]) => {
      setProfile(p);
      setForm(p);
      setPayments(pm);
      setBanks(ba);
      if (wallet) setWalletBalance(wallet.balance);
      setLoading(false);
    });
  }, []);

  const handleRedeemCoupon = async () => {
    if (redeeming) return;
    setCouponErr("");
    setCouponMsg("");
    const code = couponCode.trim();
    if (!code) {
      setCouponErr("Enter a coupon code.");
      return;
    }
    setRedeeming(true);
    try {
      const { amount } = await redeemCoupon(code);
      // Refetch the authoritative balance from the server so the displayed
      // number always matches the wallet ledger.
      const wallet = await getWalletBalance().catch(() => null);
      if (wallet) setWalletBalance(wallet.balance);
      setCouponMsg(`Added ${formatPrice(amount)} to your HI-Wallet.`);
      setCouponCode("");
    } catch (err) {
      setCouponErr((err as Error).message);
    } finally {
      setRedeeming(false);
    }
  };

  // Per-field validation for the edit form. The memoized derivation runs
  // on every render but is cheap, and the React.memo-style equality on
  // primitive form fields means the Save button only re-evaluates its
  // disabled state when the relevant input changes.
  const editErrors = useMemo(() => ({
    firstName:
      !form.firstName?.trim() ? "First name is required"
      : !isValidName(form.firstName) ? "At least 6 letters, alphabetic only — no numbers or symbols"
      : null,
    lastName:
      !form.lastName?.trim() ? "Last name is required"
      : !isValidName(form.lastName) ? "At least 6 letters, alphabetic only — no numbers or symbols"
      : null,
    phone:
      form.phone && form.phone.trim() && !isValidPhone(form.phone) ? "8–15 digits; spaces, dashes, parentheses, and a leading + are allowed"
      : null,
  }), [form.firstName, form.lastName, form.phone]);
  const hasEditErrors = Object.values(editErrors).some(Boolean);

  const handleSave = async () => {
    setSaveErr("");
    if (hasEditErrors) {
      setSaveErr("Please fix the highlighted fields before saving.");
      return;
    }
    setSaving(true);
    try {
      const updated = await updateProfile(form);
      setProfile(updated);
      setEditing(false);
      setSaveMsg("Profile updated successfully!");
      setTimeout(() => setSaveMsg(""), 3000);
    } catch (err) {
      setSaveErr((err as Error).message || "Update failed");
    } finally {
      setSaving(false);
    }
  };

  // Validation for the Add Card form. Luhn-checks the number, range-checks
  // month/year against the current month, and ensures CVV is 3-4 digits.
  // The CVV input is type="password" so it's never displayed in plain text
  // and the backend never returns it (only brand + last4 + holder), so it
  // can't leak after submit.
  const cardErrors = useMemo(() => ({
    cardNumber:
      !cardForm.cardNumber.trim() ? "Card number is required"
      : !isValidCardNumber(cardForm.cardNumber) ? "Enter a valid 13–19 digit card number"
      : null,
    holderName: !cardForm.holderName.trim() ? "Cardholder name is required" : null,
    expiry:
      !isValidCardExpiry(cardForm.expMonth, cardForm.expYear) ? "Card is expired or expiry date is invalid"
      : null,
    cvv:
      !cardForm.cvv ? "CVV is required"
      : !isValidCVV(cardForm.cvv) ? "CVV must be 3 or 4 digits"
      : null,
  }), [cardForm.cardNumber, cardForm.holderName, cardForm.expMonth, cardForm.expYear, cardForm.cvv]);
  const hasCardErrors = Object.values(cardErrors).some(Boolean);

  // Validation for the Add Bank form. Backend masks to last4 before
  // persistence so we just sanity-check the input shape here.
  const bankErrors = useMemo(() => ({
    bankName: !bankForm.bankName.trim() ? "Bank name is required" : null,
    holderName: !bankForm.holderName.trim() ? "Holder name is required" : null,
    accountNumber:
      !bankForm.accountNumber ? "Account number is required"
      : bankForm.accountNumber.length < 6 ? "Account number is too short (min 6 digits)"
      : bankForm.accountNumber.length > 24 ? "Account number is too long (max 24 digits)"
      : null,
  }), [bankForm.bankName, bankForm.holderName, bankForm.accountNumber]);
  const hasBankErrors = Object.values(bankErrors).some(Boolean);

  const handleAddBank = async () => {
    setBankErr("");
    if (hasBankErrors) {
      setBankErr("Please fix the highlighted fields before adding.");
      return;
    }
    setAddingBank(true);
    try {
      const b = await addBankAccount(bankForm);
      setBanks((prev) => [...prev, b]);
      setBankForm({ bankName: "", holderName: "", accountNumber: "" });
      setShowAddBank(false);
    } catch (err) {
      setBankErr((err as Error).message || "Could not add bank account");
    } finally {
      setAddingBank(false);
    }
  };

  const handleRemoveBank = async (id: string) => {
    await removeBankAccount(id);
    setBanks((prev) => prev.filter((b) => b.id !== id));
  };

  const handleLogout = async () => {
    try { await logout(); } catch { /* tokens already gone is OK */ }
    navigate("/login", { replace: true });
  };

  const handleAddCard = async () => {
    setCardErr("");
    if (hasCardErrors) {
      setCardErr("Please fix the highlighted fields before adding.");
      return;
    }
    setAddingCard(true);
    try {
      // The CVV is part of the in-memory cardForm and flows to the server
      // for the (mocked) PSP tokenization step. The backend response only
      // carries brand + last4 + holder + exp — CVV never makes it back, so
      // we additionally null out the local form on success to be sure the
      // value can't be re-rendered later from stale state.
      const pm = await addPaymentMethod(cardForm);
      setPayments((prev) => [...prev, pm]);
      setShowAddCard(false);
      setCardForm({ cardNumber: "", holderName: "", expMonth: 1, expYear: 2027, cvv: "" });
    } catch (err) {
      setCardErr((err as Error).message || "Could not add card");
    } finally {
      setAddingCard(false);
    }
  };

  const handleRemoveCard = async (id: string) => {
    await removePaymentMethod(id);
    setPayments((prev) => prev.filter((p) => p.id !== id));
  };

  // Avatar upload — picks a file, reads as data URL, posts inline to
  // UpdateProfile. The server decodes + writes the bytes, then returns the
  // refreshed profile carrying the new public avatar_url which we render.
  const handleAvatarChange = async (e: React.ChangeEvent<HTMLInputElement>) => {
    setAvatarError(null);
    const f = e.target.files?.[0];
    if (!f) return;
    if (!ALLOWED_AVATAR_TYPES.includes(f.type)) {
      setAvatarError("Profile picture must be a PNG, JPEG, or WebP image.");
      e.target.value = "";
      return;
    }
    if (f.size > MAX_AVATAR_BYTES) {
      setAvatarError("Profile picture must be 2 MB or smaller.");
      e.target.value = "";
      return;
    }
    const dataURL = await new Promise<string>((resolve, reject) => {
      const reader = new FileReader();
      reader.onload = () => resolve(typeof reader.result === "string" ? reader.result : "");
      reader.onerror = () => reject(new Error("Couldn't read the selected file."));
      reader.readAsDataURL(f);
    }).catch((err) => {
      setAvatarError((err as Error).message);
      return "";
    });
    if (!dataURL) return;
    setUploadingAvatar(true);
    try {
      const updated = await updateAvatar(dataURL);
      setProfile(updated);
      setForm((cur) => ({ ...cur, avatarSrc: updated.avatarSrc }));
      setSaveMsg("Profile picture updated!");
      setTimeout(() => setSaveMsg(""), 3000);
    } catch (err) {
      setAvatarError((err as Error).message);
    } finally {
      setUploadingAvatar(false);
      if (avatarInputRef.current) avatarInputRef.current.value = "";
    }
  };

  const handleNewsletterToggle = async () => {
    if (!profile) return;
    const updated = await updateProfile({ subscribedToNewsletter: !profile.subscribedToNewsletter });
    setProfile(updated);
    setForm((f) => ({ ...f, subscribedToNewsletter: updated.subscribedToNewsletter }));
  };

  if (loading) {
    return (
      <div className="profile-page" data-testid="profile-page">
        <div className="profile-page__loading">Loading profile…</div>
      </div>
    );
  }

  return (
    <div className="profile-page" data-testid="profile-page">
      <h1><User size={24} aria-hidden="true" /> My Profile</h1>

      {saveMsg && <div className="profile-page__toast" data-testid="save-toast">{saveMsg}</div>}

      {/* Profile info card */}
      <div className="profile-page__card">
        <div className="profile-page__card-header">
          <div
            className="profile-page__avatar"
            style={
              profile?.avatarSrc
                ? {
                    backgroundImage: `url("${profile.avatarSrc}")`,
                    backgroundSize: "cover",
                    backgroundPosition: "center",
                    color: "transparent",
                  }
                : undefined
            }
            data-testid="profile-avatar"
          >
            {!profile?.avatarSrc && (
              <>
                {profile?.firstName?.charAt(0)}{profile?.lastName?.charAt(0)}
              </>
            )}
          </div>
          <div style={{ flex: 1 }}>
            <h2>{profile?.firstName} {profile?.lastName}</h2>
            <p className="profile-page__email">{profile?.email}</p>
            <div style={{ marginTop: 8, display: "flex", alignItems: "center", gap: 8, flexWrap: "wrap" }}>
              <button
                type="button"
                className="btn btn-secondary"
                style={{ fontSize: "var(--fs-sm)", height: 32, padding: "0 12px" }}
                onClick={() => avatarInputRef.current?.click()}
                disabled={uploadingAvatar}
                data-testid="change-avatar"
              >
                {uploadingAvatar ? "Uploading…" : <><Camera size={16} aria-hidden="true" /> Change photo</>}
              </button>
              <input
                ref={avatarInputRef}
                type="file"
                accept="image/png,image/jpeg,image/webp"
                onChange={handleAvatarChange}
                style={{ display: "none" }}
                data-testid="avatar-file-input"
              />
              {avatarError && (
                <span className="field-error" data-testid="avatar-error">{avatarError}</span>
              )}
            </div>
          </div>
          <button className="btn btn-secondary profile-page__edit-btn" onClick={() => setEditing(!editing)} data-testid="edit-toggle">
            {editing ? "Cancel" : <><Pencil size={16} aria-hidden="true" /> Edit</>}
          </button>
        </div>

        {!editing ? (
          <div className="profile-page__fields" data-testid="profile-view">
            <div className="profile-page__field"><label>First Name</label><span>{profile?.firstName}</span></div>
            <div className="profile-page__field"><label>Last Name</label><span>{profile?.lastName}</span></div>
            <div className="profile-page__field"><label>Email</label><span>{profile?.email}</span></div>
            <div className="profile-page__field"><label>Phone</label><span>{profile?.phone || "—"}</span></div>
            <div className="profile-page__field"><label>Date of Birth</label><span>{profile?.dob || "—"}</span></div>
            <div className="profile-page__field"><label>Gender</label><span>{profile?.gender || "—"}</span></div>
            <div className="profile-page__field profile-page__field--full"><label>Address</label><span>{profile?.address || "—"}</span></div>
            <div className="profile-page__field">
              <label>Newsletter</label>
              <span>
                <button className={`profile-page__toggle ${profile?.subscribedToNewsletter ? "active" : ""}`} onClick={handleNewsletterToggle} data-testid="newsletter-toggle">
                  {profile?.subscribedToNewsletter ? <><CheckCircle2 size={16} aria-hidden="true" /> Subscribed</> : <><X size={16} aria-hidden="true" /> Not subscribed</>}
                </button>
              </span>
            </div>
          </div>
        ) : (
          <div className="profile-page__edit-form" data-testid="profile-edit">
            <div className="profile-page__form-row">
              <div className="profile-page__form-group">
                <label>First Name</label>
                <input
                  value={form.firstName ?? ""}
                  onChange={(e) => setForm({ ...form, firstName: e.target.value })}
                  aria-invalid={editErrors.firstName ? "true" : undefined}
                  data-testid="edit-firstName"
                />
                {editErrors.firstName && (
                  <span className="profile-page__field-error" data-testid="edit-firstName-error">{editErrors.firstName}</span>
                )}
              </div>
              <div className="profile-page__form-group">
                <label>Last Name</label>
                <input
                  value={form.lastName ?? ""}
                  onChange={(e) => setForm({ ...form, lastName: e.target.value })}
                  aria-invalid={editErrors.lastName ? "true" : undefined}
                  data-testid="edit-lastName"
                />
                {editErrors.lastName && (
                  <span className="profile-page__field-error" data-testid="edit-lastName-error">{editErrors.lastName}</span>
                )}
              </div>
            </div>
            <div className="profile-page__form-group">
              <label>Phone</label>
              <input
                value={form.phone ?? ""}
                onChange={(e) => setForm({ ...form, phone: e.target.value })}
                aria-invalid={editErrors.phone ? "true" : undefined}
                placeholder="+62 812 3456 7890"
                data-testid="edit-phone"
              />
              {editErrors.phone && (
                <span className="profile-page__field-error" data-testid="edit-phone-error">{editErrors.phone}</span>
              )}
            </div>
            <div className="profile-page__form-group"><label>Address</label><textarea value={form.address ?? ""} onChange={(e) => setForm({ ...form, address: e.target.value })} rows={2} data-testid="edit-address" /></div>
            <button className="btn btn-gradient" onClick={handleSave} disabled={saving || hasEditErrors} data-testid="save-profile">
              {saving ? "Saving…" : "Save Changes"}
            </button>
          </div>
        )}
      </div>

      {/* HI-Wallet + coupon redeem */}
      <div className="profile-page__card" data-testid="wallet-section">
        <div className="profile-page__section-header">
          <h2><Wallet size={20} aria-hidden="true" /> HI-Wallet</h2>
          {walletBalance !== null && (
            <span className="profile-page__wallet-balance" data-testid="wallet-balance">
              {formatPrice(walletBalance)}
            </span>
          )}
        </div>
        <p className="profile-page__wallet-hint">
          Redeem a coupon code to top up your HI-Wallet balance. (This is
          different from a cart promo code, which discounts a checkout.)
        </p>
        <div className="profile-page__coupon-row">
          <input
            type="text"
            placeholder="Coupon code (e.g. WELCOME50)"
            value={couponCode}
            onChange={(e) => { setCouponCode(e.target.value.toUpperCase()); setCouponErr(""); setCouponMsg(""); }}
            onKeyDown={(e) => { if (e.key === "Enter") handleRedeemCoupon(); }}
            data-testid="coupon-input"
            aria-label="Coupon code"
          />
          <button
            type="button"
            className="btn btn-gradient"
            onClick={handleRedeemCoupon}
            disabled={redeeming || !couponCode.trim()}
            data-testid="redeem-coupon"
          >
            {redeeming ? "Redeeming…" : "Redeem"}
          </button>
        </div>
        {couponErr && <span className="profile-page__field-error" role="alert" data-testid="coupon-error">{couponErr}</span>}
        {couponMsg && <span className="profile-page__field-success" role="status" data-testid="coupon-success"><Check size={14} aria-hidden="true" /> {couponMsg}</span>}
      </div>

      {/* Payment Methods */}
      <div className="profile-page__card" data-testid="payment-section">
        <div className="profile-page__section-header">
          <h2><CreditCard size={20} aria-hidden="true" /> Payment Methods</h2>
          <button className="btn btn-secondary" onClick={() => setShowAddCard(!showAddCard)} data-testid="add-card-toggle">
            {showAddCard ? "Cancel" : "+ Add Card"}
          </button>
        </div>

        {showAddCard && (
          <div className="profile-page__add-card" data-testid="add-card-form">
            <div className="profile-page__form-row">
              <div className="profile-page__form-group">
                <label>Card Number</label>
                <input
                  placeholder="4242 4242 4242 4242"
                  inputMode="numeric"
                  value={cardForm.cardNumber}
                  onChange={(e) => setCardForm({ ...cardForm, cardNumber: e.target.value })}
                  aria-invalid={cardErrors.cardNumber ? "true" : undefined}
                  data-testid="card-number"
                />
                {cardErrors.cardNumber && (
                  <span className="profile-page__field-error" data-testid="card-number-error">{cardErrors.cardNumber}</span>
                )}
              </div>
              <div className="profile-page__form-group">
                <label>CVV</label>
                <input
                  placeholder="123"
                  type="password"
                  inputMode="numeric"
                  maxLength={4}
                  autoComplete="off"
                  value={cardForm.cvv}
                  onChange={(e) => setCardForm({ ...cardForm, cvv: e.target.value })}
                  aria-invalid={cardErrors.cvv ? "true" : undefined}
                  data-testid="card-cvv"
                />
                {cardErrors.cvv && (
                  <span className="profile-page__field-error" data-testid="card-cvv-error">{cardErrors.cvv}</span>
                )}
              </div>
            </div>
            <div className="profile-page__form-row">
              <div className="profile-page__form-group">
                <label>Holder Name</label>
                <input
                  placeholder="John Doe"
                  value={cardForm.holderName}
                  onChange={(e) => setCardForm({ ...cardForm, holderName: e.target.value })}
                  aria-invalid={cardErrors.holderName ? "true" : undefined}
                  data-testid="card-holder"
                />
                {cardErrors.holderName && (
                  <span className="profile-page__field-error" data-testid="card-holder-error">{cardErrors.holderName}</span>
                )}
              </div>
              <div className="profile-page__form-group"><label>Exp Month</label><input type="number" min={1} max={12} value={cardForm.expMonth} onChange={(e) => setCardForm({ ...cardForm, expMonth: +e.target.value })} aria-invalid={cardErrors.expiry ? "true" : undefined} /></div>
              <div className="profile-page__form-group"><label>Exp Year</label><input type="number" min={new Date().getFullYear()} max={new Date().getFullYear() + 20} value={cardForm.expYear} onChange={(e) => setCardForm({ ...cardForm, expYear: +e.target.value })} aria-invalid={cardErrors.expiry ? "true" : undefined} /></div>
            </div>
            {cardErrors.expiry && (
              <span className="profile-page__field-error" data-testid="card-expiry-error">{cardErrors.expiry}</span>
            )}
            <button className="btn btn-gradient" onClick={handleAddCard} disabled={addingCard || hasCardErrors} data-testid="submit-card">
              {addingCard ? "Adding…" : "Add Card"}
            </button>
            {cardErr && <div className="banner banner-error" data-testid="card-error">{cardErr}</div>}
          </div>
        )}

        <div className="profile-page__cards-list">
          {payments.map((pm) => (
            <div key={pm.id} className="profile-page__payment-card" data-testid={`pm-${pm.id}`}>
              <div className="profile-page__payment-brand">{pm.brand === "VISA" ? <CreditCard size={20} aria-hidden="true" /> : pm.brand === "MASTERCARD" ? <Circle size={8} aria-hidden="true" /> : <Gem size={20} aria-hidden="true" />}</div>
              <div className="profile-page__payment-info">
                <span className="profile-page__payment-brand-name">{pm.brand}</span>
                <span className="profile-page__payment-last4">•••• {pm.last4}</span>
                <span className="profile-page__payment-exp">Exp: {pm.expMonth}/{pm.expYear}</span>
              </div>
              <button className="profile-page__remove-card" onClick={() => handleRemoveCard(pm.id)} data-testid={`remove-${pm.id}`}><X size={16} aria-hidden="true" /></button>
            </div>
          ))}
          {payments.length === 0 && <p className="profile-page__no-cards">No payment methods added yet.</p>}
        </div>
      </div>

      {/* ---- Bank accounts ----------------------------------------------- */}
      <div className="profile-page__card" data-testid="bank-section">
        <div className="profile-page__section-header">
          <h2><Landmark size={20} aria-hidden="true" /> Bank Accounts</h2>
          <button className="btn btn-secondary" onClick={() => setShowAddBank(!showAddBank)} data-testid="add-bank-toggle">
            {showAddBank ? "Cancel" : "+ Add Bank Account"}
          </button>
        </div>

        {showAddBank && (
          <div className="profile-page__add-card" data-testid="add-bank-form">
            <div className="profile-page__form-row">
              <div className="profile-page__form-group">
                <label>Bank name</label>
                <input
                  placeholder="BCA / Mandiri / DBS…"
                  value={bankForm.bankName}
                  onChange={(e) => setBankForm({ ...bankForm, bankName: e.target.value })}
                  aria-invalid={bankErrors.bankName ? "true" : undefined}
                  data-testid="bank-name"
                />
                {bankErrors.bankName && (
                  <span className="profile-page__field-error" data-testid="bank-name-error">{bankErrors.bankName}</span>
                )}
              </div>
              <div className="profile-page__form-group">
                <label>Holder name</label>
                <input
                  placeholder="As shown on the account"
                  value={bankForm.holderName}
                  onChange={(e) => setBankForm({ ...bankForm, holderName: e.target.value })}
                  aria-invalid={bankErrors.holderName ? "true" : undefined}
                  data-testid="bank-holder"
                />
                {bankErrors.holderName && (
                  <span className="profile-page__field-error" data-testid="bank-holder-error">{bankErrors.holderName}</span>
                )}
              </div>
            </div>
            <div className="profile-page__form-group">
              <label>Account number</label>
              <input
                placeholder="6–24 digits"
                inputMode="numeric"
                value={bankForm.accountNumber}
                onChange={(e) => setBankForm({ ...bankForm, accountNumber: e.target.value.replace(/\D/g, "") })}
                aria-invalid={bankErrors.accountNumber ? "true" : undefined}
                data-testid="bank-account-number"
              />
              {bankErrors.accountNumber ? (
                <span className="profile-page__field-error" data-testid="bank-account-number-error">{bankErrors.accountNumber}</span>
              ) : (
                <span className="field-help" style={{ fontSize: "0.75rem", color: "var(--c-text-muted)" }}>
                  Only the last 4 digits are stored — we mask the rest before saving.
                </span>
              )}
            </div>
            <button
              className="btn btn-gradient"
              onClick={handleAddBank}
              disabled={addingBank || hasBankErrors}
              data-testid="submit-bank"
            >
              {addingBank ? "Adding…" : "Add bank account"}
            </button>
            {bankErr && <div className="banner banner-error" data-testid="bank-error">{bankErr}</div>}
          </div>
        )}

        <div className="profile-page__cards-list">
          {banks.map((b) => (
            <div key={b.id} className="profile-page__payment-card" data-testid={`bank-${b.id}`}>
              <div className="profile-page__payment-brand"><Landmark size={20} aria-hidden="true" /></div>
              <div className="profile-page__payment-info">
                <span className="profile-page__payment-brand-name">{b.bankName}</span>
                <span className="profile-page__payment-last4">•••• {b.accountLast4}</span>
                <span className="profile-page__payment-exp">{b.holderName}</span>
              </div>
              <button className="profile-page__remove-card" onClick={() => handleRemoveBank(b.id)} data-testid={`remove-bank-${b.id}`}><X size={16} aria-hidden="true" /></button>
            </div>
          ))}
          {banks.length === 0 && <p className="profile-page__no-cards">No bank accounts added yet.</p>}
        </div>
      </div>

      {saveErr && <div className="banner banner-error" data-testid="save-error">{saveErr}</div>}

      {/* Logout — real one now: clears server session via authClient.Logout
          and bounces to /login. */}
      <button className="btn btn-secondary profile-page__logout" data-testid="logout-btn" onClick={handleLogout}>
        <LogOut size={18} aria-hidden="true" /> Logout
      </button>
    </div>
  );
}
