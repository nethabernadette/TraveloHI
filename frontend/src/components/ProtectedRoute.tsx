import type { ReactNode } from "react";
import { Navigate, useLocation } from "react-router-dom";
import { useAuth } from "../contexts/AuthContext";


function loginRedirect(from: string): string {
  return `/login?next=${encodeURIComponent(from)}`;
}


export function ProtectedRoute({ children }: { children: ReactNode }) {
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
  return <>{children}</>;
}


export function AuthenticatedRoute({ children }: { children: ReactNode }) {
  return <ProtectedRoute>{children}</ProtectedRoute>;
}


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
    
    return <Navigate to="/admin" replace />;
  }
  return <>{children}</>;
}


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
