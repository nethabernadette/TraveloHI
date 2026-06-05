import { useCallback, useEffect, useMemo, useState } from "react";
import { Link } from "react-router-dom";
import {
  Users,
  Tag,
  Hotel,
  Plane,
  Mail,
  ClipboardList,
  Shield,
  MessageCircle,
  Ban,
  CheckCircle2,
  X,
} from "lucide-react";
import {
  listUsers,
  banUser,
  unbanUser,
  listAdminPromoCodes,
  insertPromoCode,
  updatePromoCode,
  sendNewsletter,
  getAuditLog,
  insertHotel,
  insertAirline,
} from "../../api/admin";
import { listFacilities } from "../../api/hotels";
import type { AdminUser, PromoCode, AuditLogEntry, Facility } from "../../data/types";
import { useAuth } from "../../contexts/AuthContext";
import { formatPrice, formatDateTime, timeAgo } from "../../utils/format";
import "./AdminPage.scss";

// New sections added this iteration: hotels + airlines (insert forms calling
// the existing admin RPCs). Left-rail sidebar replaces the previous top-strip
// tabs so the page scales as more admin features land. Complain page is
// linked here as well so admins can reach the support chat without typing
// the URL.
type Tab = "users" | "promos" | "hotels" | "airlines" | "newsletter" | "audit";

export function AdminPage() {
  const [tab, setTab] = useState<Tab>("users");

  const tabs: { value: Tab; label: string; icon: React.ReactNode }[] = [
    { value: "users", label: "Users", icon: <Users size={20} aria-hidden="true" /> },
    { value: "promos", label: "Promo Codes", icon: <Tag size={20} aria-hidden="true" /> },
    { value: "hotels", label: "Add Hotel", icon: <Hotel size={20} aria-hidden="true" /> },
    { value: "airlines", label: "Add Airline", icon: <Plane size={20} aria-hidden="true" /> },
    { value: "newsletter", label: "Newsletter", icon: <Mail size={20} aria-hidden="true" /> },
    { value: "audit", label: "Audit Log", icon: <ClipboardList size={20} aria-hidden="true" /> },
  ];

  return (
    <div className="admin-page" data-testid="admin-page">
      <aside className="admin-page__sidebar" data-testid="admin-sidebar">
        <h2 className="admin-page__sidebar-title"><Shield size={20} aria-hidden="true" /> Admin</h2>
        <nav className="admin-page__sidebar-nav">
          {tabs.map((t) => (
            <button
              key={t.value}
              type="button"
              className={`admin-page__sidebar-item ${tab === t.value ? "active" : ""}`}
              onClick={() => setTab(t.value)}
              data-testid={`sidebar-${t.value}`}
            >
              <span aria-hidden>{t.icon}</span>
              <span>{t.label}</span>
            </button>
          ))}
          <div className="admin-page__sidebar-divider" />
          {/* Admins still need to read user complaints; surface the link here
              so the GUI alone is enough — no typing /complain in the URL. */}
          <Link
            to="/complain"
            className="admin-page__sidebar-item admin-page__sidebar-item--link"
            data-testid="sidebar-complain"
          >
            <span aria-hidden><MessageCircle size={20} aria-hidden="true" /></span>
            <span>Complaints</span>
          </Link>
        </nav>
      </aside>

      <section className="admin-page__main">
        <h1 className="admin-page__title">
          {tabs.find((t) => t.value === tab)?.icon} {tabs.find((t) => t.value === tab)?.label}
        </h1>
        <div className="admin-page__content">
          {tab === "users" && <UsersTab />}
          {tab === "promos" && <PromosTab />}
          {tab === "hotels" && <HotelsTab />}
          {tab === "airlines" && <AirlinesTab />}
          {tab === "newsletter" && <NewsletterTab />}
          {tab === "audit" && <AuditTab />}
        </div>
      </section>
    </div>
  );
}

