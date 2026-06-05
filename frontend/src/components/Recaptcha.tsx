import { forwardRef, useImperativeHandle, useRef } from "react";
import ReCAPTCHA from "react-google-recaptcha";

// Single place that hides the reCAPTCHA component behind a clean ref-based
// API. Callers get .getValue() and .reset().

export interface RecaptchaHandle {
  getValue: () => string;
  reset: () => void;
}

interface Props {
  onChange?: (value: string | null) => void;
}

const SITE_KEY = (import.meta as any).env.VITE_RECAPTCHA_SITE_KEY ?? "";

export const Recaptcha = forwardRef<RecaptchaHandle, Props>(function Recaptcha(
  { onChange },
  ref,
) {
  const inner = useRef<ReCAPTCHA>(null);

  useImperativeHandle(ref, () => ({
    getValue: () => inner.current?.getValue() ?? "",
    reset: () => inner.current?.reset(),
  }));

  if (!SITE_KEY) {
    return (
      <div className="banner banner-info">
        reCAPTCHA disabled (set VITE_RECAPTCHA_SITE_KEY to enable).
      </div>
    );
  }

  // The Google widget is a fixed-size iframe (304×78). We can't truly stretch
  // it without breaking its rendering, so the strategy is: center it inside a
  // wrapper that shares the form's horizontal alignment, and let the parent
  // card cap it via overflow-hidden + max-width on its children. On narrow
  // screens we scale via CSS `transform: scale(...)` only if it would
  // overflow — but we deliberately don't apply that hack by default.
  return (
    <div className="recaptcha-wrap">
      <ReCAPTCHA ref={inner} sitekey={SITE_KEY} onChange={onChange} />
    </div>
  );
});
