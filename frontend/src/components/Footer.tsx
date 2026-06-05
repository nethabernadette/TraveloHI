import { Link } from "react-router-dom";
import { ArrowUpRight } from "lucide-react";
import "./Footer.scss";

// External wraps an <a> with the safe-default attribute set the QA
// checklist requires: `target="_blank"` plus `rel="noopener noreferrer"`
// to prevent the opened page from getting a handle on `window.opener` or
// leaking the Referer header. Visually it appends a small "↗" affordance
// so users can tell at a glance the link leaves the app.
function External({ href, children, "data-testid": testId }: { href: string; children: React.ReactNode; "data-testid"?: string }) {
  return (
    <a href={href} target="_blank" rel="noopener noreferrer" data-testid={testId}>
      {children}
      <span aria-hidden className="footer__external-icon"><ArrowUpRight size={14} aria-hidden="true" /></span>
    </a>
  );
}

export function Footer() {
  return (
    <footer className="footer" data-testid="footer">
      <div className="footer__inner">
        <div className="footer__brand">
          <h3>TraveloHI</h3>
          <p>Your journey starts here. Book flights, hotels, and more — all in one platform.</p>
        </div>

        <div className="footer__links">
          {/* Internal column: ≥4 in-app routes. Per the QA checklist these
              must use real router paths, never "#" placeholders. */}
          <div className="footer__col" data-testid="footer-internal">
            <h4>Explore</h4>
            <Link to="/">Home</Link>
            <Link to="/search?type=flight">Flights</Link>
            <Link to="/search?type=hotel">Hotels</Link>
            <Link to="/game">Play & Win</Link>
            <Link to="/complain">Help Center</Link>
          </div>

          <div className="footer__col">
            <h4>Account</h4>
            <Link to="/profile">My Profile</Link>
            <Link to="/my-tickets">My Tickets</Link>
            <Link to="/history">Booking History</Link>
            <Link to="/cart">My Cart</Link>
          </div>

          {/* External column: ≥5 real partner / reference sites. All open
              in a new tab; rel="noopener noreferrer" keeps the host page
              isolated from the opener context. */}
          <div className="footer__col" data-testid="footer-external">
            <h4>Travel Resources</h4>
            <External href="https://www.indonesia.travel/id/id/" data-testid="ext-travel">Indonesia Travel</External>
            <External href="https://www.imigrasi.go.id/" data-testid="ext-imigrasi">Imigration Information</External>
            <External href="https://www.who.int/travel-advice" data-testid="ext-who">WHO Travel Advice</External>
            <External href="https://www.bmkg.go.id/" data-testid="ext-timeanddate">BMKG Weather Forecast</External>
            <External href="https://www.iatatravelcentre.com/" data-testid="ext-iata">IATA Travel Centre</External>
            <External href="https://maps.google.com/" data-testid="ext-maps">Google Maps</External>
          </div>
        </div>
      </div>

      <div className="footer__bottom">
        <p>© {new Date().getFullYear()} TraveloHI. All rights reserved.</p>
      </div>
    </footer>
  );
}