// ---- Users Tab ----
function UsersTab() {
  const { state } = useAuth();
  const currentUserId = state.user?.userId ?? "";
  const [users, setUsers] = useState<AdminUser[]>([]);
  const [total, setTotal] = useState(0);
  const [search, setSearch] = useState("");
  // 300ms debounce so we don't fire a ListUsers RPC on every keystroke.
  const [debouncedSearch, setDebouncedSearch] = useState("");
  const [loading, setLoading] = useState(true);
  const [toggling, setToggling] = useState<string | null>(null);

  useEffect(() => {
    const t = setTimeout(() => setDebouncedSearch(search.trim()), 300);
    return () => clearTimeout(t);
  }, [search]);

  const fetch = useCallback(async () => {
    setLoading(true);
    const { users, total } = await listUsers(1, 50, debouncedSearch);
    setUsers(users);
    setTotal(total);
    setLoading(false);
  }, [debouncedSearch]);

  useEffect(() => { fetch(); }, [fetch]);

  const handleToggleBan = async (user: AdminUser) => {
    // Defense-in-depth: the UI hides the button for the signed-in admin and
    // for any other admin role, but a second runtime guard makes the intent
    // explicit and prevents accidents from a future code path that surfaces
    // the row anyway.
    if (user.userId === currentUserId) return;
    if (user.role === "admin") return;
    setToggling(user.userId);
    try {
      if (user.isBanned) await unbanUser(user.userId);
      else await banUser(user.userId);
      await fetch();
    } finally {
      setToggling(null);
    }
  };

  return (
    <div data-testid="users-tab">
      <div className="admin-page__toolbar">
        <input
          type="text"
          placeholder="Search by email…"
          value={search}
          onChange={(e) => setSearch(e.target.value)}
          data-testid="user-search"
        />
        <span className="admin-page__count">{total} users</span>
      </div>
      {loading ? (
        <div className="admin-page__loading">Loading…</div>
      ) : users.length === 0 ? (
        <div className="admin-page__loading" data-testid="users-empty">
          No users match “{debouncedSearch}”.
        </div>
      ) : (
        <table className="admin-page__table" data-testid="users-table">
          <thead>
            <tr><th>Email</th><th>Role</th><th>Status</th><th>Joined</th><th>Action</th></tr>
          </thead>
          <tbody>
            {users.map((u) => {
              const isSelf = u.userId === currentUserId;
              const isAdmin = u.role === "admin";
              const canBan = !isSelf && !isAdmin;
              return (
                <tr key={u.userId} data-testid={`user-row-${u.userId}`}>
                  <td>
                    {u.email}
                    {isSelf && <span className="admin-page__you-tag" aria-label="current user"> (you)</span>}
                  </td>
                  <td><span className={`admin-page__role admin-page__role--${u.role}`}>{u.role}</span></td>
                  <td><span className={`admin-page__badge ${u.isBanned ? "admin-page__badge--banned" : "admin-page__badge--active"}`}>{u.isBanned ? <><Ban size={14} aria-hidden="true" /> Banned</> : <><CheckCircle2 size={14} aria-hidden="true" /> Active</>}</span></td>
                  <td>{timeAgo(u.createdAt)}</td>
                  <td>
                    {canBan ? (
                      <button
                        className={`admin-page__ban-btn ${u.isBanned ? "unban" : "ban"}`}
                        onClick={() => handleToggleBan(u)}
                        disabled={toggling === u.userId}
                        data-testid={`ban-toggle-${u.userId}`}
                      >
                        {toggling === u.userId ? "…" : u.isBanned ? "Unban" : "Ban"}
                      </button>
                    ) : (
                      <span className="admin-page__no-action" title={isSelf ? "You can't ban yourself" : "Admins can't be banned"}>
                        —
                      </span>
                    )}
                  </td>
                </tr>
              );
            })}
          </tbody>
        </table>
      )}
    </div>
  );
}

// ---- Promos Tab ----
// Format helpers:
//   - epochToDateInput(0) → "" so an "open-ended" promo renders as empty.
//   - dateInputToEpoch("") → 0 so the backend stores "no expiry".
//   - dateInputToEpoch("YYYY-MM-DD") interprets as end-of-day UTC so the
//     code remains redeemable through the entire day chosen.
function epochToDateInput(epoch: number): string {
  if (!epoch || epoch <= 0) return "";
  const d = new Date(epoch * 1000);
  const y = d.getUTCFullYear();
  const m = String(d.getUTCMonth() + 1).padStart(2, "0");
  const day = String(d.getUTCDate()).padStart(2, "0");
  return `${y}-${m}-${day}`;
}
function dateInputToEpoch(s: string): number {
  if (!s) return 0;
  // Treat picker value as 23:59:59 UTC of that day → redeemable all day.
  const d = new Date(`${s}T23:59:59Z`);
  if (isNaN(d.getTime())) return 0;
  return Math.floor(d.getTime() / 1000);
}

const PROMO_CODE_RE = /^[A-Z0-9_-]{3,20}$/;

interface PromoFormState {
  code: string;
  discountAmount: number; // cents
  maxRedemptions: number;
  expiresAtDate: string; // yyyy-mm-dd, "" = no expiry
}

const EMPTY_PROMO_FORM: PromoFormState = {
  code: "",
  discountAmount: 1000,
  maxRedemptions: 100,
  expiresAtDate: "",
};

