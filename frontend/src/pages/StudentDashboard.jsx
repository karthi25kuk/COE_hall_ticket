import { useEffect, useState } from "react";
import api from "../services/api";
import TicketCard from "../components/TicketCard";

function StudentDashboard({ onViewTicket }) {
  const [tickets, setTickets] = useState([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");

  useEffect(() => {
    const fetchTickets = async () => {
      try {
        const response = await api.get("/student/tickets/mine");
        const allTickets = response.data.tickets || [];

        const latestTicket = allTickets.sort(
          (a, b) => b.session_id - a.session_id,
        );

        setTickets(latestTicket.length > 0 ? [latestTicket[0]] : []);
      } catch (err) {
        setError(err.response?.data?.error || "Unable to fetch hall tickets.");
      } finally {
        setLoading(false);
      }
    };

    fetchTickets();
  }, []);

  return (
    <main className="mx-auto max-w-6xl px-6 py-8">
      <div className="mb-6">
        <h2 className="text-2xl font-bold text-slate-800">My Hall Tickets</h2>
        <p className="mt-1 text-sm text-slate-500">
          View your examination eligibility and subject schedule.
        </p>
      </div>

      {loading && (
        <p className="text-slate-500">Loading your hall tickets...</p>
      )}

      {error && (
        <p className="rounded-lg bg-red-50 p-4 text-red-600">{error}</p>
      )}

      {!loading && !error && tickets.length === 0 && (
        <p className="rounded-lg bg-white p-6 text-slate-500 shadow-sm">
          No hall tickets are available yet.
        </p>
      )}

      <div className="space-y-6">
        {tickets.map((ticket) => (
          <TicketCard
            key={ticket.id}
            ticket={ticket}
            onViewTicket={onViewTicket}
          />
        ))}
      </div>
    </main>
  );
}

export default StudentDashboard;
