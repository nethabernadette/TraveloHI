import { useEffect, useRef, useState, type FormEvent } from "react";
import { Link, useNavigate } from "react-router-dom";
import { Check, User } from "lucide-react";
import { AuthLayout } from "../../components/AuthLayout";
import { PasswordInput } from "../../components/PasswordInput";
import { PasswordStrengthMeter } from "../../components/PasswordStrengthMeter";
import { Recaptcha, type RecaptchaHandle } from "../../components/Recaptcha";
import { useAuth } from "../../contexts/AuthContext";
import {
  isMinAge,
  isValidEmail,
  isValidName,
  isValidPassword,
} from "../../utils/validators";

// Profile-picture upload caps. Anything bigger gets rejected client-side with
// a clear message; the server enforces 2 MB regardless.
const MAX_AVATAR_BYTES = 2 * 1024 * 1024;
const ALLOWED_AVATAR_TYPES = ["image/png", "image/jpeg", "image/webp"];

// reCAPTCHA gate — only enforce client-side when a site key is configured.
// Mirrors the LoginPage convention so dev runs with VITE_RECAPTCHA_SITE_KEY=""
// don't get stuck unable to submit.
const RECAPTCHA_REQUIRED = !!(import.meta as { env?: { VITE_RECAPTCHA_SITE_KEY?: string } }).env?.VITE_RECAPTCHA_SITE_KEY;

