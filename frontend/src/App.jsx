
import { useState } from "react";

import api, { setAuthToken } from "./services/api";

import Login from "./components/Login";
import Header from "./components/Header";

import AdminDashboard from "./pages/AdminDashboard";
import StudentDashboard from "./pages/StudentDashboard";
import HallTicket from "./pages/HallTicket";

function App() {
  const [token, setToken] = useState(localStorage.getItem("token"));

  const [user, setUser] = useState(() => {
    const savedUser = localStorage.getItem("user");
    return savedUser ? JSON.parse(savedUser) : null;
  });

  const [error, setError] = useState("");
  const [loading, setLoading] = useState(false);
  const [selectedTicket, setSelectedTicket] = useState(null);
  const [ticketLoading, setTicketLoading] = useState(false);
  const [ticketError, setTicketError] = useState("");

  if (token) {
    setAuthToken(token);
  }

  const handleLogin = async (email, password) => {
    setLoading(true);
    setError("");

    try {
      const response = await api.post("/auth/login", {
        email,
        password,
      });

      const { token, user } = response.data;

      localStorage.setItem("token", token);
      localStorage.setItem("user", JSON.stringify(user));

      setAuthToken(token);
      setToken(token);
      setUser(user);
    } catch (err) {
      setError(err.response?.data?.error || "Login failed.");
    } finally {
      setLoading(false);
    }
  };

  const handleLogout = () => {
    localStorage.removeItem("token");
    localStorage.removeItem("user");

    setAuthToken(null);
    setToken(null);
    setUser(null);
    setSelectedTicket(null);
  };

  const handleViewTicket = async (ticketId) => {
    setTicketLoading(true);
    setTicketError("");

    try {
      const response = await api.get(`/student/tickets/${ticketId}`);

      setSelectedTicket(response.data.ticket || response.data);
    } catch (err) {
      setTicketError(
        err.response?.data?.error || "Unable to load hall ticket."
      );
    } finally {
      setTicketLoading(false);
    }
  };

  if (!token || !user) {
    return (
      <Login
        onLogin={handleLogin}
        error={error}
        loading={loading}
      />
    );
  }

  // Display selected hall ticket
  if (selectedTicket) {
    return (
      <HallTicket
        ticket={selectedTicket}
        user={user}
        onBack={() => setSelectedTicket(null)}
      />
    );
  }

  return (
    <div className="min-h-screen bg-slate-100">
      <Header user={user} onLogout={handleLogout} />

      {ticketLoading && (
        <p className="p-6 text-center">Loading hall ticket...</p>
      )}

      {ticketError && (
        <p className="mx-auto mt-4 max-w-6xl rounded-lg bg-red-50 p-4 text-red-600">
          {ticketError}
        </p>
      )}

      {user.role === "coe_admin" ? (
        <AdminDashboard />
      ) : user.role === "student" ? (
        <StudentDashboard onViewTicket={handleViewTicket} />
      ) : (
        <main className="p-8 text-center text-red-600">
          Access denied: Unsupported user role.
        </main>
      )}
    </div>
  );
}

export default App;