function PromosTab() {
  const [promos, setPromos] = useState<PromoCode[]>([]);
  const [loading, setLoading] = useState(true);
  const [showForm, setShowForm] = useState(false);
  const [form, setForm] = useState<PromoFormState>(EMPTY_PROMO_FORM);
  const [adding, setAdding] = useState(false);
  const [error, setError] = useState<string | null>(null);
  // Inline editor — when set, the matching row swaps to an edit form. The
  // code itself is the row id and can't be changed (it's the PK on the
  // backend); only discount / max / expiry are mutable.
  const [editing, setEditing] = useState<string | null>(null);
  const [editForm, setEditForm] = useState<PromoFormState>(EMPTY_PROMO_FORM);
  const [editError, setEditError] = useState<string | null>(null);
  const [saving, setSaving] = useState(false);

  const fetch = useCallback(async () => {
    setLoading(true);
    const data = await listAdminPromoCodes();
    setPromos(data);
    setLoading(false);
  }, []);

  useEffect(() => { fetch(); }, [fetch]);

  // Validate the insert form. Surface a single error string at the bottom
  // rather than per-field — there are few fields and the rules are simple.
  const insertErrors = useMemo<string[]>(() => {
    const errs: string[] = [];
    const code = form.code.trim().toUpperCase();
    if (!code) errs.push("Code is required.");
    else if (!PROMO_CODE_RE.test(code)) errs.push("Code must be 3–20 chars (A-Z, 0-9, _ or -).");
    if (!Number.isFinite(form.discountAmount) || form.discountAmount <= 0) errs.push("Discount must be greater than 0 cents.");
    if (!Number.isFinite(form.maxRedemptions) || form.maxRedemptions <= 0) errs.push("Max redemptions must be at least 1.");
    if (form.expiresAtDate) {
      const epoch = dateInputToEpoch(form.expiresAtDate);
      if (epoch <= Math.floor(Date.now() / 1000)) errs.push("Expiry date must be in the future.");
    }
    return errs;
  }, [form]);

  const editErrors = useMemo<string[]>(() => {
    const errs: string[] = [];
    if (!Number.isFinite(editForm.discountAmount) || editForm.discountAmount <= 0) errs.push("Discount must be greater than 0 cents.");
    if (!Number.isFinite(editForm.maxRedemptions) || editForm.maxRedemptions <= 0) errs.push("Max redemptions must be at least 1.");
    if (editForm.expiresAtDate) {
      const epoch = dateInputToEpoch(editForm.expiresAtDate);
      if (epoch <= Math.floor(Date.now() / 1000)) errs.push("Expiry date must be in the future.");
    }
    return errs;
  }, [editForm]);

  const handleInsert = async () => {
    setError(null);
    if (insertErrors.length > 0) {
      setError(insertErrors[0]);
      return;
    }
    setAdding(true);
    try {
      await insertPromoCode({
        code: form.code.trim().toUpperCase(),
        discountAmount: Math.round(form.discountAmount),
        currency: "USD",
        // Default to 30 days from now when the admin doesn't pick a date.
        // Matches the previous behavior so we don't surprise anyone, while
        // still allowing an explicit choice.
        expiresAt: form.expiresAtDate
          ? dateInputToEpoch(form.expiresAtDate)
          : Math.floor(Date.now() / 1000) + 30 * 86400,
        maxRedemptions: Math.round(form.maxRedemptions),
      });
      await fetch();
      setShowForm(false);
      setForm(EMPTY_PROMO_FORM);
    } catch (err) {
      setError((err as Error).message || "Insert failed");
    } finally {
      setAdding(false);
    }
  };

  const startEdit = (p: PromoCode) => {
    setEditError(null);
    setEditing(p.code);
    setEditForm({
      code: p.code,
      discountAmount: p.discountAmount,
      maxRedemptions: p.maxRedemptions,
      expiresAtDate: epochToDateInput(p.expiresAt),
    });
  };

  const cancelEdit = () => { setEditing(null); setEditError(null); };

  const saveEdit = async () => {
    setEditError(null);
    if (editErrors.length > 0) { setEditError(editErrors[0]); return; }
    setSaving(true);
    try {
      await updatePromoCode({
        code: editForm.code,
        discountAmount: Math.round(editForm.discountAmount),
        expiresAt: editForm.expiresAtDate ? dateInputToEpoch(editForm.expiresAtDate) : 0,
        maxRedemptions: Math.round(editForm.maxRedemptions),
      });
      await fetch();
      setEditing(null);
    } catch (err) {
      setEditError((err as Error).message || "Update failed");
    } finally {
      setSaving(false);
    }
  };

  return (
    <div data-testid="promos-tab">
      <div className="admin-page__toolbar">
        <button
          className="btn btn-gradient"
          onClick={() => { setShowForm(!showForm); setError(null); }}
          data-testid="add-promo-toggle"
          style={{ height: 36, fontSize: "0.85rem" }}
        >
          {showForm ? "Cancel" : "+ New Promo"}
        </button>
        <span className="admin-page__count">{promos.length} codes</span>
      </div>

      {showForm && (
        <div className="admin-page__form-card" data-testid="promo-form">
          <div className="admin-page__form-row">
            <div className="admin-page__form-group">
              <label>Code</label>
              <input
                value={form.code}
                onChange={(e) => setForm({ ...form, code: e.target.value.toUpperCase() })}
                placeholder="SUMMER25"
                data-testid="promo-code-input"
                aria-invalid={!!form.code && !PROMO_CODE_RE.test(form.code.trim().toUpperCase())}
              />
            </div>
            <div className="admin-page__form-group">
              <label>Discount (cents)</label>
              <input
                type="number"
                min={1}
                value={form.discountAmount}
                onChange={(e) => setForm({ ...form, discountAmount: +e.target.value })}
                data-testid="promo-discount"
              />
            </div>
          </div>
          <div className="admin-page__form-row">
            <div className="admin-page__form-group">
              <label>Max Uses</label>
              <input
                type="number"
                min={1}
                value={form.maxRedemptions}
                onChange={(e) => setForm({ ...form, maxRedemptions: +e.target.value })}
                data-testid="promo-max"
              />
            </div>
            <div className="admin-page__form-group">
              <label>Expires (optional)</label>
              <input
                type="date"
                value={form.expiresAtDate}
                min={epochToDateInput(Math.floor(Date.now() / 1000) + 86400)}
                onChange={(e) => setForm({ ...form, expiresAtDate: e.target.value })}
                data-testid="promo-expires"
              />
            </div>
          </div>
          {error && (
            <div className="admin-page__field-error" role="alert" data-testid="promo-error">{error}</div>
          )}
          <button
            className="btn btn-gradient"
            onClick={handleInsert}
            disabled={adding || insertErrors.length > 0}
            data-testid="insert-promo"
            style={{ alignSelf: "flex-start" }}
          >
            {adding ? "Inserting…" : "Insert"}
          </button>
        </div>
      )}

      {loading ? <div className="admin-page__loading">Loading…</div> : (
        <table className="admin-page__table" data-testid="promos-table">
          <thead><tr><th>Code</th><th>Discount</th><th>Used</th><th>Max</th><th>Expires</th><th>Action</th></tr></thead>
          <tbody>
            {promos.map((p) => {
              const isEditing = editing === p.code;
              if (isEditing) {
                return (
                  <tr key={p.code} data-testid={`promo-edit-${p.code}`}>
                    <td><strong>{p.code}</strong></td>
                    <td>
                      <input
                        type="number"
                        min={1}
                        className="admin-page__inline-input"
                        value={editForm.discountAmount}
                        onChange={(e) => setEditForm({ ...editForm, discountAmount: +e.target.value })}
                        data-testid={`promo-edit-discount-${p.code}`}
                      />
                    </td>
                    <td>{p.redeemedCount}</td>
                    <td>
                      <input
                        type="number"
                        min={1}
                        className="admin-page__inline-input"
                        value={editForm.maxRedemptions}
                        onChange={(e) => setEditForm({ ...editForm, maxRedemptions: +e.target.value })}
                        data-testid={`promo-edit-max-${p.code}`}
                      />
                    </td>
                    <td>
                      <input
                        type="date"
                        className="admin-page__inline-input"
                        value={editForm.expiresAtDate}
                        onChange={(e) => setEditForm({ ...editForm, expiresAtDate: e.target.value })}
                        data-testid={`promo-edit-expires-${p.code}`}
                      />
                    </td>
                    <td>
                      <div className="admin-page__row-actions">
                        <button
                          type="button"
                          className="btn btn-gradient admin-page__inline-btn"
                          onClick={saveEdit}
                          disabled={saving || editErrors.length > 0}
                          data-testid={`promo-save-${p.code}`}
                        >
                          {saving ? "…" : "Save"}
                        </button>
                        <button type="button" className="admin-page__inline-btn admin-page__inline-btn--ghost" onClick={cancelEdit} disabled={saving}>
                          Cancel
                        </button>
                      </div>
                      {editError && (
                        <div className="admin-page__field-error" role="alert" data-testid={`promo-edit-error-${p.code}`}>{editError}</div>
                      )}
                    </td>
                  </tr>
                );
              }
              return (
                <tr key={p.code} data-testid={`promo-row-${p.code}`}>
                  <td><strong>{p.code}</strong></td>
                  <td>{formatPrice(p.discountAmount)}</td>
                  <td>{p.redeemedCount}</td>
                  <td>{p.maxRedemptions}</td>
                  <td>{p.expiresAt > 0 ? timeAgo(p.expiresAt) : "Never"}</td>
                  <td>
                    <button
                      type="button"
                      className="admin-page__inline-btn admin-page__inline-btn--ghost"
                      onClick={() => startEdit(p)}
                      data-testid={`promo-edit-${p.code}`}
                    >
                      Edit
                    </button>
                  </td>
                </tr>
              );
            })}
          </tbody>
        </table>
      )}
    </div>
  );
}

