export type Declaration = {
    id: number;
    student_name: string;
    declaration_type: "matricula" | "conclusao" | "frequencia" | string;
    status: "RECEBIDA" | "PROCESSANDO" | "CONCLUIDA" | "ERRO" | string;
    created_at?: string;
    attachment_uuid?: string | null;
    file_url?: string | null;
};

export type LoginResp = { token: string };
export type SignupResp = { user_id: number };
