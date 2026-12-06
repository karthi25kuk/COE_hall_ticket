import { useRef } from "react";
import html2canvas from "html2canvas-pro";
import jsPDF from "jspdf";

function HallTicket({ ticket, user, onBack }) {
  const ticketRef = useRef(null);

const handleDownload = async () => {
  try {
    const element = ticketRef.current;

    const canvas = await html2canvas(element, {
      scale: 2,
      useCORS: true,
      backgroundColor: "#ffffff",
    });

    const imageData = canvas.toDataURL("image/jpeg", 0.98);

    const pdf = new jsPDF("p", "mm", "a4");

    const pageWidth = pdf.internal.pageSize.getWidth();
    const pageHeight = pdf.internal.pageSize.getHeight();

    const imageHeight =
      (canvas.height * pageWidth) / canvas.width;

    let heightLeft = imageHeight;
    let position = 0;

    pdf.addImage(
      imageData,
      "JPEG",
      0,
      position,
      pageWidth,
      imageHeight
    );

    heightLeft -= pageHeight;

    while (heightLeft > 0) {
      position = heightLeft - imageHeight;
      pdf.addPage();

      pdf.addImage(
        imageData,
        "JPEG",
        0,
        position,
        pageWidth,
        imageHeight
      );

      heightLeft -= pageHeight;
    }

    pdf.save(`Hall_Ticket_${ticket.ticket_no}.pdf`);
  } catch (error) {
    console.error("PDF generation failed:", error);
    alert("Unable to download hall ticket. Please try again.");
  }
};

  const formatDate = (date) => {
    if (!date) return "-";

    const [year, month, day] = date.split("-");
    return `${day}-${month}-${year}`;
  };

  const subjects = ticket.subjects || [];

  return (
    <div className="min-h-screen bg-slate-100 px-4 py-8">
      {/* Action Buttons */}
      <div className="mx-auto mb-5 flex max-w-5xl justify-between print:hidden">
        <button
          onClick={onBack}
          className="rounded-lg border bg-white px-5 py-2 text-sm font-semibold"
        >
          ← Back
        </button>

        <button
          onClick={handleDownload}
          className="rounded-lg bg-blue-700 px-5 py-2 text-sm font-semibold text-white"
        >
          Download Hall Ticket PDF
        </button>
      </div>

      {/* Hall Ticket */}
      <div
        ref={ticketRef}
        className="mx-auto max-w-5xl border border-black bg-white p-6 text-black"
      >
        {/* College Header */}
        <div className="flex items-center gap-4 border-b-2 border-black pb-4">
          <div className="flex h-20 w-20 shrink-0 items-center justify-center border border-dashed border-gray-500 text-center text-xs text-gray-500">
            College Logo
          </div>

          <div className="flex-1 text-center">
            <h1 className="text-xl font-extrabold">
              BANNARI AMMAN INSTITUTE OF TECHNOLOGY
            </h1>
            <p className="text-xs">
              An Autonomous Institution affiliated to Anna University
            </p>
            <p className="text-sm font-bold">
              SATHYAMANGALAM - 638401, ERODE DISTRICT, TAMIL NADU
            </p>
            <p className="text-xs">Controller of Examinations</p>
          </div>
        </div>

        {/* Exam Heading */}
        <div className="my-5 text-center">
          <h2 className="font-bold">SEMESTER END EXAMINATIONS</h2>
          <h2 className="text-lg font-extrabold tracking-wide">HALL TICKET</h2>
        </div>

        {/* Student Information */}
        <div className="flex items-start justify-between gap-6">
          <div className="flex-1 space-y-4 text-sm">
            <p>
              <strong>Register No.</strong>
              <span className="ml-8 font-bold">
                : {user?.register_no || "-"}
              </span>
            </p>

            <p>
              <strong>Name</strong>
              <span className="ml-16 font-bold">: {user?.name || "-"}</span>
            </p>

            <p>
              <strong>Degree & Branch</strong>
              <span className="ml-3 font-bold">
                : {user?.degree_branch || "-"}
              </span>
            </p>

            <p className="pt-3">
              This candidate having registered is permitted for the examinations
              of the following course(s):
            </p>
          </div>

          {/* Student Photo Placeholder */}
          <div className="flex h-32 w-28 shrink-0 items-center justify-center border-2 border-dashed border-gray-500 bg-gray-50 text-center text-xs text-gray-500">
            Student Photo
          </div>
        </div>

        {/* Subject Table */}
        <div className="mt-5 overflow-x-auto">
          <table className="w-full border-collapse text-center text-xs">
            <thead>
              <tr className="bg-gray-200">
                <th className="border border-black p-3">Sem</th>
                <th className="border border-black p-3">Course Code</th>
                <th className="border border-black p-3">Title of the Course</th>
                <th className="border border-black p-3">Date</th>
                <th className="border border-black p-3">Time</th>
              </tr>
            </thead>

            <tbody>
              {subjects.map((subject, index) => (
                <tr key={index}>
                  <td className="border border-black p-3">
                    {subject.semester || "-"}
                  </td>
                  <td className="border border-black p-3">
                    {subject.subject_code}
                  </td>
                  <td className="border border-black p-3 text-left">
                    {subject.subject_name}
                  </td>
                  <td className="border border-black p-3">
                    {formatDate(subject.exam_date)}
                  </td>
                  <td className="border border-black p-3">
                    {subject.time_slot}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>

        {/* Total Subjects */}
        <p className="mt-6 text-center text-sm font-bold">
          *** Total Number of Courses Registered : {subjects.length} ***
        </p>

        {/* Candidate Signature */}
        <div className="mt-16 flex justify-end">
          <p className="text-sm font-bold">Signature of the Candidate</p>
        </div>

        {/* Footer */}
        <div className="mt-20 border-t pt-4 text-center text-xs">
          <p>Page 1 of 1</p>
          <p className="mt-5 font-semibold">
            THIS IS A COMPUTER-GENERATED DOCUMENT
          </p>
        </div>
      </div>
    </div>
  );
}

export default HallTicket;
