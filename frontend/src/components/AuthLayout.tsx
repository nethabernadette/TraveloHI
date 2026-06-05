import type { ReactNode } from "react";
import { Link } from "react-router-dom";
import { Moon, Sun } from "lucide-react";
import { useTheme } from "../contexts/ThemeContext";
import "./AuthLayout.scss";

interface Props {
  title: string;
  subtitle?: string;
  children: ReactNode;
  footer?: ReactNode;
  // wide swaps the card's max-width to a roomier 680 px. Use on forms with
  // multi-section content (Register) where 540 feels cramped.
  wide?: boolean;
}

// Centered single-card auth layout. The previous decorative left panel was
// removed in favour of a clean, focused form. The page-level wordmark sits
// above the card so the brand is still present without dominating the layout.
export function AuthLayout({ title, subtitle, children, footer, wide }: Props) {
  const { theme, toggle } = useTheme();
  return (
    <div className="auth-layout">
      <header className="auth-layout__topbar">
        <Link to="/" className="auth-layout__brand" data-testid="auth-layout-logo">
          <img
            src="/images/appLogo/WhiteTraveloHI.png"
            alt="TraveloHI Logo"
            className="auth-layout__logo"
          />
        </Link>
        <button
          className="auth-layout__theme"
          onClick={toggle}
          aria-label="Toggle theme"
          data-testid="theme-toggle"
        >
          {theme === "light" ? <><Moon size={16} aria-hidden="true" /> Dark</> : <><Sun size={16} aria-hidden="true" /> Light</>}
        </button>
      </header>

      <main className="auth-layout__main">
        <div className={`auth-layout__card${wide ? " auth-layout__card--wide" : ""}`}>
          <h1>{title}</h1>
          {subtitle && <p className="auth-layout__subtitle">{subtitle}</p>}
          {children}
        </div>
        {footer && <div className="auth-layout__footer">{footer}</div>}
      </main>
    </div>
  );
}
