import { useEffect, useState } from "react";
import { Link } from "react-router-dom";
import { apiListDeclarations, apiDeleteDeclaration } from "../api";
import type { Declaration } from "../types";

function statusClass(s: string) {
    switch (s) {
        case "CONCLUIDA": return "success";
        case "PROCESSANDO": return "warning";
        case "ERRO": return "error";
        default: return "muted";
    }
}

export default function DeclarationsList() {
    const [items, setItems] = useState<Declaration[]>([]);
    const [type, setType] = useState("");
    const [month, setMonth] = useState("");
    const [err, setErr] = useState("");

    async function load() {
        setErr("");
        try {
            const data = await apiListDeclarations({
                type: type || undefined,
                month: month || undefined,
            });
            // defensivo: backend pode retornar null; coalesce para []
            setItems(Array.isArray(data) ? data : []);
        } catch (e: any) {
            setErr(e.message || "Erro ao carregar");
            setItems([]); // garante estado consistente
        }
    }

    useEffect(() => { load(); }, []);

    async function onDelete(id: number) {
        if (!confirm("Excluir este pedido?")) return;
        try {
            await apiDeleteDeclaration(id);
            load();
        } catch (e: any) {
            alert(e.message || "Erro ao excluir");
        }
    }

    return (
        <div>
            <div className="page-header">
                <h1>Pedidos de Declaração</h1>
                <Link className="btn primary" to="/declarations/new">Novo pedido</Link>
            </div>

            <div className="filters">
                <select value={type} onChange={e=>setType(e.target.value)}>
                    <option value="">Tipo</option>
                    <option value="matricula">Matrícula</option>
                    <option value="conclusao">Conclusão</option>
                    <option value="frequencia">Frequência</option>
                </select>
                <input type="month" value={month} onChange={e=>setMonth(e.target.value)} />
                <button className="btn" onClick={load}>Filtrar</button>
            </div>

            {err && <p className="error">{err}</p>}

            <div className="table-wrap">
                <table>
                    <thead>
                    <tr>
                        <th>Aluno</th>
                        <th>Tipo</th>
                        <th>Solicitada em</th>
                        <th>Status</th>
                        <th className="col-attachment">Anexo</th>
                        <th className="col-actions" style={{ width: 160 }}>Ações</th>
                    </tr>
                    </thead>
                    <tbody>
                    {(items ?? []).map((d) => (
                        <tr key={d.id}>
                            <td>{d.student_name}</td>
                            <td>{d.declaration_type}</td>
                            <td>{(d.created_at || "").slice(0, 10)}</td>
                            <td>
                                <span className={`badge ${statusClass(d.status)}`}>{d.status}</span>
                            </td>
                            <td className="col-attachment">
                                {d.status === "CONCLUIDA" && d.file_url ? (
                                    <a className="link" href={d.file_url} target="_blank" rel="noreferrer">Baixar</a>
                                ) : "—"}
                            </td>
                            <td className="col-actions">
                                <Link className="btn small" to={`/declarations/${d.id}/edit`}>Editar</Link>
                                <button className="btn small danger" onClick={() => onDelete(d.id)}>Excluir</button>
                            </td>
                        </tr>
                    ))}
                    {(items ?? []).length === 0 && (
                        <tr>
                            <td colSpan={6} style={{ textAlign: "center" }}>
                                Nenhum pedido
                            </td>
                        </tr>
                    )}
                    </tbody>
                </table>
            </div>
        </div>
    );
}