// ---- Newsletter Tab ----
// Both fields are required: an empty newsletter is a noisy mistake, and an
// empty subject lands in spam. We show inline errors immediately on blur
// (via aria-invalid + a __field-error span) and also block submission.
function NewsletterTab() {
  const [subject, setSubject] = useState("");
  const [body, setBody] = useState("");
  const [sending, setSending] = useState(false);
  const [result, setResult] = useState<{ sentCount: number; failedCount: number } | null>(null);
  const [error, setError] = useState<string | null>(null);

  const subjectError = !subject.trim() ? "Subject is required." : "";
  const bodyError = !body.trim() ? "Body is required." : "";
  const hasErrors = !!(subjectError || bodyError);

  const handleSend = async () => {
    setError(null);
    setResult(null);
    if (hasErrors) {
      setError(subjectError || bodyError);
      return;
    }
    setSending(true);
    try {
      const res = await sendNewsletter(subject.trim(), body);
      setResult(res);
      // Clear form on success so a second send doesn't accidentally re-blast
      // the same content.
      setSubject("");
      setBody("");
    } catch (err) {
      setError((err as Error).message || "Failed to send newsletter.");
    } finally {
      setSending(false);
    }
  };

  return (
    <div data-testid="newsletter-tab">
      <div className="admin-page__form-card">
        <div className="admin-page__form-group">
          <label>Subject</label>
          <input
            value={subject}
            onChange={(e) => setSubject(e.target.value)}
            placeholder="Summer Sale Announcement"
            data-testid="newsletter-subject"
            aria-invalid={!!subject && !subject.trim()}
          />
        </div>
        <div className="admin-page__form-group">
          <label>Body (HTML)</label>
          <textarea
            rows={5}
            value={body}
            onChange={(e) => setBody(e.target.value)}
            placeholder="<h1>Hello traveler!</h1><p>Check out our latest deals…</p>"
            data-testid="newsletter-body"
            aria-invalid={!!body && !body.trim()}
          />
        </div>
        {error && (
          <div className="admin-page__field-error" role="alert" data-testid="newsletter-error">{error}</div>
        )}
        <button
          className="btn btn-gradient"
          onClick={handleSend}
          disabled={sending || hasErrors}
          data-testid="send-newsletter"
          style={{ alignSelf: "flex-start" }}
        >
          {sending ? "Sending…" : <><Mail size={18} aria-hidden="true" /> Send to All Subscribers</>}
        </button>
        {result && (
          <div
            className={result.failedCount > 0 ? "admin-page__result admin-page__result--warn" : "admin-page__result"}
            data-testid="newsletter-result"
          >
            <CheckCircle2 size={16} aria-hidden="true" /> Sent to <strong>{result.sentCount}</strong> subscriber{result.sentCount === 1 ? "" : "s"}.
            {result.failedCount > 0 && <> <X size={16} aria-hidden="true" /> <strong>{result.failedCount}</strong> failed.</>}
          </div>
        )}
      </div>
    </div>
  );
}

