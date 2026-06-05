import { useRef, useState, type FormEvent } from "react";
import { Link, useLocation, useNavigate } from "react-router-dom";
import { Check, KeyRound, Mail } from "lucide-react";
import { AuthLayout } from "../../components/AuthLayout";
import { PasswordInput } from "../../components/PasswordInput";
import { Recaptcha, type RecaptchaHandle } from "../../components/Recaptcha";
import { useAuth } from "../../contexts/AuthContext";
import { isValidEmail } from "../../utils/validators";
import { safeNext } from "../../utils/safeNext";


const RECAPTCHA_REQUIRED = !!(import.meta as { env?: { VITE_RECAPTCHA_SITE_KEY?: string } }).env?.VITE_RECAPTCHA_SITE_KEY;

interface LocationState {
  from?: string;
  resetOk?: boolean;
  registered?: boolean;
  activated?: boolean;
  email?: string;
}


type Mode = "password" | "otp";

export function LoginPage() {
  const { login, requestLoginOtp, loginWithOtp, state } = useAuth();
  const navigate = useNavigate();
  const location = useLocation();
  const captchaRef = useRef<RecaptchaHandle>(null);
  const locationState = location.state as LocationState | null;


  const expiredReason = new URLSearchParams(location.search).get("reason");

  const [mode, setMode] = useState<Mode>("password");
  
  
  const [email, setEmail] = useState(locationState?.email ?? "");
  const [password, setPassword] = useState("");

  
  const [otp, setOtp] = useState("");
  const [otpSent, setOtpSent] = useState(false);
  const [otpExpiresAt, setOtpExpiresAt] = useState(0);

  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [touched, setTouched] = useState<{ email?: boolean; password?: boolean; otp?: boolean }>({});

  const emailError = touched.email && !email
    ? "Email is required"
    : touched.email && !isValidEmail(email)
    ? "Enter a valid .com email address"
    : null;
  const passwordError = touched.password && !password ? "Password is required" : null;
  const otpError = touched.otp && otp.length !== 6 ? "Enter the 6-digit code" : null;


  const redirectAfterLogin = (role: string) => {
    const nextParam = new URLSearchParams(location.search).get("next");
    const safeFromParam = safeNext(nextParam);
    const safeFromState = safeNext(locationState?.from ?? null);
    const explicit = safeFromParam ?? safeFromState;
    if (explicit) {
      navigate(explicit, { replace: true });
      return;
    }
    navigate(role === "admin" ? "/admin" : "/", { replace: true });
  };

  const onPasswordSubmit = async (e: FormEvent) => {
    e.preventDefault();


    if (busy) return;
    setError(null);
    setTouched({ email: true, password: true });
    if (!email || !password) {
      setError("Email and password are required.");
      return;
    }
    if (!isValidEmail(email)) {
      setError("Invalid email format — must look like name@example.com.");
      return;
    }
    const captchaToken = captchaRef.current?.getValue() ?? "";
    if (RECAPTCHA_REQUIRED && !captchaToken) {


      setError("Please complete the reCAPTCHA challenge before signing in.");
      return;
    }
    setBusy(true);
    try {
      const res = await login(email, password, captchaToken);
      redirectAfterLogin(res?.role ?? state.user?.role ?? "user");
    } catch (err) {
      setError((err as Error).message);
      captchaRef.current?.reset();
    } finally {
      setBusy(false);
    }
  };


  const onSendOtp = async () => {
    if (busy) return;
    setError(null);
    setTouched((t) => ({ ...t, email: true }));
    if (!email) {
      setError("Email is required.");
      return;
    }
    if (!isValidEmail(email)) {
      setError("Invalid email format — must look like name@example.com.");
      return;
    }
    setBusy(true);
    try {
      const res = await requestLoginOtp(email);
      setOtpSent(true);
      setOtpExpiresAt(res.expiresAt);
    } catch (err) {
      setError((err as Error).message);
    } finally {
      setBusy(false);
    }
  };


  const onOtpSubmit = async (e: FormEvent) => {
    e.preventDefault();
    if (busy) return;
    setError(null);
    setTouched({ email: true, otp: true });
    if (!email || !isValidEmail(email)) {
      setError("Invalid email format — must look like name@example.com.");
      return;
    }
    if (otp.length !== 6) {
      setError("Enter the 6-digit code from your email.");
      return;
    }
    const captchaToken = captchaRef.current?.getValue() ?? "";
    if (RECAPTCHA_REQUIRED && !captchaToken) {
      setError("Please complete the reCAPTCHA challenge before signing in.");
      return;
    }
    setBusy(true);
    try {
      const res = await loginWithOtp(email, otp, captchaToken);
      redirectAfterLogin(res?.role ?? state.user?.role ?? "user");
    } catch (err) {
      setError((err as Error).message);
      captchaRef.current?.reset();
    } finally {
      setBusy(false);
    }
  };

  return (
    <AuthLayout
      title="Welcome back"
      subtitle="Sign in to your TraveloHI account"
      footer={
        <span>
          New here?{" "}
          <Link to="/register" data-testid="register-link">
            Create an account
          </Link>
        </span>
      }
    >

      <div className="auth-tabs" data-testid="login-mode-tabs" role="tablist" style={{ display: "flex", gap: 8, marginBottom: 16 }}>
        <button
          type="button"
          role="tab"
          aria-selected={mode === "password"}
          className={`btn btn-secondary${mode === "password" ? " active" : ""}`}
          onClick={() => { setMode("password"); setError(null); }}
          data-testid="login-tab-password"
          style={{ flex: 1, height: 36, fontSize: "0.85rem", borderRadius: 8, ...(mode === "password" ? { background: "var(--c-brand-500)", color: "#fff" } : {}) }}
        >
          <KeyRound size={16} aria-hidden="true" /> Password
        </button>
        <button
          type="button"
          role="tab"
          aria-selected={mode === "otp"}
          className={`btn btn-secondary${mode === "otp" ? " active" : ""}`}
          onClick={() => { setMode("otp"); setError(null); }}
          data-testid="login-tab-otp"
          style={{ flex: 1, height: 36, fontSize: "0.85rem", borderRadius: 8, ...(mode === "otp" ? { background: "var(--c-brand-500)", color: "#fff" } : {}) }}
        >
          <Mail size={16} aria-hidden="true" /> OTP Code
        </button>
      </div>

      {locationState?.resetOk && (
        <div className="banner banner-success" role="status">
          <Check size={16} aria-hidden="true" /> Password reset successful! Sign in with your new password.
        </div>
      )}
      {expiredReason && (
        <div className="banner banner-info" role="status" data-testid="session-expired-banner">
          {expiredReason === "session_superseded"
            ? "You were signed out because the same account signed in from another place. Sign in again to continue."
            : "Your session has expired. Please sign in again."}
        </div>
      )}
      {locationState?.registered && (
        <div className="banner banner-success" role="status" data-testid="registered-banner">
          <Check size={16} aria-hidden="true" /> Account created! Solve the captcha and sign in to continue.
        </div>
      )}
      {locationState?.activated && (
        <div className="banner banner-success" role="status" data-testid="activated-banner">
          <Check size={16} aria-hidden="true" /> Email verified — your account is now active. Sign in to continue.
        </div>
      )}
      {error && (
        <div className="banner banner-error" role="alert" data-testid="login-error">{error}</div>
      )}

      {mode === "password" ? (
        <form onSubmit={onPasswordSubmit} noValidate data-testid="login-form">
          <div className="field">
            <label htmlFor="login-email">Email</label>
            <input
              id="login-email"
              type="email"
              autoComplete="email"
              placeholder="you@example.com"
              value={email}
              onChange={(e) => setEmail(e.target.value)}
              onBlur={() => setTouched((t) => ({ ...t, email: true }))}
              required
              aria-invalid={emailError ? "true" : undefined}
              data-testid="login-email"
            />
            {emailError && <span className="field-error">{emailError}</span>}
          </div>

          <div className="field">
            <label htmlFor="login-password">Password</label>
            <PasswordInput
              id="login-password"
              autoComplete="current-password"
              placeholder="Enter your password"
              value={password}
              onChange={setPassword}
              required
              data-testid="login-password"
              aria-invalid={passwordError ? "true" : undefined}
            />
            {passwordError && <span className="field-error">{passwordError}</span>}
          </div>

          <div className="field">
            <Recaptcha ref={captchaRef} />
          </div>

          <button
            type="submit"
            className="btn btn-gradient btn-full"
            disabled={busy}
            data-testid="login-submit"
          >
            {busy ? (<><span className="btn-spinner" /> Signing in…</>) : "Sign in"}
          </button>

          <div style={{ marginTop: 16, textAlign: "center" }}>
            <Link to="/forgot-password" data-testid="forgot-link">Forgot your password?</Link>
          </div>
        </form>
      ) : (
        <form onSubmit={onOtpSubmit} noValidate data-testid="login-otp-form">
          <div className="field">
            <label htmlFor="login-otp-email">Email</label>
            <input
              id="login-otp-email"
              type="email"
              autoComplete="email"
              placeholder="you@example.com"
              value={email}
              onChange={(e) => setEmail(e.target.value)}
              onBlur={() => setTouched((t) => ({ ...t, email: true }))}
              required
              aria-invalid={emailError ? "true" : undefined}
              data-testid="login-otp-email"
              disabled={otpSent}
            />
            {emailError && <span className="field-error">{emailError}</span>}
          </div>

          {!otpSent ? (
            <>
              <button
                type="button"
                className="btn btn-gradient btn-full"
                onClick={onSendOtp}
                disabled={busy}
                data-testid="login-otp-send"
              >
                {busy ? "Sending…" : "Send code to email"}
              </button>
              <p style={{ marginTop: 12, fontSize: "0.85rem", color: "var(--c-text-muted)", textAlign: "center" }}>
                We&apos;ll email a 6-digit code valid for 10 minutes.
              </p>
            </>
          ) : (
            <>
              <div className="field">
                <label htmlFor="login-otp-code">6-digit code</label>
                <input
                  id="login-otp-code"
                  type="text"
                  inputMode="numeric"
                  autoComplete="one-time-code"
                  pattern="[0-9]{6}"
                  maxLength={6}
                  placeholder="123456"
                  value={otp}
                  onChange={(e) => setOtp(e.target.value.replace(/\D/g, "").slice(0, 6))}
                  onBlur={() => setTouched((t) => ({ ...t, otp: true }))}
                  required
                  aria-invalid={otpError ? "true" : undefined}
                  data-testid="login-otp-code"
                  style={{ fontSize: "1.5rem", letterSpacing: "0.4em", textAlign: "center" }}
                />
                {otpError && <span className="field-error">{otpError}</span>}
                {otpExpiresAt > 0 && (
                  <span style={{ fontSize: "0.75rem", color: "var(--c-text-muted)" }}>
                    Code expires at {new Date(otpExpiresAt * 1000).toLocaleTimeString()}
                  </span>
                )}
              </div>
              <div className="field">
                <Recaptcha ref={captchaRef} />
              </div>
              <button
                type="submit"
                className="btn btn-gradient btn-full"
                disabled={busy}
                data-testid="login-otp-submit"
              >
                {busy ? (<><span className="btn-spinner" /> Verifying…</>) : "Verify & sign in"}
              </button>
              <button
                type="button"
                className="btn btn-secondary btn-full"
                style={{ marginTop: 8 }}
                onClick={() => { setOtpSent(false); setOtp(""); setError(null); }}
                data-testid="login-otp-resend"
              >
                Use a different email
              </button>
            </>
          )}
        </form>
      )}
    </AuthLayout>
  );
}
