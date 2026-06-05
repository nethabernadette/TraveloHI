import type { ReactNode } from "react";
import { Navigate, useLocation } from "react-router-dom";
import { useAuth } from "../contexts/AuthContext";

// Centralized redirect target so every guard uses the same query-param shape
// and we can't drift between guards.
function loginRedirect(from: string): string {
  return `/login?next=${encodeURIComponent(from)}`;
}

// While hydrating we render a tiny placeholder so the page doesn't flicker
// through the login redirect on a refresh of an already-authed session.
export function ProtectedRoute({ children }: { children: ReactNode }) {
  const { state } = useAuth();
  const location = useLocation();

  if (state.status === "loading") {
    return <div style={{ padding: 24 }}>Loading…</div>;
  }
  // Treat anything other than a fully-authed state as guest. Belt-and-braces
  // for the case where status reports "authed" but user is null (would only
  // happen on a reducer bug, but if it ever does we still want to redirect
  // rather than crash on `state.user.role`).
  if (state.status !== "authed" || !state.user) {
    return (
      <Navigate
        to={loginRedirect(location.pathname + location.search)}
        replace
        state={{ from: location.pathname }}
      />
    );
  }
  return <>{children}</>;
}

// AuthenticatedRoute allows BOTH roles (admin + normal user) once signed in —
// used for pages both can view, e.g. /complain (user view vs admin view is
// decided inside the page). Identical to ProtectedRoute today, but named so the
// route table reads intentionally and future role tweaks have a home.
export function AuthenticatedRoute({ children }: { children: ReactNode }) {
  return <ProtectedRoute>{children}</ProtectedRoute>;
}

// UserRoute is for CUSTOMER-ONLY pages (cart, checkout, my-tickets, history,
// profile, game). Guests → /login; admins → /admin (admins don't have a
// customer cart/tickets/profile and must not perform customer actions). This
// is the route-level half of the "admin can't act as a customer" rule; the
// backend enforces the other half.
export function UserRoute({ children }: { children: ReactNode }) {
  const { state } = useAuth();
  const location = useLocation();

  if (state.status === "loading") {
    return <div style={{ padding: 24 }}>Loading…</div>;
  }
  if (state.status !== "authed" || !state.user) {
    return (
      <Navigate
        to={loginRedirect(location.pathname + location.search)}
        replace
        state={{ from: location.pathname }}
      />
    );
  }
  if (state.user.role === "admin") {
    // Admins have no customer flows — send them to their dashboard.
    return <Navigate to="/admin" replace />;
  }
  return <>{children}</>;
}

// AdminRoute is ProtectedRoute + a role check. Non-admin authed users bounce
// to /forbidden so the address bar makes the failure mode obvious; guests
// follow the normal /login redirect. The role claim is set by auth-service at
// Login and persisted in localStorage via AuthContext.
export function AdminRoute({ children }: { children: ReactNode }) {
  const { state } = useAuth();
  const location = useLocation();

  if (state.status === "loading") {
    return <div style={{ padding: 24 }}>Loading…</div>;
  }
  if (state.status !== "authed" || !state.user) {
    return (
      <Navigate
        to={loginRedirect(location.pathname + location.search)}
        replace
        state={{ from: location.pathname }}
      />
    );
  }
  if (state.user.role !== "admin") {
    return <Navigate to="/forbidden" replace />;
  }
  return <>{children}</>;
}

// UnknownRoute is the catch-all for /something-that-doesn't-exist.
//   - Authed users → home (familiar landing).
//   - Anonymous users → login (matches the spec: "guest hitting a protected
//     or unknown page goes to Login").
// During hydration we render the same Loading placeholder so we don't
// briefly bounce a refreshed session to /login by mistake.
export function UnknownRoute() {
  const { state } = useAuth();
  if (state.status === "loading") {
    return <div style={{ padding: 24 }}>Loading…</div>;
  }
  if (state.status === "authed") {
    return <Navigate to="/" replace />;
  }
  return <Navigate to="/login" replace />;
}