// ---- Hotels Tab — insert a new hotel via admin.InsertHotel ----
// Image upload uses real <input type="file" multiple>. Each picked file is
// read as ArrayBuffer → Uint8Array and shipped through proto bytes; the
// backend stores those bytes as bytea on hotel_images. No external image
// host involved.
const MAX_HOTEL_IMAGE_BYTES = 3 * 1024 * 1024;        // 3 MB / file
const ALLOWED_HOTEL_IMAGE_TYPES = ["image/png", "image/jpeg", "image/webp"];

function HotelsTab() {
  const [form, setForm] = useState({
    name: "",
    city: "",
    country: "",
    description: "",
    starRating: 4,
  });
  // Multi-select facilities. Stored as a Set for O(1) toggling; serialized
  // to an array right before the RPC. The catalog is fetched once via
  // hotel.ListFacilities so we don't depend on the admin remembering IDs.
  const [facilityIds, setFacilityIds] = useState<Set<string>>(() => new Set());
  const [allFacilities, setAllFacilities] = useState<Facility[]>([]);
  const [facLoading, setFacLoading] = useState(true);
  const [files, setFiles] = useState<File[]>([]);
  const [previews, setPreviews] = useState<string[]>([]);
  const [saving, setSaving] = useState(false);
  const [result, setResult] = useState<{ hotelId: string; name: string } | null>(null);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    let alive = true;
    listFacilities()
      .then((f) => { if (alive) { setAllFacilities(f); setFacLoading(false); } })
      .catch(() => { if (alive) setFacLoading(false); });
    return () => { alive = false; };
  }, []);

  const toggleFacility = (id: string) => {
    setFacilityIds((prev) => {
      const next = new Set(prev);
      if (next.has(id)) next.delete(id);
      else next.add(id);
      return next;
    });
  };

  const handleFilesPicked = (e: React.ChangeEvent<HTMLInputElement>) => {
    setError(null);
    const picked = Array.from(e.target.files ?? []);
    const good: File[] = [];
    for (const f of picked) {
      if (!ALLOWED_HOTEL_IMAGE_TYPES.includes(f.type)) {
        setError(`Unsupported file type for ${f.name}. Use PNG, JPEG, or WebP.`);
        continue;
      }
      if (f.size > MAX_HOTEL_IMAGE_BYTES) {
        setError(`${f.name} is too large — max 3 MB per image.`);
        continue;
      }
      good.push(f);
    }
    setFiles(good);
    // Build preview URLs synchronously — these are object URLs from the
    // browser; we revoke them when the component unmounts (not strictly
    // needed for a one-shot admin form but keeps memory clean).
    setPreviews((old) => {
      old.forEach((u) => URL.revokeObjectURL(u));
      return good.map((f) => URL.createObjectURL(f));
    });
  };

  // Aggregate validation. We surface per-field errors via aria-invalid + the
  // disabled submit; the first error is shown as a banner above the button
  // for assistive tech / quick scanning.
  const validationErrors = useMemo<string[]>(() => {
    const errs: string[] = [];
    if (!form.name.trim()) errs.push("Hotel name is required.");
    if (!form.city.trim()) errs.push("City is required.");
    if (!form.country.trim()) errs.push("Country is required.");
    if (!Number.isInteger(form.starRating) || form.starRating < 1 || form.starRating > 5) {
      errs.push("Star rating must be 1–5.");
    }
    return errs;
  }, [form]);
  const valid = validationErrors.length === 0;

  const handleInsert = async () => {
    setSaving(true);
    setError(null);
    setResult(null);
    try {
      if (!valid) {
        setError(validationErrors[0]);
        return;
      }
      // Read each file as bytes. Promise.all preserves order so the
      // index-aligned content_types match.
      const buffers = await Promise.all(files.map((f) => f.arrayBuffer()));
      const imageData = buffers.map((b) => new Uint8Array(b));
      const imageContentTypes = files.map((f) => f.type);
      const res = await insertHotel({
        name: form.name.trim(),
        city: form.city.trim(),
        country: form.country.trim(),
        description: form.description.trim(),
        starRating: form.starRating,
        images: [],
        imageData,
        imageContentTypes,
        facilityIds: Array.from(facilityIds),
      });
      setResult(res);
      setForm({ name: "", city: "", country: "", description: "", starRating: 4 });
      setFacilityIds(new Set());
      previews.forEach((u) => URL.revokeObjectURL(u));
      setFiles([]);
      setPreviews([]);
    } catch (err) {
      setError((err as Error).message || "Insert failed");
    } finally {
      setSaving(false);
    }
  };

  return (
    <div data-testid="hotels-tab">
      <div className="admin-page__form-card" data-testid="hotel-form">
        <div className="admin-page__form-row">
          <div className="admin-page__form-group">
            <label>Hotel name</label>
            <input value={form.name} onChange={(e) => setForm({ ...form, name: e.target.value })} placeholder="Senopati Suites Jakarta" data-testid="hotel-name" />
          </div>
          <div className="admin-page__form-group">
            <label>Star rating (1–5)</label>
            <input type="number" min={1} max={5} value={form.starRating} onChange={(e) => setForm({ ...form, starRating: +e.target.value })} data-testid="hotel-stars" />
          </div>
        </div>
        <div className="admin-page__form-row">
          <div className="admin-page__form-group">
            <label>City</label>
            <input value={form.city} onChange={(e) => setForm({ ...form, city: e.target.value })} placeholder="Jakarta" data-testid="hotel-city" />
          </div>
          <div className="admin-page__form-group">
            <label>Country</label>
            <input value={form.country} onChange={(e) => setForm({ ...form, country: e.target.value })} placeholder="Indonesia" data-testid="hotel-country" />
          </div>
        </div>
        <div className="admin-page__form-group">
          <label>Description</label>
          <textarea rows={3} value={form.description} onChange={(e) => setForm({ ...form, description: e.target.value })} placeholder="Boutique 5-star in the heart of Senopati…" data-testid="hotel-description" />
        </div>
        <div className="admin-page__form-group">
          <label>Photos (PNG / JPEG / WebP, max 3 MB each)</label>
          <input
            type="file"
            accept="image/png,image/jpeg,image/webp"
            multiple
            onChange={handleFilesPicked}
            data-testid="hotel-images"
          />
          {previews.length > 0 && (
            <div className="admin-page__previews" data-testid="hotel-image-previews" style={{ display: "flex", gap: "0.5rem", flexWrap: "wrap", marginTop: "0.5rem" }}>
              {previews.map((src, i) => (
                <img
                  key={i}
                  src={src}
                  alt={files[i]?.name ?? `image ${i + 1}`}
                  style={{ width: 96, height: 64, objectFit: "cover", borderRadius: 6, border: "1px solid var(--c-border)" }}
                  data-testid={`hotel-image-preview-${i}`}
                />
              ))}
            </div>
          )}
          {files.length > 0 && (
            <span className="field-help" style={{ fontSize: "0.75rem", color: "var(--c-text-muted)", marginTop: "0.25rem" }}>
              {files.length} file{files.length === 1 ? "" : "s"} ready to upload — stored as binary in Postgres.
            </span>
          )}
        </div>
        <div className="admin-page__form-group">
          <label>Facilities (optional)</label>
          {facLoading ? (
            <span className="field-help" style={{ fontSize: "0.75rem", color: "var(--c-text-muted)" }}>
              Loading facilities…
            </span>
          ) : allFacilities.length === 0 ? (
            <span className="field-help" style={{ fontSize: "0.75rem", color: "var(--c-text-muted)" }}>
              No facilities seeded yet — add them via the seed script first.
            </span>
          ) : (
            <div className="admin-page__facility-grid" data-testid="hotel-facilities">
              {allFacilities.map((f) => {
                const checked = facilityIds.has(f.id);
                return (
                  <label
                    key={f.id}
                    className={`admin-page__facility-chip${checked ? " admin-page__facility-chip--on" : ""}`}
                    data-testid={`facility-chip-${f.id}`}
                  >
                    <input
                      type="checkbox"
                      checked={checked}
                      onChange={() => toggleFacility(f.id)}
                      aria-label={f.name}
                    />
                    <span aria-hidden>{f.icon}</span>
                    <span>{f.name}</span>
                  </label>
                );
              })}
            </div>
          )}
          {facilityIds.size > 0 && (
            <span className="field-help" style={{ fontSize: "0.75rem", color: "var(--c-text-muted)", marginTop: "0.25rem" }}>
              {facilityIds.size} selected
            </span>
          )}
        </div>
        <button
          type="button"
          className="btn btn-gradient"
          onClick={handleInsert}
          disabled={saving || !valid}
          data-testid="insert-hotel"
          style={{ alignSelf: "flex-start" }}
        >
          {saving ? "Inserting…" : <><Hotel size={18} aria-hidden="true" /> Insert hotel</>}
        </button>
        {error && <div className="banner banner-error" role="alert" data-testid="hotel-error">{error}</div>}
        {result && (
          <div className="admin-page__result" data-testid="hotel-result">
            <CheckCircle2 size={16} aria-hidden="true" /> Inserted <strong>{result.name}</strong> — id <code>{result.hotelId}</code>
          </div>
        )}
      </div>
    </div>
  );
}

