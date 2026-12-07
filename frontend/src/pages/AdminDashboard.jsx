import { useEffect, useState } from "react";
import api from "../services/api";

function AdminDashboard() {
  const [session, setSession] = useState({
    title: "",
    exam_from: "",
    exam_to: "",
    attendance_threshold: 75,
  });

  const [sessionId, setSessionId] = useState("");
  const [subjects, setSubjects] = useState([]);
  const [tickets, setTickets] = useState([]);

  const [paper, setPaper] = useState({
    subject_id: "",
    exam_date: "",
    time_slot: "",
    hall_hint: "",
  });

  const [scheduledPapers, setScheduledPapers] = useState([]);
  const [sessions, setSessions] = useState([]);

  const [message, setMessage] = useState("");
  const [error, setError] = useState("");
  const [loading, setLoading] = useState(false);

  const selectedSession = sessions.find(
    (item) => String(item.id) === String(sessionId),
  );

  useEffect(() => {
    const fetchSubjects = async () => {
      try {
        const response = await api.get("/coe/subjects");
        setSubjects(response.data.subjects || []);
      } catch (err) {
        showError(err);
      }
    };

    fetchSubjects();
  }, []);

  const showError = (err) => {
    setError(err.response?.data?.error || "Something went wrong.");
    setMessage("");
  };

  const createSession = async (e) => {
    e.preventDefault();
    setLoading(true);
    setError("");
    setMessage("");

    try {
      const response = await api.post("/coe/sessions", {
        ...session,
        attendance_threshold: Number(session.attendance_threshold),
      });
      console.log("Create Session Response:", response.data);

      const newId = response.data.session.id;

      if (newId) {
        setSessionId(String(newId));
      }

      await fetchSessions();

      setMessage(`Exam session created successfully. Session ID: ${newId}`);
    } catch (err) {
      showError(err);
    } finally {
      setLoading(false);
    }
  };

  const addPaper = async (e) => {
    e.preventDefault();
    setLoading(true);
    setError("");
    setMessage("");

    try {
      await api.post(`/coe/sessions/${sessionId}/papers`, {
        ...paper,
        subject_id: Number(paper.subject_id),
      });
      await fetchScheduledPapers();
      setMessage("Exam paper added successfully.");
      setPaper({
        subject_id: "",
        exam_date: "",
        time_slot: "",
        hall_hint: "",
      });
    } catch (err) {
      showError(err);
    } finally {
      setLoading(false);
    }
  };

  const fetchScheduledPapers = async () => {
    if (!sessionId || Number(sessionId) <= 0) {
      setScheduledPapers([]);
      return;
    }

    try {
      const response = await api.get(`/coe/sessions/${sessionId}/papers`);

      setScheduledPapers(response.data.papers || []);
    } catch (err) {
      setScheduledPapers([]);
      showError(err);
    }
  };

  useEffect(() => {
    fetchScheduledPapers();
  }, [sessionId]);

  const fetchSessions = async () => {
    try {
      const response = await api.get("/coe/sessions");
      setSessions(response.data.sessions || []);
    } catch (err) {
      showError(err);
    }
  };

  useEffect(() => {
    fetchSessions();
  }, []);

  const fetchTickets = async () => {
    if (!sessionId || Number(sessionId) <= 0) {
      setTickets([]);
      return;
    }

    try {
      const response = await api.get(`/coe/sessions/${sessionId}/tickets`);
      setTickets(response.data.tickets || []);
    } catch (err) {
      setTickets([]);
      showError(err);
    }
  };

  useEffect(() => {
    fetchTickets();
  }, [sessionId]);

  const performAction = async (action) => {
    if (!sessionId || Number(sessionId) <= 0) {
      setError("Enter a valid session ID first.");
      return;
    }

    setLoading(true);
    setError("");
    setMessage("");

    try {
      const response = await api.post(`/coe/sessions/${sessionId}/${action}`);
      setMessage(response.data.message || "Action completed successfully.");
      await fetchSessions();
    } catch (err) {
      showError(err);
    } finally {
      setLoading(false);
    }
  };

  const handleTicketAction = async (ticketId, action) => {
    setLoading(true);
    setError("");
    setMessage("");

    try {
      const response = await api.post(`/coe/tickets/${ticketId}/${action}`);

      setMessage(response.data.message);
      await fetchTickets();
    } catch (err) {
      showError(err);
    } finally {
      setLoading(false);
    }
  };

  const fieldClass =
    "w-full rounded-lg border border-slate-300 px-3 py-2 text-sm outline-none focus:border-blue-600";

  return (
    <main className="mx-auto max-w-6xl px-6 py-8">
      <div className="mb-8">
        <h2 className="text-2xl font-bold text-slate-800">
          CoE Admin Dashboard
        </h2>
        <p className="mt-1 text-sm text-slate-500">
          Manage examination sessions and hall ticket generation.
        </p>
      </div>

      {(message || error) && (
        <div
          className={`mb-6 rounded-lg p-4 text-sm ${
            error ? "bg-red-50 text-red-700" : "bg-green-50 text-green-700"
          }`}
        >
          {error || message}
        </div>
      )}

      <div className="grid gap-6 lg:grid-cols-2">
        {/* Create Session */}
        <section className="rounded-xl bg-white p-6 shadow-sm">
          <h3 className="mb-4 text-lg font-bold text-slate-800">
            📅 Create Exam Session
          </h3>

          <form onSubmit={createSession} className="space-y-3">
            <input
              className={fieldClass}
              placeholder="Examination session title"
              value={session.title}
              onChange={(e) =>
                setSession({ ...session, title: e.target.value })
              }
              required
            />

            <label className="block text-sm text-slate-600">
              Exam From
              <input
                type="date"
                className={fieldClass}
                value={session.exam_from}
                onChange={(e) =>
                  setSession({ ...session, exam_from: e.target.value })
                }
                required
              />
            </label>

            <label className="block text-sm text-slate-600">
              Exam To
              <input
                type="date"
                className={fieldClass}
                value={session.exam_to}
                onChange={(e) =>
                  setSession({ ...session, exam_to: e.target.value })
                }
                required
              />
            </label>

            <label className="block text-sm text-slate-600">
              Attendance Threshold (%)
              <input
                type="number"
                min="0"
                max="100"
                className={fieldClass}
                value={session.attendance_threshold}
                onChange={(e) =>
                  setSession({
                    ...session,
                    attendance_threshold: e.target.value,
                  })
                }
                required
              />
            </label>

            <button
              disabled={loading}
              className="w-full rounded-lg bg-blue-900 py-2.5 font-semibold text-white hover:bg-blue-800 disabled:opacity-50"
            >
              {loading ? "Processing..." : "Create Session"}
            </button>
          </form>
        </section>

        {/* Add Paper */}
        <section className="rounded-xl bg-white p-6 shadow-sm">
          <h3 className="mb-4 text-lg font-bold text-slate-800">
            📚 Add Exam Paper
          </h3>

          <form onSubmit={addPaper} className="space-y-3">
            <select
              className={fieldClass}
              value={sessionId}
              onChange={(e) => setSessionId(e.target.value)}
              required
            >
              <option value="">Select Exam Session</option>

              {sessions.map((item) => (
                <option key={item.id} value={item.id}>
                  {item.title} (ID: {item.id}) - {item.session_status}
                </option>
              ))}
            </select>

            <label className="block text-sm text-slate-600">
              Select Subject
              <select
                className={fieldClass}
                value={paper.subject_id}
                onChange={(e) =>
                  setPaper({ ...paper, subject_id: e.target.value })
                }
                required
              >
                <option value="">Choose a subject</option>

                {subjects.map((subject) => (
                  <option key={subject.id} value={subject.id}>
                    {subject.course_code} - {subject.subject_name}
                    {" (" +
                      subject.department_code +
                      " - Sem " +
                      subject.semester +
                      ")"}
                  </option>
                ))}
              </select>
            </label>

            <label className="block text-sm text-slate-600">
              Exam Date
              <input
                type="date"
                className={fieldClass}
                value={paper.exam_date}
                onChange={(e) =>
                  setPaper({ ...paper, exam_date: e.target.value })
                }
                required
              />
            </label>

            <input
              className={fieldClass}
              placeholder="Time Slot (e.g. 09:30 AM - 12:30 PM)"
              value={paper.time_slot}
              onChange={(e) =>
                setPaper({ ...paper, time_slot: e.target.value })
              }
              required
            />

            <input
              className={fieldClass}
              placeholder="Examination Hall"
              value={paper.hall_hint}
              onChange={(e) =>
                setPaper({ ...paper, hall_hint: e.target.value })
              }
              required
            />

            <button
              disabled={loading || selectedSession?.session_status !== "draft"}
              className="w-full rounded-lg bg-blue-900 py-2.5 font-semibold text-white hover:bg-blue-800 disabled:opacity-50"
            >
              {loading ? "Processing..." : "Add Paper"}
            </button>
          </form>
        </section>

        {/* Scheduled Papers */}
        <section className="rounded-xl bg-white p-6 shadow-sm lg:col-span-2">
          <h3 className="mb-4 text-lg font-bold text-slate-800">
            📋 Scheduled Papers
          </h3>

          {scheduledPapers.length === 0 ? (
            <p className="text-sm text-slate-500">
              No papers scheduled yet. Add exam papers to see them here.
            </p>
          ) : (
            <div className="overflow-x-auto">
              <table className="w-full text-left text-sm">
                <thead className="bg-slate-100 text-slate-600">
                  <tr>
                    <th className="p-3">Course Code</th>
                    <th className="p-3">Subject Name</th>
                    <th className="p-3">Exam Date</th>
                    <th className="p-3">Time Slot</th>
                    <th className="p-3">Hall</th>
                  </tr>
                </thead>

                <tbody>
                  {scheduledPapers.map((item) => (
                    <tr key={item.id} className="border-b border-slate-100">
                      <td className="p-3 font-medium">{item.course_code}</td>
                      <td className="p-3">{item.subject_name}</td>
                      <td className="p-3">{item.exam_date}</td>
                      <td className="p-3">{item.time_slot}</td>
                      <td className="p-3">{item.hall_hint}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          )}
        </section>

        {/* Ticket Workflow */}
        <section className="rounded-xl bg-white p-6 shadow-sm lg:col-span-2">
          <h3 className="mb-2 text-lg font-bold text-slate-800">
            🎫 Hall Ticket Management
          </h3>
          <p className="mb-4 text-sm text-slate-500">
            Generate tickets after adding all papers, then release them to
            students.
          </p>

          <select
            className={`${fieldClass} mb-4`}
            value={sessionId}
            onChange={(e) => setSessionId(e.target.value)}
          >
            <option value="">Select Exam Session</option>

            {sessions.map((item) => (
              <option key={item.id} value={item.id}>
                {item.title} (ID: {item.id}) - {item.session_status}
              </option>
            ))}
          </select>

          <div className="grid gap-3 sm:grid-cols-2">
            <button
              type="button"
              disabled={loading || selectedSession?.session_status !== "draft"}
              onClick={() => performAction("generate-tickets")}
              className="rounded-lg bg-indigo-700 px-4 py-3 font-semibold text-white hover:bg-indigo-800 disabled:opacity-50"
            >
              Generate Hall Tickets
            </button>

            <button
              type="button"
              disabled={
                loading ||
                selectedSession?.session_status !== "tickets_generated"
              }
              onClick={() => performAction("release-tickets")}
              className="rounded-lg bg-green-700 px-4 py-3 font-semibold text-white hover:bg-green-800 disabled:opacity-50"
            >
              Release Hall Tickets
            </button>
          </div>
        </section>

        {/* Individual Ticket Management */}
        <section className="rounded-xl bg-white p-6 shadow-sm lg:col-span-2">
          <div className="mb-4 flex flex-wrap items-center justify-between gap-3">
            <h3 className="text-lg font-bold text-slate-800">
              Individual Ticket Management
            </h3>

            <button
              type="button"
              onClick={fetchTickets}
              disabled={loading || !sessionId}
              className="rounded-lg border border-slate-300 px-4 py-2 text-sm font-medium hover:bg-slate-100 disabled:opacity-50"
            >
              Refresh Tickets
            </button>
          </div>

          {tickets.length === 0 ? (
            <p className="text-sm text-slate-500">
              No tickets found. Select a session and generate tickets first.
            </p>
          ) : (
            <div className="overflow-x-auto">
              <table className="w-full text-left text-sm">
                <thead className="bg-slate-100 text-slate-600">
                  <tr>
                    <th className="p-3">Ticket No.</th>
                    <th className="p-3">Student</th>
                    <th className="p-3">Register No.</th>
                    <th className="p-3">Eligibility</th>
                    <th className="p-3">Status</th>
                    <th className="p-3">Action</th>
                  </tr>
                </thead>

                <tbody>
                  {tickets.map((ticket) => (
                    <tr key={ticket.id} className="border-b border-slate-100">
                      <td className="p-3 font-medium">{ticket.ticket_no}</td>
                      <td className="p-3">{ticket.student_name}</td>
                      <td className="p-3">{ticket.register_no}</td>
                      <td className="p-3">
                        {ticket.eligible ? (
                          <span className="text-green-700">Eligible</span>
                        ) : (
                          <span
                            className="text-red-700"
                            title={ticket.ineligible_reason}
                          >
                            Ineligible
                          </span>
                        )}
                      </td>
                      <td className="p-3">{ticket.ticket_status}</td>
                      <td className="p-3">
                        {ticket.ticket_status === "revoked" ? (
                          <button
                            type="button"
                            disabled={loading}
                            onClick={() =>
                              handleTicketAction(ticket.id, "regenerate")
                            }
                            className="rounded bg-blue-700 px-3 py-1.5 text-white hover:bg-blue-800 disabled:opacity-50"
                          >
                            Regenerate
                          </button>
                        ) : (
                          <button
                            type="button"
                            disabled={loading}
                            onClick={() =>
                              handleTicketAction(ticket.id, "revoke")
                            }
                            className="rounded bg-red-600 px-3 py-1.5 text-white hover:bg-red-700 disabled:opacity-50"
                          >
                            Revoke
                          </button>
                        )}
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          )}
        </section>
      </div>
    </main>
  );
}

export default AdminDashboard;
