
function TicketCard({ ticket, onViewTicket }) {
  return (
    <div className="rounded-xl bg-white p-6 shadow-sm">

      {/* Ticket Information */}
      <div className="flex flex-wrap items-start justify-between gap-4">
        <div>
          <h3 className="text-lg font-bold text-slate-800">
            {ticket.session_title}
          </h3>

          <p className="mt-1 text-sm text-slate-500">
            Ticket No: {ticket.ticket_no}
          </p>

          <p className="text-sm text-slate-500">
            {ticket.exam_from} to {ticket.exam_to}
          </p>
        </div>

        <div className="space-y-2 text-right">
          <span
            className={`rounded-full px-3 py-1 text-xs font-semibold ${
              ticket.ticket_status === "released"
                ? "bg-green-100 text-green-700"
                : "bg-yellow-100 text-yellow-700"
            }`}
          >
            {ticket.ticket_status.toUpperCase()}
          </span>

          <p
            className={`text-sm font-semibold ${
              ticket.eligibility_ok
                ? "text-green-600"
                : "text-red-600"
            }`}
          >
            {ticket.eligibility_ok ? "Eligible" : "Not Eligible"}
          </p>
        </div>
      </div>

      {/* Ineligibility Reason */}
      {ticket.ineligible_reason && (
        <p className="mt-3 text-sm text-red-600">
          Reason: {ticket.ineligible_reason}
        </p>
      )}

      {/* Subject Schedule */}
      <div className="mt-5 overflow-x-auto">
        <table className="w-full text-left text-sm">
          <thead className="bg-slate-100 text-slate-600">
            <tr>
              <th className="p-3">Subject Code</th>
              <th className="p-3">Subject Name</th>
              <th className="p-3">Type</th>
              <th className="p-3">Exam Date</th>
              <th className="p-3">Time</th>
              <th className="p-3">Hall</th>
            </tr>
          </thead>

          <tbody>
            {ticket.subjects?.map((subject, index) => (
              <tr key={index} className="border-b">
                <td className="p-3">{subject.subject_code}</td>
                <td className="p-3">{subject.subject_name}</td>
                <td className="p-3 capitalize">{subject.subject_type}</td>
                <td className="p-3">{subject.exam_date}</td>
                <td className="p-3">{subject.time_slot}</td>
                <td className="p-3">{subject.hall}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>

      {/* View Ticket */}
      {ticket.ticket_status === "released" && ticket.eligibility_ok && (
        <button
          onClick={() => onViewTicket(ticket.id)}
          className="mt-5 rounded-lg bg-blue-600 px-5 py-2 text-sm font-semibold text-white hover:bg-blue-700"
        >
          View Ticket Details
        </button>
      )}

    </div>
  );
}

export default TicketCard;
