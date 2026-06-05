import { useEffect, useState, type FormEvent } from "react";
import { Link, useLocation, useNavigate } from "react-router-dom";
import { AuthLayout } from "../../components/AuthLayout";
import { authClient } from "../../api/client";
import { OTPPurpose } from "../../proto/auth";

interface LocationState {
  email?: string;
}

// Activation page lives between Register and Login. After a successful
// registration the server has created the user with IsActivated=false and
// emailed a 6-digit code. The user pastes it here; on success the server
// flips IsActivated and emails a confirmation. Then we bounce to /login
// where they sign in normally (and admin redirect kicks in for admins).
export function ActivatePage() {
  const navigate = useNavigate();
  const location = useLocation();
  const locationState = location.state as LocationState | null;

  const [email, setEmail] = useState(locationState?.email ?? "");
  const [code, setCode] = useState("");
  const [busy, setBusy] = useState(false);
  const [resending, setResending] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [info, setInfo] = useState<string | null>(
    locationState?.email
      ? "We just emailed a 6-digit activation code. Check your inbox."
      : null,
  );

  // Strip non-digits as the user types so paste-from-email doesn't carry over
  // stray whitespace from mail clients.
  useEffect(() => {
    if (code && /\D/.test(code)) {
      setCode(code.replace(/\D/g, "").slice(0, 6));
    }
  }, [code]);

  const onSubmit = async (e: FormEvent) => {
    e.preventDefault();
    setError(null);
    if (!email) {
      setError("Email is required");
      return;
    }
    if (!/^\d{6}$/.test(code)) {
      setError("Enter the 6-digit code from your email");
      return;
    }
    setBusy(true);
    try {
      const res = await authClient.VerifyOTP({
        email,
        code,
        purpose: OTPPurpose.OTP_PURPOSE_ACTIVATION,
      });
      if (!res.verified) {
        setError("That code is invalid or has expired. Request a new one below.");
        return;
      }
      navigate("/login", {
        replace: true,
        state: { activated: true, email },
      });
    } catch (err) {
      setError((err as Error).message);
    } finally {
      setBusy(false);
    }
  };

  const onResend = async () => {
    setError(null);
    setInfo(null);
    if (!email) {
      setError("Enter your email first");
      return;
    }
    setResending(true);
    try {
      // requestOtp defaults to password-reset purpose; we want activation. The
      // RequestOTP RPC accepts a purpose enum so we call it directly here
      // rather than through the context helper.
      await authClient.RequestOTP({
        email,
        purpose: OTPPurpose.OTP_PURPOSE_ACTIVATION,
      });
      setInfo("A fresh code is on the way. Codes expire in 10 minutes.");
    } catch (err) {
      setError((err as Error).message);
    } finally {
      setResending(false);
    }
  };

  return (
    <AuthLayout
      title="Activate your account"
      subtitle="Enter the 6-digit code we emailed you."
      footer={
        <span>
          Wrong email?{" "}
          <Link to="/register" data-testid="back-to-register">
            Start over
          </Link>
        </span>
      }
    >
      {error && (
        <div className="banner banner-error" role="alert" data-testid="activate-error">
          {error}
        </div>
      )}
      {info && (
        <div className="banner banner-info" data-testid="activate-info">
          {info}
        </div>
      )}

      <form onSubmit={onSubmit} noValidate data-testid="activate-form">
        <div className="field">
          <label htmlFor="act-email">Email address</label>
          <input
            id="act-email"
            type="email"
            placeholder="you@example.com"
            required
            value={email}
            onChange={(e) => setEmail(e.target.value)}
            data-testid="activate-email"
            disabled={busy}
          />
        </div>

        <div className="field">
          <label htmlFor="act-code">6-digit code</label>
          <input
            id="act-code"
            inputMode="numeric"
            maxLength={6}
            required
            placeholder="000000"
            value={code}
            onChange={(e) =>
              setCode(e.target.value.replace(/\D/g, "").slice(0, 6))
            }
            data-testid="activate-code"
            style={{
              letterSpacing: "0.3em",
              textAlign: "center",
              fontSize: "var(--fs-xl)",
              fontWeight: 600,
            }}
          />
          <span className="field-help">
            Check your inbox (and spam) for a message from TraveloHI.
          </span>
        </div>

        <button
          type="submit"
          className="btn btn-gradient btn-full"
          disabled={busy}
          data-testid="activate-submit"
        >
          {busy ? (
            <>
              <span className="btn-spinner" /> Activating…
            </>
          ) : (
            "Activate account"
          )}
        </button>

        <div style={{ marginTop: 12, textAlign: "center" }}>
          <button
            type="button"
            className="btn btn-secondary"
            style={{ fontSize: "var(--fs-sm)", height: 36 }}
            onClick={onResend}
            disabled={resending || busy}
            data-testid="activate-resend"
          >
            {resending ? "Sending…" : "Resend code"}
          </button>
        </div>
      </form>
    </AuthLayout>
  );
}