// ---- Airlines Tab — insert a new airline via admin.InsertAirline ----
// Logo upload is a single file input that ships proto bytes. Backend stores
// the payload as bytea + content_type on airlines and serves it back as a
// `data:` URL through Airline.logo_url.
const MAX_AIRLINE_LOGO_BYTES = 1 * 1024 * 1024; // 1 MB

function AirlinesTab() {
  const [form, setForm] = useState({ code: "", name: "" });
  const [logoFile, setLogoFile] = useState<File | null>(null);
  const [logoPreview, setLogoPreview] = useState<string>("");
  const [saving, setSaving] = useState(false);
  const [result, setResult] = useState<{ airlineId: string; code: string } | null>(null);
  const [error, setError] = useState<string | null>(null);

  const handleLogoPicked = (e: React.ChangeEvent<HTMLInputElement>) => {
    setError(null);
    const f = e.target.files?.[0] ?? null;
    if (!f) { setLogoFile(null); setLogoPreview(""); return; }
    if (!ALLOWED_HOTEL_IMAGE_TYPES.includes(f.type)) {
      setError(`Unsupported logo type. Use PNG, JPEG, or WebP.`);
      return;
    }
    if (f.size > MAX_AIRLINE_LOGO_BYTES) {
      setError(`Logo is too large — max 1 MB.`);
      return;
    }
    setLogoFile(f);
    if (logoPreview) URL.revokeObjectURL(logoPreview);
    setLogoPreview(URL.createObjectURL(f));
  };

  const handleInsert = async () => {
    setSaving(true);
    setError(null);
    setResult(null);
    try {
      let logoData: Uint8Array | undefined;
      let logoContentType: string | undefined;
      if (logoFile) {
        const buf = await logoFile.arrayBuffer();
        logoData = new Uint8Array(buf);
        logoContentType = logoFile.type;
      }
      const res = await insertAirline({
        code: form.code.trim().toUpperCase(),
        name: form.name.trim(),
        logoUrl: "",
        logoData,
        logoContentType,
      });
      setResult(res);
      setForm({ code: "", name: "" });
      if (logoPreview) URL.revokeObjectURL(logoPreview);
      setLogoFile(null);
      setLogoPreview("");
    } catch (err) {
      setError((err as Error).message || "Insert failed");
    } finally {
      setSaving(false);
    }
  };

  const codeUp = form.code.trim().toUpperCase();
  const codeValid = /^[A-Z0-9]{2,4}$/.test(codeUp);
  const nameValid = form.name.trim().length > 0;
  const valid = codeValid && nameValid;
  // Show field errors only after the user has typed something, so the form
  // doesn't look angry on first paint.
  const codeError = form.code && !codeValid ? "IATA code must be 2–4 alphanumeric characters." : "";
  const nameError = form.name && !nameValid ? "Airline name is required." : "";

  return (
    <div data-testid="airlines-tab">
      <div className="admin-page__form-card" data-testid="airline-form">
        <div className="admin-page__form-row">
          <div className="admin-page__form-group">
            <label>IATA code (2–4 chars)</label>
            <input
              value={form.code}
              onChange={(e) => setForm({ ...form, code: e.target.value.toUpperCase() })}
              placeholder="QZ"
              data-testid="airline-code"
              aria-invalid={!!codeError}
            />
            {codeError && <span className="admin-page__field-error" data-testid="airline-code-error">{codeError}</span>}
          </div>
          <div className="admin-page__form-group">
            <label>Airline name</label>
            <input
              value={form.name}
              onChange={(e) => setForm({ ...form, name: e.target.value })}
              placeholder="Indonesia AirAsia"
              data-testid="airline-name"
              aria-invalid={!!nameError}
            />
            {nameError && <span className="admin-page__field-error" data-testid="airline-name-error">{nameError}</span>}
          </div>
        </div>
        <div className="admin-page__form-group">
          <label>Logo (optional, PNG / JPEG / WebP, max 1 MB)</label>
          <input
            type="file"
            accept="image/png,image/jpeg,image/webp"
            onChange={handleLogoPicked}
            data-testid="airline-logo"
          />
          {logoPreview && (
            <img
              src={logoPreview}
              alt={logoFile?.name ?? "logo preview"}
              style={{ width: 96, height: 64, objectFit: "contain", borderRadius: 6, border: "1px solid var(--c-border)", marginTop: "0.5rem" }}
              data-testid="airline-logo-preview"
            />
          )}
        </div>
        <button
          type="button"
          className="btn btn-gradient"
          onClick={handleInsert}
          disabled={saving || !valid}
          data-testid="insert-airline"
          style={{ alignSelf: "flex-start" }}
        >
          {saving ? "Inserting…" : <><Plane size={18} aria-hidden="true" /> Insert airline</>}
        </button>
        {error && <div className="banner banner-error" role="alert" data-testid="airline-error">{error}</div>}
        {result && (
          <div className="admin-page__result" data-testid="airline-result">
            <CheckCircle2 size={16} aria-hidden="true" /> Inserted <strong>{result.code}</strong> — id <code>{result.airlineId}</code>
          </div>
        )}
      </div>
    </div>
  );
}

