import { BrowserRouter, Route, Routes } from "react-router-dom";
import { MainLayout } from "./components/MainLayout";
import { AdminRoute, AuthenticatedRoute, ProtectedRoute, UnknownRoute, UserRoute } from "./components/ProtectedRoute";
import { AuthProvider } from "./contexts/AuthContext";
import { CurrencyProvider, useCurrency } from "./contexts/CurrencyContext";
import { ThemeProvider } from "./contexts/ThemeContext";
import { ActivatePage } from "./pages/Activate/ActivatePage";
import { AdminPage } from "./pages/Admin/AdminPage";
import { CartPage } from "./pages/Cart/CartPage";
import { ComplainPage } from "./pages/Complain/ComplainPage";
import { FlightDetailPage } from "./pages/FlightDetail/FlightDetailPage";
import { ForbiddenPage } from "./pages/Forbidden/ForbiddenPage";
import { ForgotPasswordPage } from "./pages/ForgotPassword/ForgotPasswordPage";
import { GamePage } from "./pages/Game/GamePage";
import { HistoryPage } from "./pages/History/HistoryPage";
import { HomePage } from "./pages/Home/HomePage";
import { HotelDetailPage } from "./pages/HotelDetail/HotelDetailPage";
import { LoginPage } from "./pages/Login/LoginPage";
import { MyTicketsPage } from "./pages/MyTickets/MyTicketsPage";
import { ProfilePage } from "./pages/Profile/ProfilePage";
import { RegisterPage } from "./pages/Register/RegisterPage";
import { SearchResultPage } from "./pages/SearchResult/SearchResultPage";

// AppRoutes consumes useCurrency() purely to subscribe to currency + FX-rate
// changes. Because it reads the context, a currency toggle (or a live-rate
// arrival) re-renders THIS component, which recreates every <Route> element
// below — forcing the routed page to re-render and re-run formatPrice() with
// the new currency. Without this, the pages (which import formatPrice
// directly rather than via useCurrency) would keep their stale prices until
// the next navigation, because CurrencyProvider's {children} is a stable
// element reference that React bails out of re-rendering.
function AppRoutes() {
  // Subscribe — the returned values aren't used directly here; reading them
  // is what wires this component to currency state changes.
  useCurrency();

  return (
    <BrowserRouter>
      <Routes>
        {/* Auth pages — own layout, never gated */}
        <Route path="/login" element={<LoginPage />} />
        <Route path="/register" element={<RegisterPage />} />
        <Route path="/forgot-password" element={<ForgotPasswordPage />} />
        <Route path="/activate" element={<ActivatePage />} />

        {/* Public pages — MainLayout (NavBar + Footer) */}
        <Route path="/" element={<MainLayout><HomePage /></MainLayout>} />
        <Route path="/search" element={<MainLayout><SearchResultPage /></MainLayout>} />
        <Route path="/flight/:id" element={<MainLayout><FlightDetailPage /></MainLayout>} />
        <Route path="/hotel/:id" element={<MainLayout><HotelDetailPage /></MainLayout>} />
        <Route path="/forbidden" element={<MainLayout><ForbiddenPage /></MainLayout>} />

        {/* Customer-only pages — guests bounce to /login, ADMINS bounce to
            /admin (admins have no customer cart/tickets/history/profile/game). */}
        <Route path="/cart" element={<UserRoute><MainLayout><CartPage /></MainLayout></UserRoute>} />
        <Route path="/my-tickets" element={<UserRoute><MainLayout><MyTicketsPage /></MainLayout></UserRoute>} />
        <Route path="/history" element={<UserRoute><MainLayout><HistoryPage /></MainLayout></UserRoute>} />
        <Route path="/profile" element={<UserRoute><MainLayout><ProfilePage /></MainLayout></UserRoute>} />
        <Route path="/game" element={<UserRoute><MainLayout><GamePage /></MainLayout></UserRoute>} />

        {/* Both roles (user view vs admin view decided inside the page) */}
        <Route path="/complain" element={<AuthenticatedRoute><MainLayout><ComplainPage /></MainLayout></AuthenticatedRoute>} />

        {/* Admin-only — non-admin authed users get /forbidden */}
        <Route path="/admin" element={<AdminRoute><MainLayout><AdminPage /></MainLayout></AdminRoute>} />

        {/* Unknown URL fallback — guests bounce to /login, authed to /
            See ProtectedRoute.UnknownRoute. */}
        <Route path="*" element={<UnknownRoute />} />
      </Routes>
    </BrowserRouter>
  );
}

// Single source of truth for routes. ProtectedRoute kicks unauth callers to
// /login?next=<original-path>; AdminRoute additionally requires role=admin
// and bounces non-admin authed users to /forbidden.
export function App() {
  return (
    <ThemeProvider>
      <AuthProvider>
        <CurrencyProvider>
          <AppRoutes />
        </CurrencyProvider>
      </AuthProvider>
    </ThemeProvider>
  );
}
