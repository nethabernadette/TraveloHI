import { useEffect, useState, type FormEvent } from "react";
import { Link, useNavigate } from "react-router-dom";
import { ArrowLeft, Check } from "lucide-react";
import { AuthLayout } from "../../components/AuthLayout";
import { PasswordInput } from "../../components/PasswordInput";
import { PasswordStrengthMeter } from "../../components/PasswordStrengthMeter";
import { useAuth } from "../../contexts/AuthContext";
import { isValidEmail, isValidPassword } from "../../utils/validators";

// 3-step flow:
//   email   -> RequestOTP + LookupSecurityQuestion in parallel
//   verify  -> VerifyOTP (returns reset token)
//   reset   -> ResetPassword with security answer + new password
type Step = "email" | "verify" | "reset";

function StepIndicator({ current }: { current: Step }) {
  const steps: Step[] = ["email", "verify", "reset"];
  const idx = steps.indexOf(current);

  return (
    <div className="step-indicator" data-testid="fp-step-indicator">
      {steps.map((step, i) => (
        <div key={step} style={{ display: "flex", alignItems: "center", gap: 8 }}>
          <div
            className={`step-indicator__dot ${
              i < idx ? "done" : i === idx ? "active" : ""
            }`}
          />
          {i < steps.length - 1 && (
            <div
              className={`step-indicator__line ${i < idx ? "done" : ""}`}
            />
          )}
        </div>
      ))}
    </div>
  );
}

const STEP_LABELS: Record<Step, string> = {
  email: "We'll email you a one-time code.",
  verify: "Check your inbox for the 6-digit code.",
  reset: "Choose a new password and confirm your identity.",
};

