
function Header({ user, onLogout }) {
  return (
    <header className="flex items-center justify-between bg-blue-900 px-6 py-5 text-white">
      <div>
        <h1 className="text-xl font-bold">
          CoE Hall Ticket Portal
        </h1>

        <p className="text-sm text-blue-200">
          {user.role === "coe_admin"
            ? "Admin Dashboard"
            : "Student Dashboard"}
        </p>
      </div>

      <div className="flex items-center gap-4">
        <span className="text-sm">{user.name}</span>

        <button
          onClick={onLogout}
          className="rounded-lg bg-white px-4 py-2 text-sm font-semibold text-blue-900 hover:bg-blue-100"
        >
          Logout
        </button>
      </div>
    </header>
  );
}

export default Header;
