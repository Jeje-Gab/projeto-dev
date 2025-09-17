import { NavLink, useNavigate } from "react-router-dom";
import { isAuthed, logout } from "../auth";

export default function NavBar() {
    const nav = useNavigate();
    const authed = isAuthed();
    return (
        <nav className="navbar">
            <div className="navbar-brand">Declarações</div>
            <div className="navbar-links">
                {authed ? (
                    <>
                        <NavLink to="/declarations">Pedidos</NavLink>
                        <button className="btn" onClick={() => { logout(); nav("/login"); }}>
                            Sair
                        </button>
                    </>
                ) : (
                    <>
                        <NavLink to="/login">Entrar</NavLink>
                        <NavLink to="/signup">Cadastrar</NavLink>
                    </>
                )}
            </div>
        </nav>
    );
}
