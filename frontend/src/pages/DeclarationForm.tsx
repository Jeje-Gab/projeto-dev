import { useEffect, useState } from "react";
import { useNavigate, useParams } from "react-router-dom";
import { apiCreateDeclaration, apiGetDeclaration, apiUpdateDeclaration } from "../api";

type FormState = { student_name: string; declaration_type: string };

export default function DeclarationForm() {
    const { id } = useParams();
    const editing = !!id;
    const nav = useNavigate();
    const [form, setForm] = useState<FormState>({ student_name: "", declaration_type: "" });
    const [err, setErr] = useState("");

    useEffect(() => {
        if (editing) {
            apiGetDeclaration(Number(id))
                .then(d => setForm({
                    student_name: d.student_name || "",
                    declaration_type: d.declaration_type || ""
                }))
                .catch(e => setErr(e.message || "Erro ao carregar"));
        }
    }, [id]);

    async function onSubmit(e: React.FormEvent) {
        e.preventDefault();
        setErr("");
        try {
            if (editing) {
                await apiUpdateDeclaration(Number(id), form.student_name, form.declaration_type);
            } else {
                await apiCreateDeclaration(form.student_name, form.declaration_type);
            }
            nav("/declarations");
        } catch (e: any) {
            setErr(e.message || "Erro ao salvar");
        }
    }

    return (
        <div className="card">
            <h1>{editing ? "Editar" : "Novo"} pedido</h1>
            <form onSubmit={onSubmit} className="form">
                <label>Nome do aluno
                    <input
                        value={form.student_name}
                        onChange={e=>setForm(f=>({...f, student_name: e.target.value}))}
                        required
                    />
                </label>
                <label>Tipo de declaração
                    <select
                        value={form.declaration_type}
                        onChange={e=>setForm(f=>({...f, declaration_type: e.target.value}))}
                        required
                    >
                        <option value="">Selecione</option>
                        <option value="matricula">Matrícula</option>
                        <option value="conclusao">Conclusão</option>
                        <option value="frequencia">Frequência</option>
                    </select>
                </label>
                {err && <p className="error">{err}</p>}
                <div>
                    <button className="btn primary" type="submit">Salvar</button>
                    <button className="btn" type="button" onClick={()=>nav(-1)}>Cancelar</button>
                </div>
            </form>
        </div>
    );
}
