import { ReactNode } from "react";
import { Navigate, useLocation } from "react-router-dom";
import { isAuthed } from "../auth";

export default function ProtectedRoute({ children }: { children: ReactNode }) {
    const loc = useLocation();
    return isAuthed() ? children : <Navigate to="/login" replace state={{ from: loc }} />;
}
