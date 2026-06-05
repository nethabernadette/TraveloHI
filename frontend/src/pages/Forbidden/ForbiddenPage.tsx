import { Link } from "react-router-dom";
import { ArrowLeft } from "lucide-react";

// Distinct page rather than a toast so the address bar reflects the failure
// — easier to debug, and screen readers announce the route change. Used by
// AdminRoute when a non-admin authed user hits /admin.
export function ForbiddenPage() {
  return (
    <div style={{ maxWidth: 480, margin: "80px auto", textAlign: "center", padding: 24 }}>
      <h1 style={{ fontSize: "5rem", margin: 0 }}>403</h1>
      <h2>Forbidden</h2>
      <p style={{ color: "var(--c-text-muted)", marginBottom: 24 }}>
        You don&apos;t have permission to view this page. If you think this is a mistake,
        contact your administrator.
      </p>
      <Link to="/" className="btn btn-gradient" data-testid="forbidden-home">
        <ArrowLeft size={16} aria-hidden="true" /> Back to Home
      </Link>
    </div>
  );
}
