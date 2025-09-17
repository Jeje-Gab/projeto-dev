import { getToken } from "./auth";

const API = (import.meta.env.VITE_API_URL as string) || "http://localhost:8080";

class ApiError extends Error {
    status?: number;
    constructor(message: string, status?: number) {
        super(message);
        this.status = status;
    }
}

async function request<T>(
    path: string,
    opts: { method?: string; body?: unknown; auth?: boolean } = {}
): Promise<T> {
    const { method = "GET", body, auth = false } = opts;
    const headers: Record<string, string> = { "Content-Type": "application/json" };
    if (auth) {
        const t = getToken();
        if (t) headers.Authorization = `Bearer ${t}`;
    }
    const res = await fetch(`${API}${path}`, {
        method,
        headers,
        body: body ? JSON.stringify(body) : undefined,
    });

    const isJson = (res.headers.get("content-type") || "").includes("application/json");
    const data = isJson ? await res.json() : await res.text();

    if (!res.ok) {
        const msg = isJson ? data?.error || data?.message || "Erro" : String(data);
        throw new ApiError(msg, res.status);
    }
    return data as T;
}

/* AUTH */
export const apiSignup = (name: string, email: string, password: string) =>
    request<import("./types").SignupResp>("/api/auth/signup", {
        method: "POST",
        body: { name, email, password },
    });

export const apiLogin = (email: string, password: string) =>
    request<import("./types").LoginResp>("/api/auth/login", {
        method: "POST",
        body: { email, password },
    });

/* DECLARATIONS */
export const apiListDeclarations = (params: {
    type?: string;
    month?: string; // YYYY-MM
    limit?: number;
    offset?: number;
} = {}) => {
    const usp = new URLSearchParams();
    if (params.type) usp.set("type", params.type);
    if (params.month) usp.set("month", params.month);
    if (params.limit) usp.set("limit", String(params.limit));
    if (params.offset) usp.set("offset", String(params.offset));
    const q = usp.toString() ? `?${usp.toString()}` : "";
    return request<import("./types").Declaration[]>(`/api/declarations${q}`, { auth: true });
};

export const apiGetDeclaration = (id: number) =>
    request<import("./types").Declaration>(`/api/declarations/${id}`, { auth: true });

export const apiCreateDeclaration = (student_name: string, declaration_type: string) =>
    request<{ id: number; status: string }>(`/api/declarations`, {
        method: "POST",
        auth: true,
        body: { student_name, declaration_type },
    });

export const apiUpdateDeclaration = (id: number, student_name: string, declaration_type: string) =>
    request<void>(`/api/declarations/${id}`, {
        method: "PUT",
        auth: true,
        body: { student_name, declaration_type },
    });

export const apiDeleteDeclaration = (id: number) =>
    request<void>(`/api/declarations/${id}`, { method: "DELETE", auth: true });
