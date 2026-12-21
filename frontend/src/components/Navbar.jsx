
import { useNavigate } from "react-router-dom";
import { api } from "../services/api";

function Navbar() {
  const navigate = useNavigate();
  const user = JSON.parse(localStorage.getItem("user") || "{}");

  function handleLogout() {
    api.logout();
    navigate("/login", { replace: true });
  }

  return (
    <nav className="navbar">
      <div className="nav-brand">Address Storage</div>

      <div className="nav-user">
        <span>{user.name || "User"}</span>
        <button onClick={handleLogout}>Logout</button>
      </div>
    </nav>
  );
}

export default Navbar;