export function ForgotPasswordPage() {
  const { requestOtp, verifyOtp, lookupSecurityQuestion, resetPassword } = useAuth();
  const navigate = useNavigate();

  const [step, setStep] = useState<Step>("email");
  const [email, setEmail] = useState("");
  const [code, setCode] = useState("");
  const [resetToken, setResetToken] = useState("");
  const [questionText, setQuestionText] = useState("");
  const [securityAnswer, setSecurityAnswer] = useState("");
  const [newPassword, setNewPassword] = useState("");
  const [confirmPassword, setConfirmPassword] = useState("");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [info, setInfo] = useState<string | null>(null);
  const [otpExpiresAt, setOtpExpiresAt] = useState(0);
  const [countdown, setCountdown] = useState(0);

  // Countdown timer for OTP expiry
  useEffect(() => {
    if (otpExpiresAt <= 0) return;
    const update = () => {
      const remaining = Math.max(0, Math.floor((otpExpiresAt * 1000 - Date.now()) / 1000));
      setCountdown(remaining);
    };
    update();
    const id = setInterval(update, 1000);
    return () => clearInterval(id);
  }, [otpExpiresAt]);

  const onRequest = async (e: FormEvent) => {
    e.preventDefault();
    if (busy) return;
    setError(null);
    setInfo(null);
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
      const [otpRes, sq] = await Promise.all([
        requestOtp(email),
        lookupSecurityQuestion(email),
      ]);
      setQuestionText(sq.found ? sq.questionText : "");
      setOtpExpiresAt(otpRes.expiresAt);
      setInfo(
        "If an account exists for that email, we just sent a 6-digit code. Check your inbox."
      );
      setStep("verify");
    } catch (err) {
      setError((err as Error).message);
    } finally {
      setBusy(false);
    }
  };

  const onVerify = async (e: FormEvent) => {
    e.preventDefault();
    if (busy) return;
    setError(null);
    if (!/^\d{6}$/.test(code)) {
      setError("Enter the 6-digit code from your email.");
      return;
    }
    setBusy(true);
    try {
      const tok = await verifyOtp(email, code);
      setResetToken(tok);
      setStep("reset");
    } catch (err) {
      setError((err as Error).message);
    } finally {
      setBusy(false);
    }
  };

  const onReset = async (e: FormEvent) => {
    e.preventDefault();
    if (busy) return;
    setError(null);

    if (!securityAnswer.trim()) {
      setError("Answer your security question to confirm your identity.");
      return;
    }
    const pwCheck = isValidPassword(newPassword);
    if (!pwCheck.valid) {
      setError(pwCheck.reason ?? "Invalid password.");
      return;
    }
    if (newPassword !== confirmPassword) {
      setError("Passwords don't match.");
      return;
    }
    // Backend re-checks against the stored hash; this client-side guard is
    // best-effort but catches the obvious "I forgot, but typed the same one"
    // case before a round-trip.

    setBusy(true);
    try {
      await resetPassword({ email, resetToken, securityAnswer, newPassword });
      navigate("/login", { replace: true, state: { resetOk: true } });
    } catch (err) {
      setError((err as Error).message);
    } finally {
      setBusy(false);
    }
  };

  const formatCountdown = (sec: number) => {
    const m = Math.floor(sec / 60);
    const s = sec % 60;
    return `${m}:${s.toString().padStart(2, "0")}`;
  };

  return (
    <AuthLayout
      title="Reset your password"
      subtitle={STEP_LABELS[step]}
      footer={
        <span>
          <Link to="/login" data-testid="login-link">
            <ArrowLeft size={16} aria-hidden="true" /> Back to sign in
          </Link>
        </span>
      }
    >
      <StepIndicator current={step} />

      {error && (
        <div className="banner banner-error" role="alert" data-testid="fp-error">
          {error}
        </div>
      )}
      {info && step === "verify" && (
        <div className="banner banner-info" data-testid="fp-info">
          {info}
        </div>
      )}

      {/* ---- Step 1: Email ---- */}
      {step === "email" && (
        <form
          onSubmit={onRequest}
          noValidate
          data-testid="fp-email-form"
          style={{ animation: "fadeInUp 0.3s ease" }}
        >
          <div className="field">
            <label htmlFor="fp-email">Email address</label>
            <input
              id="fp-email"
              type="email"
              placeholder="you@example.com"
              required
              value={email}
              onChange={(e) => setEmail(e.target.value)}
              data-testid="fp-email"
            />
            <span className="field-help">
              We'll send a reset code to this address
            </span>
          </div>
          <button
            type="submit"
            className="btn btn-gradient btn-full"
            disabled={busy}
            data-testid="fp-request-submit"
          >
            {busy ? (
              <>
                <span className="btn-spinner" />
                Sending…
              </>
            ) : (
              "Send reset code"
            )}
          </button>
        </form>
      )}

      {/* ---- Step 2: Verify OTP ---- */}
      {step === "verify" && (
        <form
          onSubmit={onVerify}
          noValidate
          data-testid="fp-verify-form"
          style={{ animation: "slideInRight 0.3s ease" }}
        >
          <div className="field">
            <label htmlFor="fp-code">6-digit code</label>
            <input
              id="fp-code"
              inputMode="numeric"
              maxLength={6}
              required
              placeholder="000000"
              value={code}
              onChange={(e) =>
                setCode(e.target.value.replace(/\D/g, "").slice(0, 6))
              }
              data-testid="fp-code"
              style={{
                letterSpacing: "0.3em",
                textAlign: "center",
                fontSize: "var(--fs-xl)",
                fontWeight: 600,
              }}
            />
            <div
              style={{
                display: "flex",
                justifyContent: "space-between",
                alignItems: "center",
              }}
            >
              <span className="field-help">Sent to {email}</span>
              {countdown > 0 && (
                <span className="field-help" data-testid="fp-countdown">
                  Expires in {formatCountdown(countdown)}
                </span>
              )}
            </div>
          </div>
          <button
            type="submit"
            className="btn btn-gradient btn-full"
            disabled={busy}
            data-testid="fp-verify-submit"
          >
            {busy ? (
              <>
                <span className="btn-spinner" />
                Verifying…
              </>
            ) : (
              "Verify code"
            )}
          </button>

          <div style={{ marginTop: 12, textAlign: "center" }}>
            <button
              type="button"
              className="btn btn-secondary"
              style={{ fontSize: "var(--fs-sm)", height: 36, marginTop: 8 }}
              onClick={() => {
                setStep("email");
                setCode("");
                setInfo(null);
              }}
              data-testid="fp-back-email"
            >
              Use a different email
            </button>
          </div>
        </form>
      )}

      {/* ---- Step 3: New Password ---- */}
      {step === "reset" && (
        <form
          onSubmit={onReset}
          noValidate
          data-testid="fp-reset-form"
          style={{ animation: "slideInRight 0.3s ease" }}
        >
          {questionText ? (
            <div className="field">
              <label>Security question</label>
              <div
                style={{
                  fontWeight: 600,
                  fontSize: "var(--fs-sm)",
                  padding: "10px 14px",
                  background: "var(--c-bg-muted)",
                  borderRadius: "var(--r-sm)",
                  border: "1px solid var(--c-border)",
                }}
                data-testid="fp-sq-text"
              >
                {questionText}
              </div>
            </div>
          ) : (
            // We reach this branch when LookupSecurityQuestion returned
            // found=false (no security question on file for this account, or
            // the account doesn't exist). To stay anti-enumeration-friendly
            // we don't reveal which case it is — the UI just stops short of
            // letting the user finish the reset.
            <div className="banner banner-info" data-testid="fp-no-question">
              We couldn't load a security question for that email. Please go
              back and check the address, or contact support.
            </div>
          )}

          <div className="field">
            <label htmlFor="fp-sq">Your answer</label>
            <input
              id="fp-sq"
              required
              placeholder="Answer your security question"
              value={securityAnswer}
              onChange={(e) => setSecurityAnswer(e.target.value)}
              data-testid="fp-sq-answer"
            />
          </div>

          <div className="divider">New Password</div>

          <div className="field">
            <label htmlFor="fp-new">New password</label>
            <PasswordInput
              id="fp-new"
              autoComplete="new-password"
              placeholder="Create a strong password"
              required
              minLength={8}
              value={newPassword}
              onChange={setNewPassword}
              data-testid="fp-new"
            />
            <PasswordStrengthMeter password={newPassword} />
          </div>

          <div className="field">
            <label htmlFor="fp-confirm">Confirm new password</label>
            <PasswordInput
              id="fp-confirm"
              autoComplete="new-password"
              placeholder="Re-enter your new password"
              required
              minLength={8}
              value={confirmPassword}
              onChange={setConfirmPassword}
              data-testid="fp-confirm"
            />
            {confirmPassword && newPassword === confirmPassword && (
              <span className="field-success"><Check size={14} aria-hidden="true" /> Passwords match</span>
            )}
            {confirmPassword && newPassword !== confirmPassword && (
              <span className="field-error">Passwords don't match</span>
            )}
          </div>

          <button
            type="submit"
            className="btn btn-gradient btn-full"
            disabled={busy || !questionText}
            data-testid="fp-reset-submit"
          >
            {busy ? (
              <>
                <span className="btn-spinner" />
                Resetting…
              </>
            ) : (
              "Reset password"
            )}
          </button>
        </form>
      )}
    </AuthLayout>
  );
}
