import { useState } from "react";
import { useLocation, useNavigate, Link } from "react-router-dom";
import { apiLogin } from "../api";
import { setToken } from "../auth";

export default function Login() {
    const [email, setEmail] = useState("");
    const [pass, setPass] = useState("");
    const [err, setErr] = useState("");
    const nav = useNavigate();
    const loc = useLocation();
    const from = (loc.state as any)?.from?.pathname || "/declarations";

    async function onSubmit(e: React.FormEvent) {
        e.preventDefault();
        setErr("");
        try {
            const res = await apiLogin(email.trim(), pass);
            setToken(res.token);
            nav(from, { replace: true });
        } catch (e: any) {
            setErr(e.message || "Falha no login");
        }
    }

    return (
        <div className="card">
            <h1>Entrar</h1>
            <form onSubmit={onSubmit} className="form">
                <label>Email
                    <input value={email} onChange={e=>setEmail(e.target.value)} type="email" required />
                </label>
                <label>Senha
                    <input value={pass} onChange={e=>setPass(e.target.value)} type="password" required />
                </label>
                {err && <p className="error">{err}</p>}
                <button type="submit" className="btn primary">Entrar</button>
            </form>
            <p className="muted">
                Não tem conta? <Link to="/signup">Cadastre-se</Link>
            </p>
        </div>
    );
}