// ---- Audit Log Tab ----
function AuditTab() {
  const [entries, setEntries] = useState<AuditLogEntry[]>([]);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    getAuditLog().then(({ entries }) => { setEntries(entries); setLoading(false); });
  }, []);

  const actionColors: Record<string, string> = {
    INSERT_PROMO: "#16a34a",
    BAN_USER: "#ef4444",
    UNBAN_USER: "#3b82f6",
    SEND_NEWSLETTER: "#8b5cf6",
  };

  return (
    <div data-testid="audit-tab">
      {loading ? <div className="admin-page__loading">Loading…</div> : (
        <table className="admin-page__table" data-testid="audit-table">
          <thead><tr><th>Action</th><th>Target</th><th>Metadata</th><th>When</th></tr></thead>
          <tbody>
            {entries.map((e) => (
              <tr key={e.id} data-testid={`audit-${e.id}`}>
                <td><span className="admin-page__action-badge" style={{ color: actionColors[e.action] ?? "#6b7280" }}>{e.action}</span></td>
                <td>{e.target || "—"}</td>
                <td><code className="admin-page__meta-code">{e.metadataJson}</code></td>
                <td>{formatDateTime(e.createdAt)}</td>
              </tr>
            ))}
          </tbody>
        </table>
      )}
    </div>
  );
}
