import { useState } from "react";
import api from "../services/api";

function AdminDashboard() {
  const [session, setSession] = useState({
    title: "",
    exam_from: "",
    exam_to: "",
    attendance_threshold: 75,
  });

  const [sessionId, setSessionId] = useState("");
  const [paper, setPaper] = useState({
    course_code: "",
    exam_date: "",
    time_slot: "",
    hall_hint: "",
  });

  const [message, setMessage] = useState("");
  const [error, setError] = useState("");
  const [loading, setLoading] = useState(false);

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
      await api.post(`/coe/sessions/${sessionId}/papers`, paper);
      setMessage("Exam paper added successfully.");
      setPaper({
        course_code: "",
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
            <input
              type="number"
              min="1"
              className={fieldClass}
              placeholder="Session ID"
              value={sessionId}
              onChange={(e) => setSessionId(e.target.value)}
              required
            />

            <input
              className={fieldClass}
              placeholder="Course Code (e.g. 22EC401)"
              value={paper.course_code}
              onChange={(e) =>
                setPaper({ ...paper, course_code: e.target.value })
              }
              required
            />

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
              disabled={loading}
              className="w-full rounded-lg bg-blue-900 py-2.5 font-semibold text-white hover:bg-blue-800 disabled:opacity-50"
            >
              {loading ? "Processing..." : "Add Paper"}
            </button>
          </form>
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

          <input
            type="number"
            min="1"
            className={`${fieldClass} mb-4`}
            placeholder="Session ID"
            value={sessionId}
            onChange={(e) => setSessionId(e.target.value)}
          />

          <div className="grid gap-3 sm:grid-cols-2">
            <button
              type="button"
              disabled={loading}
              onClick={() => performAction("generate-tickets")}
              className="rounded-lg bg-indigo-700 px-4 py-3 font-semibold text-white hover:bg-indigo-800 disabled:opacity-50"
            >
              Generate Hall Tickets
            </button>

            <button
              type="button"
              disabled={loading}
              onClick={() => performAction("release-tickets")}
              className="rounded-lg bg-green-700 px-4 py-3 font-semibold text-white hover:bg-green-800 disabled:opacity-50"
            >
              Release Hall Tickets
            </button>
          </div>
        </section>
      </div>
    </main>
  );
}

export default AdminDashboard;
