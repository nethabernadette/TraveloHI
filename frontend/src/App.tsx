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


function AppRoutes() {
  
  
  useCurrency();

  return (
    <BrowserRouter>
      <Routes>

        <Route path="/login" element={<LoginPage />} />
        <Route path="/register" element={<RegisterPage />} />
        <Route path="/forgot-password" element={<ForgotPasswordPage />} />
        <Route path="/activate" element={<ActivatePage />} />


        <Route path="/" element={<MainLayout><HomePage /></MainLayout>} />
        <Route path="/search" element={<MainLayout><SearchResultPage /></MainLayout>} />
        <Route path="/flight/:id" element={<MainLayout><FlightDetailPage /></MainLayout>} />
        <Route path="/hotel/:id" element={<MainLayout><HotelDetailPage /></MainLayout>} />
        <Route path="/forbidden" element={<MainLayout><ForbiddenPage /></MainLayout>} />


        <Route path="/cart" element={<UserRoute><MainLayout><CartPage /></MainLayout></UserRoute>} />
        <Route path="/my-tickets" element={<UserRoute><MainLayout><MyTicketsPage /></MainLayout></UserRoute>} />
        <Route path="/history" element={<UserRoute><MainLayout><HistoryPage /></MainLayout></UserRoute>} />
        <Route path="/profile" element={<UserRoute><MainLayout><ProfilePage /></MainLayout></UserRoute>} />
        <Route path="/game" element={<UserRoute><MainLayout><GamePage /></MainLayout></UserRoute>} />


        <Route path="/complain" element={<AuthenticatedRoute><MainLayout><ComplainPage /></MainLayout></AuthenticatedRoute>} />


        <Route path="/admin" element={<AdminRoute><MainLayout><AdminPage /></MainLayout></AdminRoute>} />


        <Route path="*" element={<UnknownRoute />} />
      </Routes>
    </BrowserRouter>
  );
}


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
