import { forwardRef, useImperativeHandle, useRef } from "react";
import ReCAPTCHA from "react-google-recaptcha";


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


  return (
    <div className="recaptcha-wrap">
      <ReCAPTCHA ref={inner} sitekey={SITE_KEY} onChange={onChange} />
    </div>
  );
});
