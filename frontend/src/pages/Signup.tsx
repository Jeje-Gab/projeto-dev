import { useState } from "react";
import { useNavigate, Link } from "react-router-dom";
import { apiSignup, apiLogin } from "../api";
import { setToken } from "../auth";

export default function Signup() {
    const [name, setName] = useState("");
    const [email, setEmail] = useState("");
    const [pass, setPass] = useState("");
    const [err, setErr] = useState("");
    const nav = useNavigate();

    async function onSubmit(e: React.FormEvent) {
        e.preventDefault();
        setErr("");
        try {
            await apiSignup(name.trim(), email.trim(), pass);
            const { token } = await apiLogin(email.trim(), pass);
            setToken(token);
            nav("/declarations", { replace: true });
        } catch (e: any) {
            setErr(e.message || "Falha no cadastro");
        }
    }

    return (
        <div className="card">
            <h1>Criar conta</h1>
            <form onSubmit={onSubmit} className="form">
                <label>Nome
                    <input value={name} onChange={e=>setName(e.target.value)} required />
                </label>
                <label>Email
                    <input value={email} onChange={e=>setEmail(e.target.value)} type="email" required />
                </label>
                <label>Senha
                    <input value={pass} onChange={e=>setPass(e.target.value)} type="password" required />
                </label>
                {err && <p className="error">{err}</p>}
                <button type="submit" className="btn primary">Cadastrar</button>
            </form>
            <p className="muted">
                Já tem conta? <Link to="/login">Entrar</Link>
            </p>
        </div>
    );
}