export function RegisterPage() {
  const { register, listSecurityQuestions } = useAuth();
  const navigate = useNavigate();
  const captchaRef = useRef<RecaptchaHandle>(null);

  const [questions, setQuestions] = useState<{ id: number; text: string }[]>([]);
  const [form, setForm] = useState({
    email: "",
    password: "",
    confirmPassword: "",
    firstName: "",
    lastName: "",
    dob: "",
    // Empty by default — see errors.gender below; submit is gated on a real
    // selection so we never send "" to the server.
    gender: "" as "" | "male" | "female",
    subscribeNewsletter: true,
    securityQuestionId: 0,
    securityQuestionAnswer: "",
  });
  // Profile picture lives outside `form` because it's a File/dataURL, not a
  // serializable form field. avatarDataURL is what gets sent to the server.
  const [avatarFile, setAvatarFile] = useState<File | null>(null);
  const [avatarDataURL, setAvatarDataURL] = useState<string>("");
  // Avatar errors are rendered inline next to the file input so they stay
  // close to the source — using the global error banner for "wrong file
  // type" was confusing because it visually sat at the top of the form,
  // far away from the file picker.
  const [avatarError, setAvatarError] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [touched, setTouched] = useState<Record<string, boolean>>({});

  useEffect(() => {
    listSecurityQuestions()
      .then((qs) => {
        setQuestions(qs);
        setForm((f) => ({ ...f, securityQuestionId: qs[0]?.id ?? 0 }));
      })
      .catch((err) => setError((err as Error).message));
  }, [listSecurityQuestions]);

  // ---- Per-field validation ----
  const errors: Record<string, string | null> = {
    email: !form.email
      ? "Email is required"
      : !isValidEmail(form.email)
      ? "Must be a valid .com address"
      : null,
    firstName: !form.firstName
      ? "First name is required"
      : !isValidName(form.firstName)
      ? "At least 6 letters, alphabetic only"
      : null,
    lastName: !form.lastName
      ? "Last name is required"
      : !isValidName(form.lastName)
      ? "At least 6 letters, alphabetic only"
      : null,
    dob: !form.dob
      ? "Date of birth is required"
      : !isMinAge(form.dob, 13)
      ? "You must be at least 13 years old"
      : null,
    password: !form.password
      ? "Password is required"
      : isValidPassword(form.password).reason ?? null,
    confirmPassword: !form.confirmPassword
      ? "Confirm your password"
      : form.password !== form.confirmPassword
      ? "Passwords don't match"
      : null,
    securityQuestionAnswer: !form.securityQuestionAnswer
      ? "Security answer is required"
      : null,
    securityQuestionId: !form.securityQuestionId
      ? "Please choose a security question"
      : null,
    gender: !form.gender ? "Please select a gender" : null,
  };

  const hasErrors = Object.values(errors).some(Boolean);

  const onSubmit = async (e: FormEvent) => {
    e.preventDefault();
    // Hard double-submit guard. The button is `disabled={busy}` too, but a
    // quick double-click can land both clicks before React commits the state
    // update — refuse the second one explicitly.
    if (busy) return;
    setError(null);

    // Touch all fields
    const allTouched: Record<string, boolean> = {};
    Object.keys(errors).forEach((k) => (allTouched[k] = true));
    setTouched(allTouched);

    if (hasErrors) {
      const firstError = Object.values(errors).find(Boolean);
      setError(firstError ?? "Please fix the errors above");
      return;
    }
    if (avatarError) {
      // Avatar errors are sticky until the user picks a valid file or clears
      // the input — surface to the banner too so submit isn't silently no-op.
      setError(avatarError);
      return;
    }

    const recaptchaToken = captchaRef.current?.getValue() ?? "";
    if (RECAPTCHA_REQUIRED && !recaptchaToken) {
      setError("Please complete the reCAPTCHA challenge before creating your account.");
      return;
    }

    setBusy(true);
    try {
      await register({
        email: form.email,
        password: form.password,
        firstName: form.firstName,
        lastName: form.lastName,
        dob: form.dob,
        // form.gender is "" only when validation slipped through; safe at this
        // point because hasErrors guard ran above.
        gender: form.gender || "male",
        subscribeNewsletter: form.subscribeNewsletter,
        securityQuestionId: form.securityQuestionId,
        securityQuestionAnswer: form.securityQuestionAnswer,
        recaptchaToken,
        avatarDataUrl: avatarDataURL,
      });
      // Account is created in IsActivated=false state and an OTP code is
      // emailed. Bounce to /activate with the email pre-filled so the user
      // can paste the code from their inbox.
      navigate("/activate", {
        replace: true,
        state: { email: form.email },
      });
    } catch (err) {
      setError((err as Error).message);
      captchaRef.current?.reset();
    } finally {
      setBusy(false);
    }
  };

  // Read the chosen file as a data URL we can ship to the server. Strict
  // type/size checks fail fast so the user gets a useful error before submit.
  const onAvatarChange = (e: React.ChangeEvent<HTMLInputElement>) => {
    setError(null);
    setAvatarError(null);
    const f = e.target.files?.[0];
    if (!f) {
      setAvatarFile(null);
      setAvatarDataURL("");
      return;
    }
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
    const reader = new FileReader();
    reader.onload = () => {
      const v = typeof reader.result === "string" ? reader.result : "";
      setAvatarFile(f);
      setAvatarDataURL(v);
    };
    reader.onerror = () => setAvatarError("Couldn't read the selected file. Try a different image.");
    reader.readAsDataURL(f);
  };

  const onAvatarRemove = () => {
    setAvatarFile(null);
    setAvatarDataURL("");
    setAvatarError(null);
  };

  const set = <K extends keyof typeof form>(k: K, v: (typeof form)[K]) =>
    setForm((f) => ({ ...f, [k]: v }));

  const touch = (field: string) =>
    setTouched((t) => ({ ...t, [field]: true }));

  const showError = (field: string) =>
    touched[field] && errors[field] ? errors[field] : null;

  return (
    <AuthLayout
      wide
      title="Create your account"
      subtitle="It only takes a minute. Then plan your next trip."
      footer={
        <span>
          Already have an account?{" "}
          <Link to="/login" data-testid="login-link">
            Sign in
          </Link>
        </span>
      }
    >
      <form onSubmit={onSubmit} noValidate data-testid="register-form">
        {error && (
          <div className="banner banner-error" role="alert" data-testid="register-error">
            {error}
          </div>
        )}

        {/* ---- Email ---- */}
        <div className="field">
          <label htmlFor="reg-email">Email</label>
          <input
            id="reg-email"
            type="email"
            autoComplete="email"
            placeholder="you@example.com"
            required
            value={form.email}
            onChange={(e) => set("email", e.target.value)}
            onBlur={() => touch("email")}
            aria-invalid={showError("email") ? "true" : undefined}
            data-testid="register-email"
          />
          {showError("email") ? (
            <span className="field-error">{showError("email")}</span>
          ) : (
            <span className="field-help">Must end in .com</span>
          )}
        </div>

        {/* ---- Names ---- */}
        <div className="grid-row-2">
          <div className="field">
            <label htmlFor="reg-first">First name</label>
            <input
              id="reg-first"
              placeholder="John"
              required
              value={form.firstName}
              onChange={(e) => set("firstName", e.target.value)}
              onBlur={() => touch("firstName")}
              aria-invalid={showError("firstName") ? "true" : undefined}
              data-testid="register-first"
            />
            {showError("firstName") && (
              <span className="field-error">{showError("firstName")}</span>
            )}
          </div>
          <div className="field">
            <label htmlFor="reg-last">Last name</label>
            <input
              id="reg-last"
              placeholder="Doe"
              required
              value={form.lastName}
              onChange={(e) => set("lastName", e.target.value)}
              onBlur={() => touch("lastName")}
              aria-invalid={showError("lastName") ? "true" : undefined}
              data-testid="register-last"
            />
            {showError("lastName") && (
              <span className="field-error">{showError("lastName")}</span>
            )}
          </div>
        </div>

        {/* ---- Date of birth ---- */}
        <div className="field">
          <label htmlFor="reg-dob">Date of birth</label>
          <input
            id="reg-dob"
            type="date"
            required
            value={form.dob}
            onChange={(e) => set("dob", e.target.value)}
            onBlur={() => touch("dob")}
            aria-invalid={showError("dob") ? "true" : undefined}
            data-testid="register-dob"
          />
          {showError("dob") ? (
            <span className="field-error">{showError("dob")}</span>
          ) : (
            <span className="field-help">You must be at least 13 years old</span>
          )}
        </div>

        {/* ---- Gender (radio buttons; empty by default — must be picked) ---- */}
        <div className="field">
          <label>Gender</label>
          <div className="radio-group" data-testid="register-gender">
            <label
              className={`radio-option ${form.gender === "male" ? "selected" : ""}`}
            >
              <input
                type="radio"
                name="gender"
                value="male"
                checked={form.gender === "male"}
                onChange={() => {
                  set("gender", "male");
                  touch("gender");
                }}
              />
              Male
            </label>
            <label
              className={`radio-option ${form.gender === "female" ? "selected" : ""}`}
            >
              <input
                type="radio"
                name="gender"
                value="female"
                checked={form.gender === "female"}
                onChange={() => {
                  set("gender", "female");
                  touch("gender");
                }}
              />
              Female
            </label>
          </div>
          {showError("gender") && (
            <span className="field-error">{showError("gender")}</span>
          )}
        </div>

        {/* ---- Profile picture (optional, uploaded inline as data URL) ---- */}
        <div className="field">
          <label htmlFor="reg-avatar">Profile picture <span style={{ color: "var(--c-text-muted)", fontWeight: "normal" }}>(optional)</span></label>
          <div style={{ display: "flex", alignItems: "center", gap: 16 }}>
            <div
              style={{
                width: 72,
                height: 72,
                borderRadius: "50%",
                background: avatarDataURL ? `center/cover no-repeat url("${avatarDataURL}")` : "var(--c-bg-muted)",
                border: "1px solid var(--c-border)",
                display: "flex",
                alignItems: "center",
                justifyContent: "center",
                color: "var(--c-text-muted)",
                fontSize: 28,
                flexShrink: 0,
              }}
              aria-hidden
            >
              {!avatarDataURL && <User size={28} aria-hidden="true" />}
            </div>
            <div style={{ flex: 1, minWidth: 0 }}>
              <input
                id="reg-avatar"
                type="file"
                accept="image/png,image/jpeg,image/webp"
                onChange={onAvatarChange}
                data-testid="register-avatar"
                style={{
                  width: "100%",
                  // Native file inputs default to the file's intrinsic width,
                  // which can punch through the parent. Cap and clip.
                  maxWidth: "100%",
                  boxSizing: "border-box",
                  fontSize: "0.85rem",
                }}
              />
              {avatarFile && (
                <div style={{ marginTop: 4, display: "flex", alignItems: "center", gap: 8, fontSize: "0.85rem", flexWrap: "wrap" }}>
                  <span style={{ color: "var(--c-text-muted)", overflow: "hidden", textOverflow: "ellipsis", whiteSpace: "nowrap", maxWidth: 220 }}>
                    {avatarFile.name} ({Math.round(avatarFile.size / 1024)} KB)
                  </span>
                  <button
                    type="button"
                    onClick={onAvatarRemove}
                    style={{
                      background: "transparent",
                      border: "none",
                      color: "var(--c-brand-500)",
                      cursor: "pointer",
                      padding: 0,
                      fontSize: "0.85rem",
                    }}
                  >
                    Remove
                  </button>
                </div>
              )}
              {avatarError ? (
                <span className="field-error" style={{ display: "block", marginTop: 4 }} data-testid="register-avatar-error">
                  {avatarError}
                </span>
              ) : (
                <span className="field-help" style={{ display: "block", marginTop: 4 }}>
                  PNG, JPEG, or WebP, up to 2 MB.
                </span>
              )}
            </div>
          </div>
        </div>

        <div className="divider">Account Security</div>

        {/* ---- Password ---- */}
        <div className="field">
          <label htmlFor="reg-password">Password</label>
          <PasswordInput
            id="reg-password"
            autoComplete="new-password"
            placeholder="Create a strong password"
            required
            minLength={8}
            value={form.password}
            onChange={(v) => set("password", v)}
            data-testid="register-password"
            aria-invalid={showError("password") ? "true" : undefined}
          />
          <PasswordStrengthMeter password={form.password} />
          {showError("password") && (
            <span className="field-error">{showError("password")}</span>
          )}
        </div>

        {/* ---- Confirm Password ---- */}
        <div className="field">
          <label htmlFor="reg-confirm">Confirm password</label>
          <PasswordInput
            id="reg-confirm"
            autoComplete="new-password"
            placeholder="Re-enter your password"
            required
            minLength={8}
            value={form.confirmPassword}
            onChange={(v) => set("confirmPassword", v)}
            data-testid="register-confirm"
            aria-invalid={showError("confirmPassword") ? "true" : undefined}
          />
          {showError("confirmPassword") && (
            <span className="field-error">{showError("confirmPassword")}</span>
          )}
          {touched.confirmPassword &&
            !errors.confirmPassword &&
            form.confirmPassword && (
              <span className="field-success"><Check size={14} aria-hidden="true" /> Passwords match</span>
            )}
        </div>

        {/* ---- Security Question ---- */}
        <div className="field">
          <label htmlFor="reg-sq">Security question</label>
          <select
            id="reg-sq"
            value={form.securityQuestionId}
            onChange={(e) => set("securityQuestionId", Number(e.target.value))}
            data-testid="register-sq-id"
          >
            {questions.length === 0 && (
              <option value={0} disabled>
                Loading questions…
              </option>
            )}
            {questions.map((q) => (
              <option key={q.id} value={q.id}>
                {q.text}
              </option>
            ))}
          </select>
        </div>

        <div className="field">
          <label htmlFor="reg-sq-answer">Your answer</label>
          <input
            id="reg-sq-answer"
            placeholder="Something only you would know"
            required
            value={form.securityQuestionAnswer}
            onChange={(e) => set("securityQuestionAnswer", e.target.value)}
            onBlur={() => touch("securityQuestionAnswer")}
            aria-invalid={showError("securityQuestionAnswer") ? "true" : undefined}
            data-testid="register-sq-answer"
          />
          {showError("securityQuestionAnswer") ? (
            <span className="field-error">
              {showError("securityQuestionAnswer")}
            </span>
          ) : (
            <span className="field-help">
              Used to verify your identity if you forget your password.
            </span>
          )}
        </div>

        {/* ---- Newsletter ---- */}
        <div className="checkbox-row">
          <input
            id="reg-newsletter"
            type="checkbox"
            checked={form.subscribeNewsletter}
            onChange={(e) => set("subscribeNewsletter", e.target.checked)}
            data-testid="register-newsletter"
          />
          <label htmlFor="reg-newsletter">Send me travel deals by email</label>
        </div>

        {/* ---- reCAPTCHA ---- */}
        <div className="field" style={{ marginTop: 8 }}>
          <Recaptcha ref={captchaRef} />
        </div>

        <button
          type="submit"
          className="btn btn-gradient btn-full"
          disabled={busy}
          data-testid="register-submit"
        >
          {busy ? (
            <>
              <span className="btn-spinner" />
              Creating account…
            </>
          ) : (
            "Create account"
          )}
        </button>
      </form>
    </AuthLayout>
  );
}
